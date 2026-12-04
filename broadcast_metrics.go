package customerio

import (
	"context"
	"net/url"
	"strconv"
)

// MetricSeries holds metric counts over time, keyed by metric name (such as
// "sent", "delivered", "opened" or "clicked"). Each slice runs from the oldest
// period to the newest. Keys follow the API, so new metrics show up without an
// SDK change.
type MetricSeries map[string][]int

// MetricsReport is the answer to a metrics call: counts per period for each
// metric.
type MetricsReport struct {
	// Series holds the counts per period for each metric. For a multi-language
	// message read by its multi_language_branch_action_id, these are totals
	// across its language variants.
	Series MetricSeries
	// LanguageVariants breaks the counts down per language variant, keyed by
	// the variant's action ID. It is only set for a multi-language message
	// read by its multi_language_branch_action_id.
	LanguageVariants map[string]LanguageVariantMetrics
}

// LanguageVariantMetrics holds the metrics of one language variant of a
// multi-language message.
type LanguageVariantMetrics struct {
	// Language is the variant's language code; empty for the default variant.
	Language string `json:"language"`
	// Default is true for the variant people get when no other matches their
	// language.
	Default bool `json:"default"`
	// Series holds the counts per period for each metric.
	Series MetricSeries `json:"series"`
}

// LinkMetrics holds the click metrics of one tracked link in a message.
type LinkMetrics struct {
	// LinkID identifies the link.
	LinkID int
	// Href is the link destination, such as a URL or mailto.
	Href string
	// Series holds the counts per period for each click metric.
	Series MetricSeries
}

// MetricsPeriod is the unit of time each step of a metrics report covers.
type MetricsPeriod string

const (
	MetricsPeriodHours  MetricsPeriod = "hours"
	MetricsPeriodDays   MetricsPeriod = "days"
	MetricsPeriodWeeks  MetricsPeriod = "weeks"
	MetricsPeriodMonths MetricsPeriod = "months"
)

// MetricsOptions narrows a metrics report. The zero value asks for the API's
// defaults.
type MetricsOptions struct {
	// Period is the unit of time for each step. The API defaults to days.
	Period MetricsPeriod
	// Steps is how many periods to report, at least 2. Zero leaves it to the
	// API, which reports the maximum for the period.
	Steps int
	// Type limits the report to one channel: "email", "webhook", "twilio",
	// "whatsapp", "slack", "push", "web_push", "in_app" or
	// "live_notification".
	Type string
}

func (o MetricsOptions) values() url.Values {
	q := url.Values{}
	if o.Period != "" {
		q.Set("period", string(o.Period))
	}
	if o.Steps != 0 {
		q.Set("steps", strconv.Itoa(o.Steps))
	}
	if o.Type != "" {
		q.Set("type", o.Type)
	}
	return q
}

// ActionMetricsOptions narrows a metrics report for one broadcast action. It
// has no Type: the API reports on the action's own channel. The zero value
// asks for the API's defaults.
type ActionMetricsOptions struct {
	// Period is the unit of time for each step. The API defaults to days.
	Period MetricsPeriod
	// Steps is how many periods to report, at least 2. Zero leaves it to the
	// API, which reports the maximum for the period.
	Steps int
}

func (o ActionMetricsOptions) values() url.Values {
	return MetricsOptions{Period: o.Period, Steps: o.Steps}.values()
}

// LinkMetricsOptions narrows a link metrics report. The zero value asks for
// the API's defaults.
type LinkMetricsOptions struct {
	// Period is the unit of time for each step. The API defaults to days.
	Period MetricsPeriod
	// Steps is how many periods to report, at least 2. Zero leaves it to the
	// API, which reports the maximum for the period.
	Steps int
	// Unique counts unique clicks per link instead of total clicks.
	Unique bool
}

func (o LinkMetricsOptions) values() url.Values {
	q := MetricsOptions{Period: o.Period, Steps: o.Steps}.values()
	if o.Unique {
		q.Set("unique", "true")
	}
	return q
}

// metricsEnvelope is the wire shape of a metrics answer.
type metricsEnvelope struct {
	Metric struct {
		Series MetricSeries `json:"series"`
	} `json:"metric"`
	LanguageVariants map[string]LanguageVariantMetrics `json:"language_variants"`
}

func (e metricsEnvelope) report() *MetricsReport {
	return &MetricsReport{Series: e.Metric.Series, LanguageVariants: e.LanguageVariants}
}

// linkMetricsEnvelope is the wire shape of a link metrics answer.
type linkMetricsEnvelope struct {
	Links []struct {
		Link struct {
			ID   int    `json:"id"`
			Href string `json:"href"`
		} `json:"link"`
		Metric struct {
			Series MetricSeries `json:"series"`
		} `json:"metric"`
	} `json:"links"`
}

func (e linkMetricsEnvelope) links() []LinkMetrics {
	links := make([]LinkMetrics, 0, len(e.Links))
	for _, l := range e.Links {
		links = append(links, LinkMetrics{LinkID: l.Link.ID, Href: l.Link.Href, Series: l.Metric.Series})
	}
	return links
}

// GetBroadcastMetrics reads the metrics of a broadcast, per period, by
// sending a GET to /v1/broadcasts/{id}/metrics.
func (c *APIClient) GetBroadcastMetrics(ctx context.Context, broadcastID int, opts MetricsOptions) (*MetricsReport, error) {
	if broadcastID <= 0 {
		return nil, ParamError{Param: "broadcastID"}
	}

	var resp metricsEnvelope
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/broadcasts/%d/metrics", broadcastID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return resp.report(), nil
}

// GetBroadcastMetricsLinks reads the click metrics of each tracked link in a
// broadcast by sending a GET to /v1/broadcasts/{id}/metrics/links.
func (c *APIClient) GetBroadcastMetricsLinks(ctx context.Context, broadcastID int, opts LinkMetricsOptions) ([]LinkMetrics, error) {
	if broadcastID <= 0 {
		return nil, ParamError{Param: "broadcastID"}
	}

	var resp linkMetricsEnvelope
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/broadcasts/%d/metrics/links", broadcastID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return resp.links(), nil
}

// GetBroadcastActionMetrics reads the metrics of one broadcast action, per
// period, by sending a GET to /v1/broadcasts/{id}/actions/{action_id}/metrics.
// Pass a multi-language message's MultiLanguageBranchActionID as actionID to
// get totals across its variants plus a per-variant breakdown in
// LanguageVariants.
func (c *APIClient) GetBroadcastActionMetrics(ctx context.Context, broadcastID, actionID int, opts ActionMetricsOptions) (*MetricsReport, error) {
	if broadcastID <= 0 {
		return nil, ParamError{Param: "broadcastID"}
	}
	if actionID <= 0 {
		return nil, ParamError{Param: "actionID"}
	}

	var resp metricsEnvelope
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/broadcasts/%d/actions/%d/metrics", broadcastID, actionID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return resp.report(), nil
}

// GetBroadcastActionMetricsLinks reads the click metrics of each tracked link
// in one broadcast action by sending a GET to
// /v1/broadcasts/{id}/actions/{action_id}/metrics/links. Set opts.Unique to
// count unique clicks.
func (c *APIClient) GetBroadcastActionMetricsLinks(ctx context.Context, broadcastID, actionID int, opts LinkMetricsOptions) ([]LinkMetrics, error) {
	if broadcastID <= 0 {
		return nil, ParamError{Param: "broadcastID"}
	}
	if actionID <= 0 {
		return nil, ParamError{Param: "actionID"}
	}

	var resp linkMetricsEnvelope
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/broadcasts/%d/actions/%d/metrics/links", broadcastID, actionID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return resp.links(), nil
}
