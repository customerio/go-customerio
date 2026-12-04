package customerio

import (
	"context"
	"net/url"
	"strconv"
)

// Delivery is one message sent, or drafted, for one person.
type Delivery struct {
	// ID identifies the delivery.
	ID string `json:"id"`
	// DeduplicateID identifies this version of the delivery.
	DeduplicateID string `json:"deduplicate_id"`
	// CustomerID is the person's ID. It is nil when the person has no ID.
	CustomerID *string `json:"customer_id"`
	// CustomerIdentifiers holds the person's id, email and cio_id.
	CustomerIdentifiers *DeliveryIdentifiers `json:"customer_identifiers,omitempty"`
	// Recipient is the address the message went to.
	Recipient string `json:"recipient"`
	// Subject is the subject line, for an email.
	Subject string `json:"subject"`
	// Metrics maps each metric the delivery reached (such as "sent" or
	// "opened") to when it did, as a unix timestamp in seconds.
	Metrics map[string]int64 `json:"metrics"`
	// Created is when the delivery was created, as a unix timestamp in seconds.
	Created int64 `json:"created"`
	// FailureMessage explains why the delivery failed, if it did.
	FailureMessage *string `json:"failure_message"`
	// CampaignID, ActionID, ParentActionID, NewsletterID, ContentID and
	// BroadcastID identify where the delivery came from. Those that don't
	// apply are nil.
	CampaignID     *int `json:"campaign_id"`
	ActionID       *int `json:"action_id"`
	ParentActionID *int `json:"parent_action_id"`
	NewsletterID   *int `json:"newsletter_id"`
	ContentID      *int `json:"content_id"`
	BroadcastID    *int `json:"broadcast_id"`
	// TriggerID identifies the broadcast trigger that sent the delivery. It is
	// nil when the delivery didn't come from a broadcast trigger.
	TriggerID *int `json:"trigger_id,omitempty"`
	// TriggerEventID is the event that triggered the delivery, if any.
	TriggerEventID *string `json:"trigger_event_id"`
	// Forgotten is true when the delivery's content is no longer kept.
	Forgotten bool `json:"forgotten"`
	// Type is the channel, such as "email", "push" or "in_app".
	Type string `json:"type"`
	// TrackedResponses holds the tracked responses (such as in-app button
	// taps), keyed by name. The API only returns them when asked.
	TrackedResponses map[string]TrackedResponse `json:"tracked_responses,omitempty"`
}

// DeliveryIdentifiers holds the identifiers of the person a delivery is for.
// Unset values are nil.
type DeliveryIdentifiers struct {
	ID    *string `json:"id"`
	Email *string `json:"email"`
	CioID string  `json:"cio_id"`
}

// TrackedResponse is one tracked response on a delivery.
type TrackedResponse struct {
	// ID identifies the tracked response.
	ID int `json:"id"`
	// TS is when the response happened, as a unix timestamp in seconds.
	TS int64 `json:"ts"`
}

// DeliveryPage is one page of deliveries.
type DeliveryPage struct {
	// Messages holds the deliveries on this page.
	Messages []Delivery `json:"messages"`
	// Next is the Start value for the next page; empty on the last page.
	Next string `json:"next"`
}

// BroadcastMessagesOptions filters and pages GetBroadcastMessages. The zero
// value returns the first page with the API's defaults.
type BroadcastMessagesOptions struct {
	// Start is the Next value of the previous page.
	Start string
	// Limit is the most deliveries to return on a page.
	Limit int
	// Metric returns only deliveries that reached this metric, such as
	// "sent", "delivered", "opened", "clicked" or "bounced".
	Metric string
	// Type returns only deliveries on this channel, such as "email", "push"
	// or "in_app".
	Type string
	// StartTS and EndTS limit the deliveries to those created in this range,
	// as unix timestamps in seconds. Without them the API returns the last 6
	// months.
	StartTS int64
	EndTS   int64
	// GetTrackedResponses includes each delivery's tracked responses.
	GetTrackedResponses bool
}

func (o BroadcastMessagesOptions) values() url.Values {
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
	if o.Type != "" {
		q.Set("type", o.Type)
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

// GetBroadcastMessages lists the deliveries of a broadcast, one page at a
// time, by sending a GET to /v1/broadcasts/{id}/messages. Pass the returned
// Next as opts.Start to read the next page.
func (c *APIClient) GetBroadcastMessages(ctx context.Context, broadcastID int, opts BroadcastMessagesOptions) (*DeliveryPage, error) {
	if broadcastID <= 0 {
		return nil, ParamError{Param: "broadcastID"}
	}

	var resp DeliveryPage
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/broadcasts/%d/messages", broadcastID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
