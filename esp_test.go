package customerio_test

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestESPCallsRejectEmptyParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	list, err := api.SearchSuppression(ctx, "")
	checkParamError(t, err, "email")
	if list != nil {
		t.Errorf("expected nil list, got %#v", list)
	}

	list, err = api.ListSuppressions(ctx, "", customerio.SuppressionsOptions{})
	checkParamError(t, err, "suppressionType")
	if list != nil {
		t.Errorf("expected nil list, got %#v", list)
	}

	page, err := api.ListDomainSuppressions(ctx, "", customerio.SuppressionTypeBounces, customerio.DomainSuppressionsOptions{})
	checkParamError(t, err, "domainName")
	if page != nil {
		t.Errorf("expected nil page, got %#v", page)
	}
	_, err = api.ListDomainSuppressions(ctx, "mail.example.com", "", customerio.DomainSuppressionsOptions{})
	checkParamError(t, err, "suppressionType")

	checkParamError(t, api.CreateSuppression(ctx, "", "person@example.com"), "suppressionType")
	checkParamError(t, api.CreateSuppression(ctx, customerio.SuppressionTypeBounces, ""), "email")
	checkParamError(t, api.DeleteSuppression(ctx, "", "person@example.com"), "suppressionType")
	checkParamError(t, api.DeleteSuppression(ctx, customerio.SuppressionTypeSpamReports, ""), "email")
}

func TestSearchSuppression(t *testing.T) {
	response := `{"category":"bounces","suppressions":[{"created":1650895738,"email":"bounced.person@example.com","reason":"Uploaded manually via api.customer.io","status":"550"}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/esp/search_suppression/bounced.person@example.com", nil)
	})
	defer srv.Close()

	list, err := api.SearchSuppression(context.Background(), "bounced.person@example.com")
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.SuppressionList{
		Category: customerio.SuppressionTypeBounces,
		Suppressions: []customerio.Suppression{
			{Created: 1650895738, Email: "bounced.person@example.com", Reason: "Uploaded manually via api.customer.io", Status: "550"},
		},
	}
	if !reflect.DeepEqual(list, want) {
		t.Errorf("want %#v got %#v", want, list)
	}
}

func TestSearchSuppressionNotSuppressed(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"suppressions":null}`, nil)
	defer srv.Close()

	list, err := api.SearchSuppression(context.Background(), "person@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if list.Category != "" || list.Suppressions != nil {
		t.Errorf("expected an empty list, got %#v", list)
	}
}

func TestSearchSuppressionEscapesEmail(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"suppressions":null}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/esp/search_suppression/a%2Fb%3Fc%20d@example.com", nil)
	})
	defer srv.Close()

	if _, err := api.SearchSuppression(context.Background(), "a/b?c d@example.com"); err != nil {
		t.Fatal(err)
	}
}

func TestSearchSuppressionError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusTooManyRequests, `{"meta":{"error":"rate limited"}}`, nil)
	defer srv.Close()

	list, err := api.SearchSuppression(context.Background(), "person@example.com")
	checkStatusError(t, err, http.StatusTooManyRequests)
	if list != nil {
		t.Errorf("expected nil list, got %#v", list)
	}
}

func TestListSuppressions(t *testing.T) {
	response := `{"category":"spam_reports","suppressions":[{"created":1650895738,"email":"one@example.com","reason":"","status":""},{"created":1650895739,"email":"two@example.com","reason":"","status":""}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/esp/suppression/spam_reports", url.Values{
			"limit":  {"2"},
			"offset": {"4"},
			"domain": {"mail.example.com"},
		})
	})
	defer srv.Close()

	list, err := api.ListSuppressions(context.Background(), customerio.SuppressionTypeSpamReports, customerio.SuppressionsOptions{
		Limit:  2,
		Offset: 4,
		Domain: "mail.example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.SuppressionList{
		Category: customerio.SuppressionTypeSpamReports,
		Suppressions: []customerio.Suppression{
			{Created: 1650895738, Email: "one@example.com"},
			{Created: 1650895739, Email: "two@example.com"},
		},
	}
	if !reflect.DeepEqual(list, want) {
		t.Errorf("want %#v got %#v", want, list)
	}
}

func TestListSuppressionsDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"suppressions":null}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/esp/suppression/blocks", nil)
	})
	defer srv.Close()

	list, err := api.ListSuppressions(context.Background(), customerio.SuppressionTypeBlocks, customerio.SuppressionsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if list.Category != "" || list.Suppressions != nil {
		t.Errorf("expected an empty list, got %#v", list)
	}
}

func TestListSuppressionsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusBadRequest, `{"errors":[{"detail":"type is invalid","status":"400"}]}`, nil)
	defer srv.Close()

	list, err := api.ListSuppressions(context.Background(), customerio.SuppressionType("other"), customerio.SuppressionsOptions{})
	checkStatusError(t, err, http.StatusBadRequest)
	if list != nil {
		t.Errorf("expected nil list, got %#v", list)
	}
}

func TestListDomainSuppressions(t *testing.T) {
	response := `{"category":"bounces","suppressions":[{"created":1650895738,"email":"bounced.person@example.com","reason":"No such mailbox","status":"550"}],"next":"L3YzL2JvdW5jZXM="}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/esp/domains/mail.example.com/suppression/bounces", url.Values{
			"limit": {"1"},
			"start": {"abc"},
		})
	})
	defer srv.Close()

	page, err := api.ListDomainSuppressions(context.Background(), "mail.example.com", customerio.SuppressionTypeBounces, customerio.DomainSuppressionsOptions{
		Limit: 1,
		Start: "abc",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.DomainSuppressionPage{
		Category: customerio.SuppressionTypeBounces,
		Suppressions: []customerio.Suppression{
			{Created: 1650895738, Email: "bounced.person@example.com", Reason: "No such mailbox", Status: "550"},
		},
		Next: "L3YzL2JvdW5jZXM=",
	}
	if !reflect.DeepEqual(page, want) {
		t.Errorf("want %#v got %#v", want, page)
	}
}

func TestListDomainSuppressionsByEmail(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"suppressions":[]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/esp/domains/a%2Fb/suppression/spam_reports", url.Values{
			"email": {"person@example.com"},
		})
	})
	defer srv.Close()

	page, err := api.ListDomainSuppressions(context.Background(), "a/b", customerio.SuppressionTypeSpamReports, customerio.DomainSuppressionsOptions{
		Email: "person@example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Category != "" || len(page.Suppressions) != 0 || page.Next != "" {
		t.Errorf("expected an empty page, got %#v", page)
	}
}

func TestListDomainSuppressionsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"not found","status":"404"}]}`, nil)
	defer srv.Close()

	page, err := api.ListDomainSuppressions(context.Background(), "unknown.example.com", customerio.SuppressionTypeBounces, customerio.DomainSuppressionsOptions{})
	checkStatusError(t, err, http.StatusNotFound)
	if page != nil {
		t.Errorf("expected nil page, got %#v", page)
	}
}

func TestCreateSuppression(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{}`, func(req *http.Request) {
		expectAssetCall(t, req, "POST", "/v1/esp/suppression/bounces/person%2F1@example.com")
		if req.URL.RawQuery != "" {
			t.Errorf("expected no query, got %q", req.URL.RawQuery)
		}
		if got := req.Header.Get("Content-Type"); got != "" {
			t.Errorf("expected no Content-Type, got %q", got)
		}
	})
	defer srv.Close()

	if err := api.CreateSuppression(context.Background(), customerio.SuppressionTypeBounces, "person/1@example.com"); err != nil {
		t.Fatal(err)
	}
}

func TestCreateSuppressionReadOnlyType(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusBadRequest, `{"errors":[{"detail":"read-only","status":"400"}]}`, func(req *http.Request) {
		expectAssetCall(t, req, "POST", "/v1/esp/suppression/blocks/person@example.com")
	})
	defer srv.Close()

	checkStatusError(t, api.CreateSuppression(context.Background(), customerio.SuppressionTypeBlocks, "person@example.com"), http.StatusBadRequest)
}

func TestDeleteSuppression(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNoContent, ``, func(req *http.Request) {
		expectAssetCall(t, req, "DELETE", "/v1/esp/suppression/spam_reports/person@example.com")
		if req.URL.RawQuery != "" {
			t.Errorf("expected no query, got %q", req.URL.RawQuery)
		}
	})
	defer srv.Close()

	if err := api.DeleteSuppression(context.Background(), customerio.SuppressionTypeSpamReports, "person@example.com"); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteSuppressionError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusUnauthorized, `{"meta":{"error":"unauthorized"}}`, nil)
	defer srv.Close()

	checkStatusError(t, api.DeleteSuppression(context.Background(), customerio.SuppressionTypeBounces, "person@example.com"), http.StatusUnauthorized)
}
