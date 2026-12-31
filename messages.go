package customerio

import (
	"context"
	"net/url"
	"strconv"
)

// ListMessagesOptions filters and pages ListMessages. The zero value returns
// the newest sent messages across the workspace with the API's defaults.
type ListMessagesOptions struct {
	// Start is the Next value of the previous page.
	Start string
	// Limit is the most deliveries to return on a page. The API defaults to
	// 50 and allows at most 1000.
	Limit int
	// Type returns only deliveries on this channel, such as "email", "push"
	// or "in_app".
	Type string
	// Metric returns only deliveries that reached this metric, such as
	// "sent", "delivered", "opened", "clicked" or "bounced".
	Metric string
	// Drafts returns drafts (messages not sent yet) instead of sent
	// messages when true. It is sent only when true.
	Drafts bool
	// CampaignID, NewsletterID and ActionID return only the deliveries of
	// this campaign, newsletter or campaign action. Set at most one of them:
	// the API answers 400 for more.
	CampaignID   int
	NewsletterID int
	ActionID     int
	// StartTS and EndTS limit the deliveries to those created in this range,
	// as unix timestamps in seconds. Without them the API returns the last 6
	// months.
	StartTS int64
	EndTS   int64
	// GetTrackedResponses includes each delivery's tracked responses.
	GetTrackedResponses bool
}

func (o ListMessagesOptions) values() url.Values {
	q := url.Values{}
	setPage(q, o.Start, o.Limit)
	if o.Type != "" {
		q.Set("type", o.Type)
	}
	if o.Metric != "" {
		q.Set("metric", o.Metric)
	}
	if o.Drafts {
		q.Set("drafts", "true")
	}
	if o.CampaignID != 0 {
		q.Set("campaign_id", strconv.Itoa(o.CampaignID))
	}
	if o.NewsletterID != 0 {
		q.Set("newsletter_id", strconv.Itoa(o.NewsletterID))
	}
	if o.ActionID != 0 {
		q.Set("action_id", strconv.Itoa(o.ActionID))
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

// GetMessageOptions sets what GetMessage returns. The zero value returns the
// delivery without its tracked responses.
type GetMessageOptions struct {
	// GetTrackedResponses includes the delivery's tracked responses.
	GetTrackedResponses bool
}

func (o GetMessageOptions) values() url.Values {
	q := url.Values{}
	if o.GetTrackedResponses {
		q.Set("get_tracked_responses", "true")
	}
	return q
}

// ArchivedMessage is the archived copy of a delivery: what was sent.
type ArchivedMessage struct {
	// ID identifies the delivery.
	ID string `json:"id"`
	// Body is the body of the message.
	Body string `json:"body"`
	// From is the address the message was sent from, for an email.
	From string `json:"from"`
	// ReplyTo is the address that receives replies, if any.
	ReplyTo string `json:"reply_to"`
	// Recipient is the address the message went to.
	Recipient string `json:"recipient"`
	// Subject is the subject line, for an email.
	Subject string `json:"subject"`
	// CC and BCC hold the carbon-copy and blind-copy addresses, if any.
	CC  string `json:"cc"`
	BCC string `json:"bcc"`
	// URL is the URL of a webhook.
	URL string `json:"url"`
	// RequestMethod is the HTTP method of a webhook, such as "POST".
	RequestMethod string `json:"request_method"`
	// Forgotten is true when the message's content is no longer kept.
	Forgotten bool `json:"forgotten"`
	// Headers holds the email or webhook headers the message was sent with.
	// The API returns them as a list of name and value pairs; Headers is nil
	// when the API returns null or leaves them out. It is a pointer so that
	// ArchivedMessage stays comparable with ==.
	Headers *[]ArchivedMessageHeader `json:"headers,omitempty"`
}

// ArchivedMessageHeader is one header in an ArchivedMessage.
type ArchivedMessageHeader struct {
	// Name is the header name.
	Name string `json:"name"`
	// Value is the header value.
	Value string `json:"value"`
}

// ListMessages lists the deliveries across the workspace, with each one's
// metrics, newest first, one page at a time, by sending a GET to
// /v1/messages. Pass the returned Next as opts.Start to read the next page.
func (c *APIClient) ListMessages(ctx context.Context, opts ListMessagesOptions) (*DeliveryPage, error) {
	var resp DeliveryPage
	if err := c.doBroadcastRequest(ctx, withQuery("/v1/messages", opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetMessage returns one delivery and its metrics by sending a GET to
// /v1/messages/{id}. messageID is the delivery's ID, like the ID of a
// Delivery from ListMessages.
func (c *APIClient) GetMessage(ctx context.Context, messageID string, opts GetMessageOptions) (*Delivery, error) {
	if messageID == "" {
		return nil, ParamError{Param: "messageID"}
	}

	var resp struct {
		Message Delivery `json:"message"`
	}
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/messages/%s", messageID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp.Message, nil
}

// GetArchivedMessage returns the archived copy of a delivery, such as its
// recipient, subject and body, by sending a GET to
// /v1/messages/{id}/archived_message. The API limits this call to 100
// requests a day.
func (c *APIClient) GetArchivedMessage(ctx context.Context, messageID string) (*ArchivedMessage, error) {
	if messageID == "" {
		return nil, ParamError{Param: "messageID"}
	}

	var resp struct {
		ArchivedMessage ArchivedMessage `json:"archived_message"`
	}
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/messages/%s/archived_message", messageID), &resp); err != nil {
		return nil, err
	}
	return &resp.ArchivedMessage, nil
}
