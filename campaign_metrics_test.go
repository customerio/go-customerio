package customerio_test

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestCampaignMetricsCallsRejectInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	_, err := api.GetCampaignMetrics(ctx, 0, customerio.CampaignMetricsOptions{})
	checkParamError(t, err, "campaignID")
	_, err = api.GetCampaignMetricsLinks(ctx, -1, customerio.LinkMetricsOptions{})
	checkParamError(t, err, "campaignID")
	_, err = api.GetCampaignActionMetrics(ctx, 0, 96, customerio.CampaignActionMetricsOptions{})
	checkParamError(t, err, "campaignID")
	_, err = api.GetCampaignActionMetrics(ctx, 5, 0, customerio.CampaignActionMetricsOptions{})
	checkParamError(t, err, "actionID")
	_, err = api.GetCampaignActionMetricsLinks(ctx, 0, 96, customerio.LinkMetricsOptions{})
	checkParamError(t, err, "campaignID")
	_, err = api.GetCampaignActionMetricsLinks(ctx, 5, 0, customerio.LinkMetricsOptions{})
	checkParamError(t, err, "actionID")
	_, err = api.GetCampaignJourneyMetrics(ctx, 0, 1735718400, 1736323200, customerio.MetricsPeriodDays)
	checkParamError(t, err, "campaignID")
	_, err = api.GetCampaignJourneyMetrics(ctx, 5, 0, 1736323200, customerio.MetricsPeriodDays)
	checkParamError(t, err, "start")
	_, err = api.GetCampaignJourneyMetrics(ctx, 5, 1735718400, 0, customerio.MetricsPeriodDays)
	checkParamError(t, err, "end")
	_, err = api.GetCampaignJourneyMetrics(ctx, 5, 1735718400, 1736323200, "")
	checkParamError(t, err, "resolution")
}

func TestGetCampaignMetrics(t *testing.T) {
	response := `{"start":"2025-01-01 00:00:00 +0000 UTC","end":"2025-01-15 00:00:00 +0000 UTC","res":"weeks","metric":{"series":{"sent":[1,2],"opened":[0,1]}}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5/metrics", url.Values{
			"version": {"2"},
			"start":   {"1735689600"},
			"end":     {"1736899200"},
			"res":     {"weeks"},
			"tz":      {"America/New_York"},
			"type":    {"email"},
		})
	})
	defer srv.Close()

	report, err := api.GetCampaignMetrics(context.Background(), 5, customerio.CampaignMetricsOptions{
		Version: "2",
		Start:   1735689600,
		End:     1736899200,
		Res:     customerio.MetricsPeriodWeeks,
		TZ:      "America/New_York",
		Type:    "email",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.CampaignMetricsReport{
		MetricsReport: customerio.MetricsReport{Series: customerio.MetricSeries{"sent": {1, 2}, "opened": {0, 1}}},
		Start:         "2025-01-01 00:00:00 +0000 UTC",
		End:           "2025-01-15 00:00:00 +0000 UTC",
		Res:           customerio.MetricsPeriodWeeks,
	}
	if !reflect.DeepEqual(report, want) {
		t.Errorf("want %#v got %#v", want, report)
	}
}

func TestGetCampaignMetricsDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"start":"x","end":"y","res":"days","metric":{"series":{}}}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5/metrics", nil)
	})
	defer srv.Close()

	report, err := api.GetCampaignMetrics(context.Background(), 5, customerio.CampaignMetricsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if report.Res != customerio.MetricsPeriodDays || report.LanguageVariants != nil {
		t.Errorf("unexpected report: %#v", report)
	}
}

func TestGetCampaignMetricsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusBadRequest, `{"errors":[{"detail":"invalid res value","status":"400"}]}`, nil)
	defer srv.Close()

	report, err := api.GetCampaignMetrics(context.Background(), 5, customerio.CampaignMetricsOptions{Version: "2"})
	checkStatusError(t, err, http.StatusBadRequest)
	if report != nil {
		t.Errorf("expected nil report, got %#v", report)
	}
}

func TestGetCampaignMetricsLinks(t *testing.T) {
	response := `{"links":[{"link":{"id":1234,"href":"https://example.com"},"metric":{"series":{"clicked":[1,3],"human_clicked":[1,2]}}}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5/metrics/links", url.Values{"period": {"weeks"}, "steps": {"4"}, "unique": {"true"}})
	})
	defer srv.Close()

	links, err := api.GetCampaignMetricsLinks(context.Background(), 5, customerio.LinkMetricsOptions{Period: customerio.MetricsPeriodWeeks, Steps: 4, Unique: true})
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

func TestGetCampaignMetricsLinksDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"links":[]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5/metrics/links", nil)
	})
	defer srv.Close()

	links, err := api.GetCampaignMetricsLinks(context.Background(), 5, customerio.LinkMetricsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 0 {
		t.Errorf("expected no links, got %#v", links)
	}
}

func TestGetCampaignActionMetrics(t *testing.T) {
	response := `{"start":"s","end":"e","res":"days","metric":{"series":{"sent":[3,4]}},"language_variants":{"96":{"language":"","default":true,"series":{"sent":[2,2]}},"97":{"language":"fr","default":false,"series":{"sent":[1,2]}}}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5/actions/23/metrics", url.Values{
			"version": {"2"},
			"start":   {"1735689600"},
			"end":     {"1735862400"},
			"res":     {"days"},
			"tz":      {"UTC"},
		})
		expectNoType(t, req)
	})
	defer srv.Close()

	report, err := api.GetCampaignActionMetrics(context.Background(), 5, 23, customerio.CampaignActionMetricsOptions{
		Version: "2",
		Start:   1735689600,
		End:     1735862400,
		Res:     customerio.MetricsPeriodDays,
		TZ:      "UTC",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.CampaignMetricsReport{
		MetricsReport: customerio.MetricsReport{
			Series: customerio.MetricSeries{"sent": {3, 4}},
			LanguageVariants: map[string]customerio.LanguageVariantMetrics{
				"96": {Default: true, Series: customerio.MetricSeries{"sent": {2, 2}}},
				"97": {Language: "fr", Series: customerio.MetricSeries{"sent": {1, 2}}},
			},
		},
		Start: "s",
		End:   "e",
		Res:   customerio.MetricsPeriodDays,
	}
	if !reflect.DeepEqual(report, want) {
		t.Errorf("want %#v got %#v", want, report)
	}
}

func TestGetCampaignActionMetricsDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"metric":{"series":{}}}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5/actions/23/metrics", nil)
	})
	defer srv.Close()

	if _, err := api.GetCampaignActionMetrics(context.Background(), 5, 23, customerio.CampaignActionMetricsOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestGetCampaignActionMetricsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"action does not send message","status":"404"}]}`, nil)
	defer srv.Close()

	report, err := api.GetCampaignActionMetrics(context.Background(), 5, 23, customerio.CampaignActionMetricsOptions{})
	checkStatusError(t, err, http.StatusNotFound)
	if report != nil {
		t.Errorf("expected nil report, got %#v", report)
	}
}

func TestGetCampaignActionMetricsLinks(t *testing.T) {
	response := `{"links":[{"link":{"id":7,"href":"mailto:help@example.com"},"metric":{"series":{"clicked":[0,1]}}}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5/actions/96/metrics/links", url.Values{"period": {"hours"}, "steps": {"3"}, "unique": {"true"}})
		expectNoType(t, req)
	})
	defer srv.Close()

	links, err := api.GetCampaignActionMetricsLinks(context.Background(), 5, 96, customerio.LinkMetricsOptions{Period: customerio.MetricsPeriodHours, Steps: 3, Unique: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 || links[0].LinkID != 7 || links[0].Href != "mailto:help@example.com" || !reflect.DeepEqual(links[0].Series, customerio.MetricSeries{"clicked": {0, 1}}) {
		t.Errorf("unexpected links: %#v", links)
	}
}

func TestGetCampaignActionMetricsLinksDefaultsAndError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"links":[]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5/actions/96/metrics/links", nil)
	})
	defer srv.Close()

	if _, err := api.GetCampaignActionMetricsLinks(context.Background(), 5, 96, customerio.LinkMetricsOptions{}); err != nil {
		t.Fatal(err)
	}

	api, srv2 := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"not found","status":"404"}]}`, nil)
	defer srv2.Close()

	links, err := api.GetCampaignActionMetricsLinks(context.Background(), 5, 96, customerio.LinkMetricsOptions{})
	checkStatusError(t, err, http.StatusNotFound)
	if links != nil {
		t.Errorf("expected nil links, got %#v", links)
	}
}

func TestGetCampaignJourneyMetrics(t *testing.T) {
	response := `{"journey_metric":{"started":[3,1],"activated":[2,1],"never_activated":[1,0],"messaged":[2,1],"converted":[1,0],"exited_early":[0,1],"finished":[1,0]}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5/journey_metrics", url.Values{
			"start":      {"1735718400"},
			"end":        {"1735804800"},
			"resolution": {"days"},
		})
	})
	defer srv.Close()

	metrics, err := api.GetCampaignJourneyMetrics(context.Background(), 5, 1735718400, 1735804800, customerio.MetricsPeriodDays)
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.JourneyMetrics{
		Started:        []int{3, 1},
		Activated:      []int{2, 1},
		NeverActivated: []int{1, 0},
		Messaged:       []int{2, 1},
		Converted:      []int{1, 0},
		ExitedEarly:    []int{0, 1},
		Finished:       []int{1, 0},
	}
	if !reflect.DeepEqual(metrics, want) {
		t.Errorf("want %#v got %#v", want, metrics)
	}
}

func TestGetCampaignJourneyMetricsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusBadRequest, `{"errors":[{"detail":"start time occurred after the end time","status":"400"}]}`, nil)
	defer srv.Close()

	metrics, err := api.GetCampaignJourneyMetrics(context.Background(), 5, 1735804800, 1735718400, customerio.MetricsPeriodMonths)
	checkStatusError(t, err, http.StatusBadRequest)
	if metrics != nil {
		t.Errorf("expected nil metrics, got %#v", metrics)
	}
}
