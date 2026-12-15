package customerio

import (
	"context"
	"net/url"
	"strconv"
)

// Newsletter describes a one-time send, called a newsletter in the API. It is
// returned by ListNewsletters and GetNewsletter. Fields that don't apply,
// such as the schedule of a send that isn't scheduled, are left empty.
type Newsletter struct {
	// ID identifies the one-time send.
	ID int `json:"id"`
	// DeduplicateID identifies this version of the one-time send.
	DeduplicateID string `json:"deduplicate_id"`
	// Name is the name of the one-time send.
	Name string `json:"name"`
	// Type is the channel, such as "email", "push", "twilio" (SMS),
	// "in_app" or "webhook".
	Type string `json:"type"`
	// ContentIDs lists the one-time send's content variants: one per
	// language in a multi-language message, or per message in an A/B test.
	// Pass one to GetNewsletterContent.
	ContentIDs []int `json:"content_ids"`
	// Created and Updated are unix timestamps in seconds.
	Created int64 `json:"created"`
	Updated int64 `json:"updated"`
	// SentAt is the last time the one-time send was sent, as a unix timestamp
	// in seconds. It is nil when it hasn't been sent.
	SentAt *int64 `json:"sent_at"`
	// SendState is where the one-time send is in its lifecycle: "drafted",
	// "scheduled", "sending", "sent", "paused", "stopped", "failed" or
	// "awaiting_winner".
	SendState string `json:"send_state"`
	// ScheduledAt is when the one-time send is scheduled to go out, as a unix
	// timestamp in seconds. It is nil when it has no active schedule.
	ScheduledAt *int64 `json:"scheduled_at"`
	// Timezone is the time zone of the active schedule, such as
	// "America/New_York". It is empty when the schedule has none.
	Timezone string `json:"timezone,omitempty"`
	// TZMatchEnabled is true while a schedule that sends at the same local
	// time in each person's time zone is pending.
	TZMatchEnabled bool `json:"tz_match_enabled,omitempty"`
	// Tags are the one-time send's tags.
	Tags []string `json:"tags"`
	// RecipientSegmentIDs lists the segments in the recipient conditions, if
	// any.
	RecipientSegmentIDs []int `json:"recipient_segment_ids,omitempty"`
	// SubscriptionTopicID is the subscription preference set on the one-time
	// send, if any.
	SubscriptionTopicID int `json:"subscription_topic_id,omitempty"`
	// ExpiresAfter is the send window in seconds, if one is set: delivery
	// stops this long after sending starts.
	ExpiresAfter int `json:"expires_after,omitempty"`
	// RecipientFileStatus is how far a recipient file has got: "pending",
	// "processing", "done" or "error". It is empty when the audience didn't
	// come from a file.
	RecipientFileStatus string `json:"recipient_file_status,omitempty"`
	// RecipientFileError explains why the recipient file failed, when
	// RecipientFileStatus is "error".
	RecipientFileError string `json:"recipient_file_error,omitempty"`
	// TriggerMode is "api" for a repeatable send that you trigger through the
	// API, and "none" for a one-time send.
	TriggerMode string `json:"trigger_mode"`
	// TriggerActivatedAt is when the repeatable send was activated with
	// ActivateNewsletter, as a unix timestamp in seconds. It is nil for a
	// one-time send and until a repeatable send is activated.
	TriggerActivatedAt *int64 `json:"trigger_activated_at"`
}

// NewsletterPage is one page of one-time sends.
type NewsletterPage struct {
	// Newsletters holds the one-time sends on this page.
	Newsletters []Newsletter `json:"newsletters"`
	// Next is the Start value for the next page.
	Next string `json:"next"`
}

// NewsletterContent is one content variant of a one-time send: a language in
// a multi-language message, or a message in an A/B test. It holds the fields
// of every channel; those that don't apply to the variant's Type are left
// empty.
type NewsletterContent struct {
	// ID identifies the variant (its content ID).
	ID int `json:"id"`
	// NewsletterID identifies the one-time send the variant belongs to.
	NewsletterID int `json:"newsletter_id"`
	// DeduplicateID identifies this version of the variant.
	DeduplicateID string `json:"deduplicate_id"`
	// Name is the name of the variant, if it has one.
	Name string `json:"name"`
	// Layout is the layout the variant uses, if any.
	Layout string `json:"layout"`
	// Body is the body of the variant.
	Body string `json:"body"`
	// Type is the channel, such as "email", "push", "twilio" (SMS),
	// "in_app" or "webhook".
	Type string `json:"type"`
	// Language is the language of this variant; empty for the default variant.
	Language string `json:"language"`
	// Recipient is the recipient, often Liquid such as {{customer.email}}.
	Recipient string `json:"recipient"`

	// From is the sender, for an email or an SMS.
	From string `json:"from"`
	// FromID identifies the sender, for an email or an SMS.
	FromID *int `json:"from_id"`
	// ReplyTo is the reply-to address, for an email.
	ReplyTo string `json:"reply_to"`
	// ReplyToID identifies the reply-to address, for an email.
	ReplyToID *int `json:"reply_to_id"`
	// Preprocessor is the CSS preprocessor, for an email.
	Preprocessor string `json:"preprocessor"`
	// Subject is the subject line, for an email.
	Subject string `json:"subject"`
	// CC and BCC are the carbon-copy and blind-copy addresses, for an email.
	CC  string `json:"cc"`
	BCC string `json:"bcc"`
	// FakeBCC is true when BCC addresses get a copy with the recipient in the
	// subject line instead of a true copy.
	FakeBCC bool `json:"fake_bcc"`
	// PreheaderText is the preview text shown next to the subject line.
	PreheaderText string `json:"preheader_text"`
	// BodyAMP is the AMP version of an email body.
	BodyAMP string `json:"body_amp"`
	// Headers holds the headers as a JSON-encoded string, for an email.
	Headers string `json:"headers"`

	// ImageURL is the image that makes an SMS an MMS.
	ImageURL string `json:"image_url"`
}

// ListNewslettersOptions pages ListNewsletters. The zero value asks for the
// API's defaults.
type ListNewslettersOptions struct {
	// Start is the Next value of the previous page.
	Start string
	// Limit is the most one-time sends to return on a page, at most 100.
	Limit int
	// Sort is "asc" (oldest first) or "desc" (newest first).
	Sort string
}

func (o ListNewslettersOptions) values() url.Values {
	q := url.Values{}
	setPage(q, o.Start, o.Limit)
	if o.Sort != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// NewsletterMessagesOptions filters and pages GetNewsletterMessages. The zero
// value returns the first page with the API's defaults.
type NewsletterMessagesOptions struct {
	// Start is the Next value of the previous page.
	Start string
	// Limit is the most deliveries to return on a page.
	Limit int
	// Metric returns only deliveries that reached this metric, such as
	// "sent", "delivered", "opened", "clicked" or "bounced".
	Metric string
	// StartTS and EndTS limit the deliveries to those created in this range,
	// as unix timestamps in seconds. Without either, the API returns every
	// delivery of the one-time send.
	StartTS int64
	EndTS   int64
	// GetTrackedResponses includes each delivery's tracked responses. It is
	// sent only when true.
	GetTrackedResponses bool
}

func (o NewsletterMessagesOptions) values() url.Values {
	q := url.Values{}
	setPage(q, o.Start, o.Limit)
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

// ListNewsletters lists the one-time sends (newsletters) in the workspace, one
// page at a time, by sending a GET to /v1/newsletters. Pass the returned Next
// as opts.Start to read the next page; a page with no one-time sends is the
// end.
func (c *APIClient) ListNewsletters(ctx context.Context, opts ListNewslettersOptions) (*NewsletterPage, error) {
	var resp NewsletterPage
	if err := c.doBroadcastRequest(ctx, withQuery("/v1/newsletters", opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetNewsletter reads one one-time send by sending a GET to
// /v1/newsletters/{id}.
func (c *APIClient) GetNewsletter(ctx context.Context, newsletterID int) (*Newsletter, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}

	var resp struct {
		Newsletter Newsletter `json:"newsletter"`
	}
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/newsletters/%d", newsletterID), &resp); err != nil {
		return nil, err
	}
	return &resp.Newsletter, nil
}

// GetNewsletterContents lists the content variants of a one-time send by
// sending a GET to /v1/newsletters/{id}/contents.
func (c *APIClient) GetNewsletterContents(ctx context.Context, newsletterID int) ([]NewsletterContent, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}

	var resp struct {
		Contents []NewsletterContent `json:"contents"`
	}
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/newsletters/%d/contents", newsletterID), &resp); err != nil {
		return nil, err
	}
	return resp.Contents, nil
}

// GetNewsletterContent reads one content variant of a one-time send by
// sending a GET to /v1/newsletters/{id}/contents/{content_id}.
func (c *APIClient) GetNewsletterContent(ctx context.Context, newsletterID, contentID int) (*NewsletterContent, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}
	if contentID <= 0 {
		return nil, ParamError{Param: "contentID"}
	}

	var resp newsletterContentEnvelope
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/newsletters/%d/contents/%d", newsletterID, contentID), &resp); err != nil {
		return nil, err
	}
	return &resp.Content, nil
}

// GetNewsletterLanguage reads the content variant of a one-time send in one
// language by sending a GET to /v1/newsletters/{id}/language/{language}. The
// language, such as "fr", is escaped as one path segment. An empty language
// reads the variant in the default language. The API answers 400 when the
// one-time send has no variant in that language. A one-time send with A/B
// tests has variants per test group: GetNewsletterContents lists them all.
func (c *APIClient) GetNewsletterLanguage(ctx context.Context, newsletterID int, language string) (*NewsletterContent, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}

	var resp newsletterContentEnvelope
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/newsletters/%d/language/%s", newsletterID, language), &resp); err != nil {
		return nil, err
	}
	return &resp.Content, nil
}

// GetNewsletterMessages lists the deliveries of a one-time send, one page at
// a time, by sending a GET to /v1/newsletters/{id}/messages. Pass the
// returned Next as opts.Start to read the next page.
func (c *APIClient) GetNewsletterMessages(ctx context.Context, newsletterID int, opts NewsletterMessagesOptions) (*DeliveryPage, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}

	var resp DeliveryPage
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/newsletters/%d/messages", newsletterID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// newsletterContentEnvelope is the wire shape of the single-variant calls.
type newsletterContentEnvelope struct {
	Content NewsletterContent `json:"content"`
}
