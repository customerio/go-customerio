package customerio

import "context"

// CreateNewsletterRequest describes a one-time send to create with
// CreateNewsletter. Name is required, and so is an audience: set either
// Recipients or RecipientFileURL, not both. Set the content the channel in
// Type requires, or the API answers 422: an email needs Subject and Body; an
// SMS, a web push or a webhook Body; a push Subject or Body; an in-app or
// inbox message BodyJSON; a webhook also RequestMethod and URL. Fields left at
// their zero value are not sent. The name and the audience can't be changed
// once the one-time send is created.
type CreateNewsletterRequest struct {
	// Name is the required name of the one-time send.
	Name string `json:"name"`
	// Type is the channel: "email", "twilio" (SMS), "push", "web_push",
	// "in_app", "webhook" or "inbox". It defaults to "email" when empty.
	Type string `json:"type,omitempty"`

	// Recipients is the audience, a filter over segment and attribute
	// conditions. The outermost object must be a single "and" array, and a
	// segment condition must be wrapped in an "or" array even when it is the
	// only one, like
	// {"and": [{"or": [{"segment": {"id": 7}}]}]}.
	Recipients map[string]any `json:"recipients,omitempty"`
	// RecipientFileURL is a URL to a CSV of recipients, used instead of
	// Recipients. The file is read in the background, so SendNow and
	// ScheduledAt can't be set with it: wait until GetNewsletter reports a
	// RecipientFileStatus of "done", then call SendNewsletter or
	// ScheduleNewsletter.
	RecipientFileURL string `json:"recipient_file_url,omitempty"`

	// TriggerMode is "none" (the default, used when empty) for a one-time
	// send, or "api" to create a repeatable send that you trigger through the
	// API. The API does not activate a repeatable send when it is created:
	// call ActivateNewsletter, then TriggerNewsletter. SendNewsletter and
	// ScheduleNewsletter answer 400 for a repeatable send. The API refuses any
	// other value with a 400. Empty is not sent.
	TriggerMode string `json:"trigger_mode,omitempty"`

	// SendNow sends the one-time send to its audience right after it is
	// created. It can't be set with ScheduledAt. With neither, the one-time
	// send is created as a draft.
	SendNow bool `json:"send_now,omitempty"`
	// ScheduledAt is when to send the one-time send to its audience, as a
	// unix timestamp in seconds in the future. It can't be set with SendNow.
	ScheduledAt int64 `json:"scheduled_at,omitempty"`
	// ExpiresAfter is a send window in seconds, up to 2592000 (30 days), or 0
	// for no expiry: delivery stops when the window closes. Set it here only
	// with SendNow or ScheduledAt; for a draft, set it on SendNewsletter or
	// ScheduleNewsletter. Nil is not sent.
	ExpiresAfter *int `json:"expires_after,omitempty"`
	// SubscriptionTopicID is the subscription topic of the audience. It is
	// required when the workspace has a subscription center enabled.
	SubscriptionTopicID int `json:"subscription_topic_id,omitempty"`
	// TagIDs are the IDs of existing tags to apply to the one-time send.
	TagIDs []int `json:"tag_ids,omitempty"`
	// Deduped sends one message per email address or phone number even when
	// several people share it, for "email", "twilio" and "sms" one-time sends.
	// Nil is not sent and keeps the workspace's default.
	Deduped *bool `json:"deduped,omitempty"`

	// RateLimitEmailRate is the most messages to send per
	// RateLimitTimePeriod, on any channel. Set both or neither.
	RateLimitEmailRate int `json:"rate_limit_email_rate,omitempty"`
	// RateLimitTimePeriod is the rate limit period in seconds: 60, 3600 or
	// 86400.
	RateLimitTimePeriod int `json:"rate_limit_time_period,omitempty"`
	// RateLimitSpread spreads messages evenly across each period instead of
	// sending as fast as the limit allows. Nil is not sent.
	RateLimitSpread *bool `json:"rate_limit_spread,omitempty"`

	// Subject is the subject line of an email, or the title of a push or a
	// web push.
	Subject string `json:"subject,omitempty"`
	// PreheaderText is the preview text shown next to an email's subject line.
	PreheaderText string `json:"preheader_text,omitempty"`
	// Body is the HTML body of an email, the text of an SMS, a push or a web
	// push, or the payload of a webhook.
	Body string `json:"body,omitempty"`
	// BodyPlain is the plain-text version of an email body. Set, it replaces
	// the generated one.
	BodyPlain string `json:"body_plain,omitempty"`
	// LayoutID is the layout of an email. Zero uses the workspace's default
	// layout.
	LayoutID int `json:"layout_id,omitempty"`
	// From is the sender of an email, like "Name <email@example.com>". Set
	// From or FromID, not both; with neither, the oldest verified sender is
	// used.
	From string `json:"from,omitempty"`
	// FromID identifies the sender of an email.
	FromID int `json:"from_id,omitempty"`

	// BodyJSON is the content of an in-app or inbox message, as a JSON string.
	BodyJSON string `json:"body_json,omitempty"`

	// RequestMethod is the HTTP method of a webhook: "DELETE", "GET", "POST",
	// "PUT" or "PATCH".
	RequestMethod string `json:"request_method,omitempty"`
	// URL is where a webhook sends its request.
	URL string `json:"url,omitempty"`

	// WebOrigin is the website whose subscribed browsers get a web push, like
	// "https://shop.example.com", without a path. Empty sends to browsers on
	// all of the workspace's websites.
	WebOrigin string `json:"web_origin,omitempty"`
}

// SendNewsletterRequest holds the optional settings for SendNewsletter.
// Fields left at their zero value are not sent.
type SendNewsletterRequest struct {
	// ExpiresAfter is a send window in seconds from when the send starts, up
	// to 2592000 (30 days), or 0 for no expiry: delivery stops when the window
	// closes. Nil is not sent.
	ExpiresAfter *int `json:"expires_after,omitempty"`

	// RateLimitEmailRate is the most messages to send per
	// RateLimitTimePeriod, on any channel. Set both or neither.
	RateLimitEmailRate int `json:"rate_limit_email_rate,omitempty"`
	// RateLimitTimePeriod is the rate limit period in seconds: 60, 3600 or
	// 86400.
	RateLimitTimePeriod int `json:"rate_limit_time_period,omitempty"`
	// RateLimitSpread spreads messages evenly across each period instead of
	// sending as fast as the limit allows. Nil is not sent.
	RateLimitSpread *bool `json:"rate_limit_spread,omitempty"`
}

// ScheduleNewsletterRequest holds the schedule for ScheduleNewsletter.
// ScheduledAt is always sent, zero included, because 0 deschedules; the
// other fields are not sent when left at their zero value.
type ScheduleNewsletterRequest struct {
	// ScheduledAt is when to send, as a unix timestamp in seconds in the
	// future. 0 (the zero value) deschedules a scheduled one-time send.
	ScheduledAt int64 `json:"scheduled_at"`
	// Timezone is the IANA time zone of the schedule, such as
	// "America/New_York". It is required when ScheduledAt is greater than 0,
	// and not needed to deschedule.
	Timezone string `json:"timezone,omitempty"`
	// TZMatchEnabled sends at the same local time in each person's time zone.
	// With it, RateLimitTimePeriod can't be greater than 3600.
	TZMatchEnabled bool `json:"tz_match_enabled,omitempty"`
	// ExpiresAfter is a send window in seconds from the scheduled time, up to
	// 2592000 (30 days), or 0 for no expiry: delivery stops when the window
	// closes. It can't be combined with TZMatchEnabled or with descheduling.
	// Nil is not sent.
	ExpiresAfter *int `json:"expires_after,omitempty"`

	// RateLimitEmailRate is the most messages to send per
	// RateLimitTimePeriod, on any channel. Set both or neither.
	RateLimitEmailRate int `json:"rate_limit_email_rate,omitempty"`
	// RateLimitTimePeriod is the rate limit period in seconds: 60, 3600 or
	// 86400.
	RateLimitTimePeriod int `json:"rate_limit_time_period,omitempty"`
	// RateLimitSpread spreads messages evenly across each period instead of
	// sending as fast as the limit allows. Nil is not sent.
	RateLimitSpread *bool `json:"rate_limit_spread,omitempty"`
}

// CreateNewsletter creates a one-time send by sending a POST to
// /v1/newsletters, and returns it with its new ID. Without SendNow or
// ScheduledAt it is created as a draft; with either, it goes to its whole
// audience, real people included. See CreateNewsletterRequest for what to
// set.
func (c *APIClient) CreateNewsletter(ctx context.Context, req *CreateNewsletterRequest) (*Newsletter, error) {
	if req == nil {
		return nil, ParamError{Param: "req"}
	}
	if req.Name == "" {
		return nil, ParamError{Param: "Name"}
	}

	var resp newsletterEnvelope
	if err := c.sendBroadcastRequest(ctx, "POST", "/v1/newsletters", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Newsletter, nil
}

// DeleteNewsletter deletes a one-time send, with its content, settings and
// metrics, by sending a DELETE to /v1/newsletters/{id}. Deleting an in-app
// one-time send also cancels its undelivered messages. The API answers with
// no body.
func (c *APIClient) DeleteNewsletter(ctx context.Context, newsletterID int) error {
	if newsletterID <= 0 {
		return ParamError{Param: "newsletterID"}
	}

	return c.sendBroadcastRequest(ctx, "DELETE", formatPath("/v1/newsletters/%d", newsletterID), nil, nil)
}

// SendNewsletter sends a draft one-time send right away, to the audience set
// when it was created, real people included, by sending a POST to
// /v1/newsletters/{id}/send. It returns the one-time send. req holds optional
// settings; a nil req sends an empty JSON object. The API answers 400 when
// the one-time send was already sent.
func (c *APIClient) SendNewsletter(ctx context.Context, newsletterID int, req *SendNewsletterRequest) (*Newsletter, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}
	if req == nil {
		req = &SendNewsletterRequest{}
	}

	var resp newsletterEnvelope
	if err := c.sendBroadcastRequest(ctx, "POST", formatPath("/v1/newsletters/%d/send", newsletterID), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Newsletter, nil
}

// ScheduleNewsletter schedules a draft one-time send to go to its audience,
// real people included, at req.ScheduledAt, or moves the time of a scheduled
// one, by sending a POST to /v1/newsletters/{id}/schedule. It returns the
// one-time send, with SendState and ScheduledAt showing the schedule.
//
// To deschedule, send a ScheduledAt of 0, the zero value: unlike the other
// fields it is always sent, so &ScheduleNewsletterRequest{} deschedules. The
// API answers 400 when the one-time send isn't scheduled. A ScheduledAt
// greater than 0 needs a Timezone; an empty one, or a negative ScheduledAt,
// returns a ParamError without calling the API.
func (c *APIClient) ScheduleNewsletter(ctx context.Context, newsletterID int, req *ScheduleNewsletterRequest) (*Newsletter, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}
	if req == nil {
		return nil, ParamError{Param: "req"}
	}
	if req.ScheduledAt < 0 {
		return nil, ParamError{Param: "ScheduledAt"}
	}
	if req.ScheduledAt > 0 && req.Timezone == "" {
		return nil, ParamError{Param: "Timezone"}
	}

	var resp newsletterEnvelope
	if err := c.sendBroadcastRequest(ctx, "POST", formatPath("/v1/newsletters/%d/schedule", newsletterID), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Newsletter, nil
}
