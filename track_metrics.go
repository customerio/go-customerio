package customerio

import "context"

// ReportMetricRequest is a delivery metric for CustomerIO.ReportMetric.
type ReportMetricRequest struct {
	// DeliveryID is the ID of the delivery the metric is for: the
	// CIO-Delivery-ID Customer.io includes with each message it sends, or the
	// delivery_id a transactional send returns. Required.
	DeliveryID string `json:"delivery_id"`
	// Metric is the metric to report. The values a delivery takes depend on
	// its channel: email and webhook deliveries take bounced, clicked,
	// converted, deferred, delivered, dropped, opened and spammed; SMS takes
	// bounced, clicked, delivered and opened; push takes converted,
	// delivered and opened; Slack takes clicked, converted, delivered and
	// opened; in-app takes clicked and opened. Required: an empty Metric
	// returns a ParamError without sending anything, and the API refuses a
	// metric the channel doesn't take with a 400.
	Metric string `json:"metric,omitempty"`
	// Timestamp is when the metric happened, as a unix timestamp in seconds.
	// Zero leaves it out, and Customer.io uses the time it gets the request.
	Timestamp int64 `json:"timestamp,omitempty"`
	// Recipient is who received the message: the email address for email,
	// the phone number for SMS, the device ID for push, or the email address
	// or ID the in-app message targeted.
	Recipient string `json:"recipient,omitempty"`
	// Reason is why the message failed, for metrics like bounced.
	Reason string `json:"reason,omitempty"`
	// Href is the link the person clicked, for clicked metrics.
	Href string `json:"href,omitempty"`
}

// ReportMetric reports a metric for a delivery, such as an open, a click or
// a bounce, by sending a POST to /api/v1/metrics. Use it for messages you
// deliver through channels that aren't native to Customer.io or don't use
// the Customer.io mobile SDKs. Empty fields are left out.
//
// The endpoint doesn't need credentials; the client sends its usual
// Authorization header anyway. A refused request is a *CustomerIOError, a
// 400 for a malformed delivery ID, a missing metric or a metric the
// delivery's channel doesn't take. It returns a ParamError, without sending
// anything, when req is nil, DeliveryID is empty or Metric is empty (the API
// refuses that with "metric is required.").
func (c *CustomerIO) ReportMetric(ctx context.Context, req *ReportMetricRequest) error {
	if req == nil {
		return ParamError{Param: "req"}
	}
	if req.DeliveryID == "" {
		return ParamError{Param: "DeliveryID"}
	}
	if req.Metric == "" {
		return ParamError{Param: "metric"}
	}
	_, _, err := c.send(ctx, "POST", c.URL+"/api/v1/metrics", req)
	return err
}
