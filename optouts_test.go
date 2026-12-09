package customerio_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestListOptouts(t *testing.T) {
	response := `{"optouts":[{"customer_id":"abc123","cio_id":"cio_03000001","optouts":[{"channel":"sms","from":"+15551234567","name":"Support"},{"channel":"whatsapp","from":"+15559876543"}]},{"cio_id":"cio_03000002","optouts":[{"channel":"sms","from":"+15551234567"}]}],"next":"MTox"}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/optouts", url.Values{
			"from":  {"+15551234567"},
			"start": {"MTow"},
			"limit": {"2"},
		})
		if got := req.URL.RawQuery; got != "from=%2B15551234567&limit=2&start=MTow" {
			t.Errorf("unexpected raw query %q", got)
		}
	})
	defer srv.Close()

	page, err := api.ListOptouts(context.Background(), customerio.ListOptoutsOptions{
		From:  "+15551234567",
		Start: "MTow",
		Limit: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "MTox" || len(page.Optouts) != 2 {
		t.Fatalf("unexpected page: %#v", page)
	}
	p := page.Optouts[0]
	if p.CustomerID != "abc123" || p.CioID != "cio_03000001" || len(p.Optouts) != 2 {
		t.Fatalf("unexpected person: %#v", p)
	}
	if got := p.Optouts[0]; got != (customerio.CustomerOptout{From: "+15551234567", Channel: "sms", Name: "Support"}) {
		t.Errorf("unexpected sms opt-out: %#v", got)
	}
	if got := p.Optouts[1]; got != (customerio.CustomerOptout{From: "+15559876543", Channel: "whatsapp"}) {
		t.Errorf("unexpected whatsapp opt-out: %#v", got)
	}
	if q := page.Optouts[1]; q.CustomerID != "" || q.CioID != "cio_03000002" || len(q.Optouts) != 1 {
		t.Errorf("unexpected person without an id: %#v", q)
	}
}

func TestListOptoutsDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"optouts":[]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/optouts", nil)
		if req.URL.RawQuery != "" {
			t.Errorf("expected no query, got %q", req.URL.RawQuery)
		}
	})
	defer srv.Close()

	page, err := api.ListOptouts(context.Background(), customerio.ListOptoutsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "" || len(page.Optouts) != 0 {
		t.Errorf("unexpected page: %#v", page)
	}
}

func TestListOptoutsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusBadRequest, `{"meta":{"error":"invalid cursor"}}`, nil)
	defer srv.Close()

	page, err := api.ListOptouts(context.Background(), customerio.ListOptoutsOptions{Start: "not-a-cursor"})
	if page != nil {
		t.Errorf("expected no page, got %#v", page)
	}
	var cioErr *customerio.CustomerIOError
	if !errors.As(err, &cioErr) || cioErr.StatusCode() != http.StatusBadRequest {
		t.Fatalf("expected a 400 *CustomerIOError, got %v", err)
	}
}
