package customerio_test

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

// expectQuery checks the query string of a read call; a nil want means no query.
func expectQuery(t *testing.T, req *http.Request, want url.Values) {
	t.Helper()
	if want == nil {
		if req.URL.RawQuery != "" {
			t.Errorf("expected no query, got %q", req.URL.RawQuery)
		}
		return
	}
	if got := req.URL.Query(); !reflect.DeepEqual(got, want) {
		t.Errorf("expected query %v, got %v", want, got)
	}
}

func TestTransactionalMetricsCallsRejectInvalidParams(t *testing.T) {
	api, srv := transactionalAPIServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	_, err := api.GetTransactionalMessageMetrics(ctx, 0, customerio.TransactionalMetricsOptions{})
	checkParamError(t, err, "transactionalID")
	_, err = api.GetTransactionalMessageLinkMetrics(ctx, -1, customerio.LinkMetricsOptions{})
	checkParamError(t, err, "transactionalID")
}

func TestGetTransactionalMessageMetrics(t *testing.T) {
	response := `{"start":"x","end":"y","res":"days","metric":{"series":{"sent":[1,2],"opened":[0,1]}}}`
	api, srv := transactionalAPIServer(t, http.StatusOK, response, func(req *http.Request, body []byte) {
		expectTransactionalGet(t, req, body, "/v1/transactional/2/metrics")
		expectQuery(t, req, url.Values{"period": {"weeks"}, "steps": {"4"}})
	})
	defer srv.Close()

	report, err := api.GetTransactionalMessageMetrics(context.Background(), 2, customerio.TransactionalMetricsOptions{Period: customerio.MetricsPeriodWeeks, Steps: 4})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.MetricsReport{Series: customerio.MetricSeries{"sent": {1, 2}, "opened": {0, 1}}}
	if !reflect.DeepEqual(report, want) {
		t.Errorf("want %#v got %#v", want, report)
	}
}

func TestGetTransactionalMessageMetricsDefaults(t *testing.T) {
	api, srv := transactionalAPIServer(t, http.StatusOK, `{"metric":{"series":{}}}`, func(req *http.Request, body []byte) {
		expectTransactionalGet(t, req, body, "/v1/transactional/2/metrics")
		expectQuery(t, req, nil)
	})
	defer srv.Close()

	if _, err := api.GetTransactionalMessageMetrics(context.Background(), 2, customerio.TransactionalMetricsOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestGetTransactionalMessageMetricsNotFound(t *testing.T) {
	api, srv := transactionalAPIServer(t, http.StatusNotFound, `{"errors":[{"detail":"not found","status":"404"}]}`, nil)
	defer srv.Close()

	_, err := api.GetTransactionalMessageMetrics(context.Background(), 2, customerio.TransactionalMetricsOptions{})
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, cioErr.StatusCode())
	}
}

func TestGetTransactionalMessageLinkMetrics(t *testing.T) {
	response := `{"links":[{"link":{"id":1234,"href":"https://example.com"},"metric":{"series":{"clicked":[1,3],"human_clicked":[1,2]}}}]}`
	api, srv := transactionalAPIServer(t, http.StatusOK, response, func(req *http.Request, body []byte) {
		expectTransactionalGet(t, req, body, "/v1/transactional/2/metrics/links")
		expectQuery(t, req, url.Values{"period": {"hours"}, "steps": {"3"}, "unique": {"true"}})
	})
	defer srv.Close()

	links, err := api.GetTransactionalMessageLinkMetrics(context.Background(), 2, customerio.LinkMetricsOptions{Period: customerio.MetricsPeriodHours, Steps: 3, Unique: true})
	if err != nil {
		t.Fatal(err)
	}
	want := []customerio.LinkMetrics{{
		LinkID: 1234,
		Href:   "https://example.com",
		Series: customerio.MetricSeries{"clicked": {1, 3}, "human_clicked": {1, 2}},
	}}
	if !reflect.DeepEqual(links, want) {
		t.Errorf("want %#v got %#v", want, links)
	}
}

func TestGetTransactionalMessageLinkMetricsDefaults(t *testing.T) {
	api, srv := transactionalAPIServer(t, http.StatusOK, `{"links":[]}`, func(req *http.Request, body []byte) {
		expectTransactionalGet(t, req, body, "/v1/transactional/2/metrics/links")
		expectQuery(t, req, nil)
	})
	defer srv.Close()

	links, err := api.GetTransactionalMessageLinkMetrics(context.Background(), 2, customerio.LinkMetricsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 0 {
		t.Errorf("expected no links, got %#v", links)
	}
}

func TestGetTransactionalMessageLinkMetricsError(t *testing.T) {
	api, srv := transactionalAPIServer(t, http.StatusUnauthorized, `{"meta":{"error":"unauthorized"}}`, nil)
	defer srv.Close()

	_, err := api.GetTransactionalMessageLinkMetrics(context.Background(), 2, customerio.LinkMetricsOptions{})
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, cioErr.StatusCode())
	}
}
