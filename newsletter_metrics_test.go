package customerio_test

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestNewsletterMetricsCallsRejectInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	_, err := api.GetNewsletterMetrics(ctx, 0, customerio.NewsletterMetricsOptions{})
	checkParamError(t, err, "newsletterID")
	_, err = api.GetNewsletterMetricsLinks(ctx, -1, customerio.LinkMetricsOptions{})
	checkParamError(t, err, "newsletterID")
	_, err = api.GetNewsletterContentMetrics(ctx, 0, 45, customerio.NewsletterMetricsOptions{})
	checkParamError(t, err, "newsletterID")
	_, err = api.GetNewsletterContentMetrics(ctx, 72, 0, customerio.NewsletterMetricsOptions{})
	checkParamError(t, err, "contentID")
	_, err = api.GetNewsletterContentMetricsLinks(ctx, 0, 45, customerio.LinkMetricsOptions{})
	checkParamError(t, err, "newsletterID")
	_, err = api.GetNewsletterContentMetricsLinks(ctx, 72, -1, customerio.LinkMetricsOptions{})
	checkParamError(t, err, "contentID")
}

func TestGetNewsletterMetrics(t *testing.T) {
	response := `{"start":"s","end":"e","res":"weeks","metric":{"series":{"sent":[1,2],"opened":[0,1]}}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/72/metrics", url.Values{"period": {"weeks"}, "steps": {"4"}})
	})
	defer srv.Close()

	report, err := api.GetNewsletterMetrics(context.Background(), 72, customerio.NewsletterMetricsOptions{Period: customerio.MetricsPeriodWeeks, Steps: 4})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.MetricsReport{Series: customerio.MetricSeries{"sent": {1, 2}, "opened": {0, 1}}}
	if !reflect.DeepEqual(report, want) {
		t.Errorf("want %#v got %#v", want, report)
	}
}

func TestGetNewsletterMetricsDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"metric":{"series":{}}}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/72/metrics", nil)
	})
	defer srv.Close()

	if _, err := api.GetNewsletterMetrics(context.Background(), 72, customerio.NewsletterMetricsOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestGetNewsletterMetricsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"newsletter not found","status":"404"}]}`, nil)
	defer srv.Close()

	report, err := api.GetNewsletterMetrics(context.Background(), 72, customerio.NewsletterMetricsOptions{})
	checkStatusError(t, err, http.StatusNotFound)
	if report != nil {
		t.Errorf("expected nil report, got %#v", report)
	}
}

func TestGetNewsletterMetricsLinks(t *testing.T) {
	response := `{"links":[{"link":{"id":1234,"href":"https://example.com"},"metric":{"series":{"clicked":[1,3],"human_clicked":[1,2]}}}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/72/metrics/links", url.Values{"period": {"days"}, "steps": {"7"}, "unique": {"true"}})
	})
	defer srv.Close()

	links, err := api.GetNewsletterMetricsLinks(context.Background(), 72, customerio.LinkMetricsOptions{Period: customerio.MetricsPeriodDays, Steps: 7, Unique: true})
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

func TestGetNewsletterMetricsLinksDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"links":[]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/72/metrics/links", nil)
	})
	defer srv.Close()

	links, err := api.GetNewsletterMetricsLinks(context.Background(), 72, customerio.LinkMetricsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 0 {
		t.Errorf("expected no links, got %#v", links)
	}
}

func TestGetNewsletterContentMetrics(t *testing.T) {
	response := `{"metric":{"series":{"sent":[3,4],"delivered":[3,3]}}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/72/contents/178/metrics", url.Values{"period": {"hours"}, "steps": {"24"}})
	})
	defer srv.Close()

	report, err := api.GetNewsletterContentMetrics(context.Background(), 72, 178, customerio.NewsletterMetricsOptions{Period: customerio.MetricsPeriodHours, Steps: 24})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.MetricsReport{Series: customerio.MetricSeries{"sent": {3, 4}, "delivered": {3, 3}}}
	if !reflect.DeepEqual(report, want) {
		t.Errorf("want %#v got %#v", want, report)
	}
}

func TestGetNewsletterContentMetricsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusBadRequest, `{"errors":[{"detail":"invalid metrics request","status":"400"}]}`, nil)
	defer srv.Close()

	report, err := api.GetNewsletterContentMetrics(context.Background(), 72, 178, customerio.NewsletterMetricsOptions{})
	checkStatusError(t, err, http.StatusBadRequest)
	if report != nil {
		t.Errorf("expected nil report, got %#v", report)
	}
}

func TestGetNewsletterContentMetricsLinks(t *testing.T) {
	response := `{"links":[{"link":{"id":99,"href":"mailto:hi@example.com"},"metric":{"series":{"clicked":[0,2]}}}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/72/contents/178/metrics/links", url.Values{"period": {"months"}, "steps": {"12"}})
	})
	defer srv.Close()

	links, err := api.GetNewsletterContentMetricsLinks(context.Background(), 72, 178, customerio.LinkMetricsOptions{Period: customerio.MetricsPeriodMonths, Steps: 12})
	if err != nil {
		t.Fatal(err)
	}
	want := []customerio.LinkMetrics{{LinkID: 99, Href: "mailto:hi@example.com", Series: customerio.MetricSeries{"clicked": {0, 2}}}}
	if !reflect.DeepEqual(links, want) {
		t.Errorf("want %#v got %#v", want, links)
	}
}

func TestGetNewsletterContentMetricsLinksUnique(t *testing.T) {
	response := `{"links":[{"link":{"id":99,"href":"https://example.com"},"metric":{"series":{"clicked":[0,1]}}}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/72/contents/178/metrics/links", url.Values{"period": {"months"}, "steps": {"12"}, "unique": {"true"}})
	})
	defer srv.Close()

	links, err := api.GetNewsletterContentMetricsLinks(context.Background(), 72, 178, customerio.LinkMetricsOptions{Period: customerio.MetricsPeriodMonths, Steps: 12, Unique: true})
	if err != nil {
		t.Fatal(err)
	}
	want := []customerio.LinkMetrics{{LinkID: 99, Href: "https://example.com", Series: customerio.MetricSeries{"clicked": {0, 1}}}}
	if !reflect.DeepEqual(links, want) {
		t.Errorf("want %#v got %#v", want, links)
	}
}

func TestGetNewsletterContentMetricsLinksDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"links":[]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/72/contents/178/metrics/links", nil)
	})
	defer srv.Close()

	links, err := api.GetNewsletterContentMetricsLinks(context.Background(), 72, 178, customerio.LinkMetricsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 0 {
		t.Errorf("expected no links, got %#v", links)
	}
}

func TestGetNewsletterContentMetricsLinksError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"not found","status":"404"}]}`, nil)
	defer srv.Close()

	links, err := api.GetNewsletterContentMetricsLinks(context.Background(), 72, 178, customerio.LinkMetricsOptions{})
	checkStatusError(t, err, http.StatusNotFound)
	if links != nil {
		t.Errorf("expected nil links, got %#v", links)
	}
}
