package customerio_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestReportMetric(t *testing.T) {
	client, got, srv := trackAPIServer(t, http.StatusOK, "")
	defer srv.Close()

	err := client.ReportMetric(context.Background(), &customerio.ReportMetricRequest{
		DeliveryID: "dgOq0QQBAA",
		Metric:     "clicked",
		Timestamp:  1613063089,
		Recipient:  "jane@example.com",
		Href:       "https://example.com/offer",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(*got) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*got))
	}
	r := (*got)[0]
	if r.method != "POST" || r.path != "/api/v1/metrics" {
		t.Errorf("unexpected request %s %s", r.method, r.path)
	}
	checkBasicAuth(t, r)
	checkJSONBody(t, r, `{"delivery_id":"dgOq0QQBAA","metric":"clicked","timestamp":1613063089,"recipient":"jane@example.com","href":"https://example.com/offer"}`)
}

func TestReportMetricLeavesOutEmptyFields(t *testing.T) {
	client, got, srv := trackAPIServer(t, http.StatusOK, "")
	defer srv.Close()

	err := client.ReportMetric(context.Background(), &customerio.ReportMetricRequest{DeliveryID: "dgOq0QQBAA", Metric: "opened"})
	if err != nil {
		t.Fatal(err)
	}
	if len(*got) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*got))
	}
	checkJSONBody(t, (*got)[0], `{"delivery_id":"dgOq0QQBAA","metric":"opened"}`)

	err = client.ReportMetric(context.Background(), &customerio.ReportMetricRequest{
		DeliveryID: "dgOq0QQBAA",
		Metric:     "bounced",
		Reason:     "mailbox full",
	})
	if err != nil {
		t.Fatal(err)
	}
	checkJSONBody(t, (*got)[1], `{"delivery_id":"dgOq0QQBAA","metric":"bounced","reason":"mailbox full"}`)
}

func TestReportMetricParams(t *testing.T) {
	client, got, srv := trackAPIServer(t, http.StatusOK, "")
	defer srv.Close()
	ctx := context.Background()

	checkParamError(t, client.ReportMetric(ctx, nil), "req")
	checkParamError(t, client.ReportMetric(ctx, &customerio.ReportMetricRequest{Metric: "opened"}), "DeliveryID")
	if len(*got) != 0 {
		t.Errorf("expected no request, got %d", len(*got))
	}
}

// TestReportMetricRequiresMetric checks that a metric-less report fails with
// a ParamError before anything is sent: the API refuses it with a 400
// ("metric is required.").
func TestReportMetricRequiresMetric(t *testing.T) {
	client, got, srv := trackAPIServer(t, http.StatusOK, "")
	defer srv.Close()

	err := client.ReportMetric(context.Background(), &customerio.ReportMetricRequest{DeliveryID: "dgOq0QQBAA", Recipient: "jane@example.com"})
	checkParamError(t, err, "metric")
	if len(*got) != 0 {
		t.Errorf("expected no request, got %d", len(*got))
	}
}

func TestReportMetricError(t *testing.T) {
	client, _, srv := trackAPIServer(t, http.StatusBadRequest, `{"meta":{"error":"invalid metric 'read'."}}`)
	defer srv.Close()

	err := client.ReportMetric(context.Background(), &customerio.ReportMetricRequest{DeliveryID: "dgOq0QQBAA", Metric: "read"})
	var cioErr *customerio.CustomerIOError
	if !errors.As(err, &cioErr) || cioErr.StatusCode() != http.StatusBadRequest {
		t.Fatalf("expected a 400 *CustomerIOError, got %v", err)
	}
	if string(cioErr.Body()) != `{"meta":{"error":"invalid metric 'read'."}}` {
		t.Errorf("unexpected body %q", cioErr.Body())
	}
}

func TestReportMetricWithOneKeyClient(t *testing.T) {
	var auth, path string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		auth = req.Header.Get("Authorization")
		path = req.URL.Path
	}))
	defer srv.Close()

	client, err := customerio.NewClient("sk_us_secret", customerio.WithURL(srv.URL), customerio.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Track().ReportMetric(context.Background(), &customerio.ReportMetricRequest{DeliveryID: "dgOq0QQBAA", Metric: "opened"}); err != nil {
		t.Fatal(err)
	}
	if path != "/api/v1/metrics" {
		t.Errorf("unexpected path %s", path)
	}
	if auth != "Bearer sk_us_secret" {
		t.Errorf("expected Bearer auth, got %q", auth)
	}
}
