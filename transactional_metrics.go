package customerio

import (
	"context"
	"net/url"
)

// TransactionalMetricsOptions narrows the metrics report of a transactional
// message. It has no Type: the report covers every channel the message uses.
// The zero value asks for the API's defaults.
type TransactionalMetricsOptions struct {
	// Period is the unit of time for each step. The API defaults to days.
	Period MetricsPeriod
	// Steps is how many periods to report, at least 2. Zero leaves it to the
	// API, which reports the maximum for the period.
	Steps int
}

func (o TransactionalMetricsOptions) values() url.Values {
	return MetricsOptions{Period: o.Period, Steps: o.Steps}.values()
}

// GetTransactionalMessageMetrics reads the metrics of a transactional
// message, per period, by sending a GET to /v1/transactional/{id}/metrics.
func (c *APIClient) GetTransactionalMessageMetrics(ctx context.Context, transactionalID int, opts TransactionalMetricsOptions) (*MetricsReport, error) {
	if transactionalID <= 0 {
		return nil, ParamError{Param: "transactionalID"}
	}

	var resp metricsEnvelope
	if err := c.doTransactionalRequest(ctx, "GET", withQuery(formatPath("/v1/transactional/%d/metrics", transactionalID), opts.values()), nil, &resp); err != nil {
		return nil, err
	}
	return resp.report(), nil
}

// GetTransactionalMessageLinkMetrics reads the click metrics of each tracked
// link in a transactional message by sending a GET to
// /v1/transactional/{id}/metrics/links. Set opts.Unique to count unique
// clicks.
func (c *APIClient) GetTransactionalMessageLinkMetrics(ctx context.Context, transactionalID int, opts LinkMetricsOptions) ([]LinkMetrics, error) {
	if transactionalID <= 0 {
		return nil, ParamError{Param: "transactionalID"}
	}

	var resp linkMetricsEnvelope
	if err := c.doTransactionalRequest(ctx, "GET", withQuery(formatPath("/v1/transactional/%d/metrics/links", transactionalID), opts.values()), nil, &resp); err != nil {
		return nil, err
	}
	return resp.links(), nil
}
