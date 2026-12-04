package customerio_test

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestBroadcastMetricsCallsRejectInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	_, err := api.GetBroadcastMetrics(ctx, 0, customerio.MetricsOptions{})
	checkParamError(t, err, "broadcastID")
	_, err = api.GetBroadcastMetricsLinks(ctx, 0, customerio.LinkMetricsOptions{})
	checkParamError(t, err, "broadcastID")
	_, err = api.GetBroadcastActionMetrics(ctx, 0, 96, customerio.ActionMetricsOptions{})
	checkParamError(t, err, "broadcastID")
	_, err = api.GetBroadcastActionMetrics(ctx, 2, 0, customerio.ActionMetricsOptions{})
	checkParamError(t, err, "actionID")
	_, err = api.GetBroadcastActionMetricsLinks(ctx, 0, 96, customerio.LinkMetricsOptions{})
	checkParamError(t, err, "broadcastID")
	_, err = api.GetBroadcastActionMetricsLinks(ctx, 2, 0, customerio.LinkMetricsOptions{})
	checkParamError(t, err, "actionID")
}

func TestGetBroadcastMetrics(t *testing.T) {
	response := `{"metric":{"series":{"sent":[1,2],"opened":[0,1]}},"start":"x","end":"y","res":"days"}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/broadcasts/2/metrics", url.Values{"period": {"weeks"}, "steps": {"4"}, "type": {"email"}})
	})
	defer srv.Close()

	report, err := api.GetBroadcastMetrics(context.Background(), 2, customerio.MetricsOptions{Period: customerio.MetricsPeriodWeeks, Steps: 4, Type: "email"})
	if err != nil {
		t.Fatal(err)
	}
	want := customerio.MetricSeries{"sent": {1, 2}, "opened": {0, 1}}
	if !reflect.DeepEqual(report.Series, want) {
		t.Errorf("want %#v got %#v", want, report.Series)
	}
	if report.LanguageVariants != nil {
		t.Errorf("expected no language variants, got %#v", report.LanguageVariants)
	}
}

func TestGetBroadcastMetricsDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"metric":{"series":{}}}`, func(req *http.Request) {
		if req.URL.RawQuery != "" {
			t.Errorf("expected no query, got %q", req.URL.RawQuery)
		}
	})
	defer srv.Close()

	if _, err := api.GetBroadcastMetrics(context.Background(), 2, customerio.MetricsOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestGetBroadcastMetricsLinks(t *testing.T) {
	response := `{"links":[{"link":{"id":1234,"href":"https://example.com"},"metric":{"series":{"clicked":[1,3],"human_clicked":[1,2]}}}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/broadcasts/2/metrics/links", url.Values{"period": {"days"}, "unique": {"true"}})
	})
	defer srv.Close()

	links, err := api.GetBroadcastMetricsLinks(context.Background(), 2, customerio.LinkMetricsOptions{Period: customerio.MetricsPeriodDays, Unique: true})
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

func TestGetBroadcastActionMetrics(t *testing.T) {
	response := `{"metric":{"series":{"sent":[3,4]}},"language_variants":{"96":{"language":"","default":true,"series":{"sent":[2,2]}},"97":{"language":"fr","default":false,"series":{"sent":[1,2]}}}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/broadcasts/2/actions/23/metrics", url.Values{"period": {"weeks"}, "steps": {"2"}})
		expectNoType(t, req)
	})
	defer srv.Close()

	report, err := api.GetBroadcastActionMetrics(context.Background(), 2, 23, customerio.ActionMetricsOptions{Period: customerio.MetricsPeriodWeeks, Steps: 2})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.MetricsReport{
		Series: customerio.MetricSeries{"sent": {3, 4}},
		LanguageVariants: map[string]customerio.LanguageVariantMetrics{
			"96": {Default: true, Series: customerio.MetricSeries{"sent": {2, 2}}},
			"97": {Language: "fr", Series: customerio.MetricSeries{"sent": {1, 2}}},
		},
	}
	if !reflect.DeepEqual(report, want) {
		t.Errorf("want %#v got %#v", want, report)
	}
}

// expectNoType fails the test if a broadcast action metrics request sends
// type: the API reports on the action's own channel and ignores it.
func expectNoType(t *testing.T, req *http.Request) {
	t.Helper()
	if req.URL.Query().Has("type") {
		t.Errorf("expected no type for an action metrics call, got %q", req.URL.RawQuery)
	}
}

func TestGetBroadcastActionMetricsDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"metric":{"series":{}}}`, func(req *http.Request) {
		if req.URL.RawQuery != "" {
			t.Errorf("expected no query, got %q", req.URL.RawQuery)
		}
	})
	defer srv.Close()

	if _, err := api.GetBroadcastActionMetrics(context.Background(), 2, 23, customerio.ActionMetricsOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestGetBroadcastActionMetricsLinks(t *testing.T) {
	response := `{"links":[{"link":{"id":7,"href":"mailto:help@example.com"},"metric":{"series":{"clicked":[0,1]}}}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/broadcasts/2/actions/96/metrics/links", url.Values{"period": {"hours"}, "steps": {"3"}, "unique": {"true"}})
		expectNoType(t, req)
	})
	defer srv.Close()

	links, err := api.GetBroadcastActionMetricsLinks(context.Background(), 2, 96, customerio.LinkMetricsOptions{Period: customerio.MetricsPeriodHours, Steps: 3, Unique: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 || links[0].LinkID != 7 || links[0].Href != "mailto:help@example.com" || !reflect.DeepEqual(links[0].Series, customerio.MetricSeries{"clicked": {0, 1}}) {
		t.Errorf("unexpected links: %#v", links)
	}
}
