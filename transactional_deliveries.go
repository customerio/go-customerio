package customerio

import (
	"context"
	"net/url"
	"strconv"
)

// TransactionalDeliveriesOptions filters and pages
// GetTransactionalMessageDeliveries. The zero value returns the first page
// with the API's defaults.
type TransactionalDeliveriesOptions struct {
	// Start is the Next value of the previous page.
	Start string
	// Limit is the most deliveries to return on a page.
	Limit int
	// Metric returns only deliveries that reached this metric, such as
	// "sent", "delivered", "opened", "clicked" or "bounced".
	Metric string
	// StartTS and EndTS limit the deliveries to those created in this range,
	// as unix timestamps in seconds. Without them the API returns the last 6
	// months.
	StartTS int64
	EndTS   int64
	// GetTrackedResponses includes each delivery's tracked responses.
	GetTrackedResponses bool
}

func (o TransactionalDeliveriesOptions) values() url.Values {
	q := url.Values{}
	if o.Start != "" {
		q.Set("start", o.Start)
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Metric != "" {
		q.Set("metric", o.Metric)
	}
	if o.StartTS != 0 {
		q.Set("start_ts", strconv.FormatInt(o.StartTS, 10))
	}
	if o.EndTS != 0 {
		q.Set("end_ts", strconv.FormatInt(o.EndTS, 10))
	}
	if o.GetTrackedResponses {
		q.Set("get_tracked_responses", "true")
	}
	return q
}

// GetTransactionalMessageDeliveries lists the deliveries of a transactional
// message, one page at a time, by sending a GET to
// /v1/transactional/{id}/messages. Pass the returned Next as opts.Start to
// read the next page.
func (c *APIClient) GetTransactionalMessageDeliveries(ctx context.Context, transactionalID int, opts TransactionalDeliveriesOptions) (*DeliveryPage, error) {
	if transactionalID <= 0 {
		return nil, ParamError{Param: "transactionalID"}
	}

	var resp DeliveryPage
	if err := c.doTransactionalRequest(ctx, "GET", withQuery(formatPath("/v1/transactional/%d/messages", transactionalID), opts.values()), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
