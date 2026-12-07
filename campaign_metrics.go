package customerio

import (
	"context"
	"net/url"
	"strconv"
)

// CampaignMetricsReport is the answer to a campaign or campaign action metrics
// call: the MetricsReport, plus the window the API reported on.
type CampaignMetricsReport struct {
	MetricsReport
	// Start and End are the beginning and end of the window the API reported
	// on, as text in UTC, such as "2025-01-01 00:00:00 +0000 UTC".
	Start string
	End   string
	// Res is the resolution the API reported at: hours, days, weeks or
	// months.
	Res MetricsPeriod
}

// CampaignMetricsOptions narrows GetCampaignMetrics. The zero value asks for
// the API's defaults.
type CampaignMetricsOptions struct {
	// Version picks how the window is set. Send "2" with Start, End and Res
	// (all three required then) for an explicit window in the time zone TZ.
	// Left empty, the API uses its version 1 window, the last 45 days by day
	// in Eastern time.
	Version string
	// Start and End are the beginning and end of the window, as unix
	// timestamps in seconds. Version 2 only.
	Start int64
	End   int64
	// Res is the step of each point in the series, such as
	// MetricsPeriodDays. Version 2 only.
	Res MetricsPeriod
	// TZ is the time zone of the window, such as "America/New_York". The API
	// defaults to UTC. Version 2 only.
	TZ string
	// Type limits the report to one channel: "email", "webhook", "twilio",
	// "whatsapp", "slack", "push", "in_app" or "live_notification".
	Type string
}

func (o CampaignMetricsOptions) values() url.Values {
	q := CampaignActionMetricsOptions{Version: o.Version, Start: o.Start, End: o.End, Res: o.Res, TZ: o.TZ}.values()
	if o.Type != "" {
		q.Set("type", o.Type)
	}
	return q
}

// CampaignActionMetricsOptions narrows GetCampaignActionMetrics. It has no
// Type: the API reports on the action's own channel. The zero value asks for
// the API's defaults.
type CampaignActionMetricsOptions struct {
	// Version picks how the window is set. Send "2" with Start, End and Res
	// (all three required then) for an explicit window in the time zone TZ.
	// Left empty, the API uses its version 1 window, the last 45 days by day
	// in Eastern time.
	Version string
	// Start and End are the beginning and end of the window, as unix
	// timestamps in seconds. Version 2 only.
	Start int64
	End   int64
	// Res is the step of each point in the series, such as
	// MetricsPeriodDays. Version 2 only.
	Res MetricsPeriod
	// TZ is the time zone of the window, such as "America/New_York". The API
	// defaults to UTC. Version 2 only.
	TZ string
}

func (o CampaignActionMetricsOptions) values() url.Values {
	q := url.Values{}
	if o.Version != "" {
		q.Set("version", o.Version)
	}
	if o.Start != 0 {
		q.Set("start", strconv.FormatInt(o.Start, 10))
	}
	if o.End != 0 {
		q.Set("end", strconv.FormatInt(o.End, 10))
	}
	if o.Res != "" {
		q.Set("res", string(o.Res))
	}
	if o.TZ != "" {
		q.Set("tz", o.TZ)
	}
	return q
}

// JourneyMetrics holds a campaign's journey metrics. Each slice has one count
// per resolution step: the journeys that started in that step and went on to
// reach the metric.
type JourneyMetrics struct {
	// Started counts the people who met the trigger, before filters.
	Started []int `json:"started"`
	// Activated counts journeys that were not filtered out before their
	// first action.
	Activated []int `json:"activated"`
	// NeverActivated counts journeys filtered out before any action.
	NeverActivated []int `json:"never_activated"`
	// Messaged counts journeys that reached at least one non-delay action.
	Messaged []int `json:"messaged"`
	// Converted counts journeys that met the campaign's conversion goal.
	Converted []int `json:"converted"`
	// ExitedEarly counts journeys that stopped meeting the trigger or
	// filter.
	ExitedEarly []int `json:"exited_early"`
	// Finished counts journeys that reached the end.
	Finished []int `json:"finished"`
}

// campaignMetricsEnvelope is the wire shape of a campaign metrics answer.
type campaignMetricsEnvelope struct {
	metricsEnvelope
	Start string        `json:"start"`
	End   string        `json:"end"`
	Res   MetricsPeriod `json:"res"`
}

func (e campaignMetricsEnvelope) report() *CampaignMetricsReport {
	return &CampaignMetricsReport{MetricsReport: *e.metricsEnvelope.report(), Start: e.Start, End: e.End, Res: e.Res}
}

// GetCampaignMetrics reads the metrics of a campaign, per step, by sending a
// GET to /v1/campaigns/{id}/metrics.
func (c *APIClient) GetCampaignMetrics(ctx context.Context, campaignID int, opts CampaignMetricsOptions) (*CampaignMetricsReport, error) {
	if campaignID <= 0 {
		return nil, ParamError{Param: "campaignID"}
	}

	var resp campaignMetricsEnvelope
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/campaigns/%d/metrics", campaignID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return resp.report(), nil
}

// GetCampaignMetricsLinks reads the click metrics of each tracked link in a
// campaign by sending a GET to /v1/campaigns/{id}/metrics/links.
func (c *APIClient) GetCampaignMetricsLinks(ctx context.Context, campaignID int, opts LinkMetricsOptions) ([]LinkMetrics, error) {
	if campaignID <= 0 {
		return nil, ParamError{Param: "campaignID"}
	}

	var resp linkMetricsEnvelope
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/campaigns/%d/metrics/links", campaignID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return resp.links(), nil
}

// GetCampaignActionMetrics reads the metrics of one campaign action, per
// step, by sending a GET to /v1/campaigns/{id}/actions/{action_id}/metrics.
// Pass a multi-language message's MultiLanguageBranchActionID as actionID to
// get totals across its variants plus a per-variant breakdown in
// LanguageVariants.
func (c *APIClient) GetCampaignActionMetrics(ctx context.Context, campaignID, actionID int, opts CampaignActionMetricsOptions) (*CampaignMetricsReport, error) {
	if campaignID <= 0 {
		return nil, ParamError{Param: "campaignID"}
	}
	if actionID <= 0 {
		return nil, ParamError{Param: "actionID"}
	}

	var resp campaignMetricsEnvelope
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/campaigns/%d/actions/%d/metrics", campaignID, actionID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return resp.report(), nil
}

// GetCampaignActionMetricsLinks reads the click metrics of each tracked link
// in one campaign action by sending a GET to
// /v1/campaigns/{id}/actions/{action_id}/metrics/links. Set opts.Unique to
// count unique clicks.
func (c *APIClient) GetCampaignActionMetricsLinks(ctx context.Context, campaignID, actionID int, opts LinkMetricsOptions) ([]LinkMetrics, error) {
	if campaignID <= 0 {
		return nil, ParamError{Param: "campaignID"}
	}
	if actionID <= 0 {
		return nil, ParamError{Param: "actionID"}
	}

	var resp linkMetricsEnvelope
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/campaigns/%d/actions/%d/metrics/links", campaignID, actionID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return resp.links(), nil
}

// GetCampaignJourneyMetrics reads a campaign's journey metrics by sending a
// GET to /v1/campaigns/{id}/journey_metrics. start and end are unix
// timestamps in seconds and resolution is the step of each count, such as
// MetricsPeriodDays. All three are required: a zero start or end, or an empty
// resolution, returns a ParamError without sending a request.
func (c *APIClient) GetCampaignJourneyMetrics(ctx context.Context, campaignID int, start, end int64, resolution MetricsPeriod) (*JourneyMetrics, error) {
	if campaignID <= 0 {
		return nil, ParamError{Param: "campaignID"}
	}
	if start == 0 {
		return nil, ParamError{Param: "start"}
	}
	if end == 0 {
		return nil, ParamError{Param: "end"}
	}
	if resolution == "" {
		return nil, ParamError{Param: "resolution"}
	}

	q := url.Values{}
	q.Set("start", strconv.FormatInt(start, 10))
	q.Set("end", strconv.FormatInt(end, 10))
	q.Set("resolution", string(resolution))

	var resp struct {
		JourneyMetric JourneyMetrics `json:"journey_metric"`
	}
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/campaigns/%d/journey_metrics", campaignID), q), &resp); err != nil {
		return nil, err
	}
	return &resp.JourneyMetric, nil
}
