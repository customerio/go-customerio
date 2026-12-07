package customerio

import (
	"context"
	"net/url"
)

// NewsletterMetricsOptions narrows the metrics of a one-time send or of one of
// its content variants, as read by GetNewsletterMetrics and
// GetNewsletterContentMetrics. It has no Type: the report covers every
// channel. The zero value asks for the API's defaults.
type NewsletterMetricsOptions struct {
	// Period is the unit of time for each step. The API defaults to days.
	Period MetricsPeriod
	// Steps is how many periods to report, at least 2. Zero leaves it to the
	// API, which reports the maximum for the period.
	Steps int
}

func (o NewsletterMetricsOptions) values() url.Values {
	return MetricsOptions{Period: o.Period, Steps: o.Steps}.values()
}

// GetNewsletterMetrics reads the metrics of a one-time send, per period, by
// sending a GET to /v1/newsletters/{id}/metrics.
func (c *APIClient) GetNewsletterMetrics(ctx context.Context, newsletterID int, opts NewsletterMetricsOptions) (*MetricsReport, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}

	var resp metricsEnvelope
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/newsletters/%d/metrics", newsletterID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return resp.report(), nil
}

// GetNewsletterMetricsLinks reads the click metrics of each tracked link in a
// one-time send by sending a GET to /v1/newsletters/{id}/metrics/links. Set
// opts.Unique to count unique clicks.
func (c *APIClient) GetNewsletterMetricsLinks(ctx context.Context, newsletterID int, opts LinkMetricsOptions) ([]LinkMetrics, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}

	var resp linkMetricsEnvelope
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/newsletters/%d/metrics/links", newsletterID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return resp.links(), nil
}

// GetNewsletterContentMetrics reads the metrics of one content variant of a
// one-time send, per period, by sending a GET to
// /v1/newsletters/{id}/contents/{content_id}/metrics.
func (c *APIClient) GetNewsletterContentMetrics(ctx context.Context, newsletterID, contentID int, opts NewsletterMetricsOptions) (*MetricsReport, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}
	if contentID <= 0 {
		return nil, ParamError{Param: "contentID"}
	}

	var resp metricsEnvelope
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/newsletters/%d/contents/%d/metrics", newsletterID, contentID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return resp.report(), nil
}

// GetNewsletterContentMetricsLinks reads the click metrics of each tracked
// link in one content variant of a one-time send by sending a GET to
// /v1/newsletters/{id}/contents/{content_id}/metrics/links. Set opts.Unique
// to count unique clicks.
func (c *APIClient) GetNewsletterContentMetricsLinks(ctx context.Context, newsletterID, contentID int, opts LinkMetricsOptions) ([]LinkMetrics, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}
	if contentID <= 0 {
		return nil, ParamError{Param: "contentID"}
	}

	var resp linkMetricsEnvelope
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/newsletters/%d/contents/%d/metrics/links", newsletterID, contentID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return resp.links(), nil
}
