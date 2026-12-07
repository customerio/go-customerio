package customerio

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// Broadcast describes an API-triggered broadcast. It is returned by
// ListBroadcasts and GetBroadcast.
type Broadcast struct {
	// ID identifies the broadcast. Pass it to TriggerBroadcast.
	ID int `json:"id"`
	// DeduplicateID identifies this version of the broadcast.
	DeduplicateID string `json:"deduplicate_id"`
	// Name is the name of the broadcast.
	Name string `json:"name"`
	// Type is the kind of broadcast, "triggered_broadcast".
	Type string `json:"type"`
	// Created and Updated are unix timestamps in seconds.
	Created int64 `json:"created"`
	Updated int64 `json:"updated"`
	// Active is true when the broadcast is active.
	Active bool `json:"active"`
	// State is the state of the broadcast, such as "running" or "draft".
	State string `json:"state"`
	// Actions lists the broadcast's actions by ID and type.
	Actions []BroadcastActionSummary `json:"actions"`
	// FirstStarted is when the broadcast first started, as a unix timestamp in
	// seconds.
	FirstStarted int64 `json:"first_started"`
	// Tags are the broadcast's tags.
	Tags []string `json:"tags"`
}

// BroadcastActionSummary is the ID and type of one action in a Broadcast.
type BroadcastActionSummary struct {
	// ID identifies the action.
	ID int `json:"id"`
	// Type is the kind of action, such as "email", "webhook", "push" or "sms".
	Type string `json:"type"`
}

// BroadcastAction is one action (message or webhook) of a broadcast. It holds
// the fields of every action type; those that don't apply to the action's
// Type are left empty. The API sends the action ID as a string; ID holds it
// as a number, like the actionID parameters.
type BroadcastAction struct {
	// ID identifies the action.
	ID int `json:"id,string"`
	// BroadcastID identifies the broadcast the action belongs to.
	BroadcastID int `json:"broadcast_id"`
	// MultiLanguageBranchActionID is set when the action is a language variant
	// of a multi-language message. It is the same for every variant.
	MultiLanguageBranchActionID *int `json:"multi_language_branch_action_id,omitempty"`
	// DeduplicateID identifies this version of the action.
	DeduplicateID string `json:"deduplicate_id"`
	// Name is the name of the action.
	Name string `json:"name"`
	// Layout is the layout the action uses, if any.
	Layout string `json:"layout"`
	// Created and Updated are unix timestamps in seconds.
	Created int64 `json:"created"`
	Updated int64 `json:"updated"`
	// Body is the message body, or the webhook payload.
	Body string `json:"body"`
	// Type is the kind of action, such as "email", "twilio" (SMS),
	// "whatsapp", "push" or "webhook".
	Type string `json:"type"`
	// Language is the language of this variant; empty for the default variant.
	Language string `json:"language"`
	// SendingState is "automatic", "draft" or "off".
	SendingState string `json:"sending_state"`
	// Recipient is the recipient, often Liquid such as {{customer.email}}.
	Recipient string `json:"recipient"`

	// From is the sender address, for an email.
	From string `json:"from"`
	// FromID identifies the sender, for an email.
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
	// BodyPlain is the plain-text version of an email body. It is nil when
	// the API leaves it out.
	BodyPlain *string `json:"body_plain,omitempty"`
	// BodyAMP is the AMP version of an email body.
	BodyAMP string `json:"body_amp"`
	// Headers holds the headers as a JSON-encoded string, for an email or a
	// webhook.
	Headers string `json:"headers"`

	// ImageURL is the image that makes an SMS an MMS.
	ImageURL string `json:"image_url"`

	// CustomPayload is true for a push whose body is a custom payload, held in
	// PayloadIOS and PayloadAndroid.
	CustomPayload bool `json:"custom_payload,omitempty"`
	// PayloadIOS and PayloadAndroid are a custom payload push's JSON payloads
	// for each platform, as JSON-encoded strings.
	PayloadIOS     string `json:"payload_ios,omitempty"`
	PayloadAndroid string `json:"payload_android,omitempty"`
	// PushMode is "background" for a silent push; empty otherwise.
	PushMode string `json:"push_mode,omitempty"`
	// CustomData is a silent push's key-value data.
	CustomData map[string]string `json:"custom_data,omitempty"`

	// URL is the address a webhook action calls.
	URL string `json:"url"`
	// RequestMethod is the HTTP method a webhook action uses, such as "POST".
	RequestMethod string `json:"request_method"`
}

// BroadcastActionsOptions pages GetBroadcastActions. The zero value returns
// the first page with the API's defaults.
type BroadcastActionsOptions struct {
	// Start is the Next value of the previous page.
	Start string
	// Limit is the most actions to return on a page. The API defaults to 10
	// and allows at most 100.
	Limit int
	// Sort is "asc" (the API's default, oldest action first) or "desc"
	// (newest first).
	Sort string
}

func (o BroadcastActionsOptions) values() url.Values {
	q := url.Values{}
	if o.Start != "" {
		q.Set("start", o.Start)
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Sort != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// BroadcastActionPage is one page of broadcast actions.
type BroadcastActionPage struct {
	// Actions holds the actions on this page.
	Actions []BroadcastAction `json:"actions"`
	// Next is the Start value for the next page; empty on the last page.
	Next string `json:"next"`
}

// BroadcastTrigger is one time a broadcast was triggered.
type BroadcastTrigger struct {
	// ID identifies the trigger.
	ID int `json:"id"`
	// BroadcastID identifies the broadcast.
	BroadcastID int `json:"broadcast_id"`
	// CreatedAt, ProcessedAt, ScheduledAt and CancelledAt are unix timestamps
	// in seconds; zero when they haven't happened.
	CreatedAt   int64 `json:"created_at"`
	ProcessedAt int64 `json:"processed_at"`
	ScheduledAt int64 `json:"scheduled_at"`
	CancelledAt int64 `json:"cancelled_at"`
	// ExpiresAfter is how long the trigger stays valid, in seconds.
	ExpiresAfter int `json:"expires_after"`
	// RateLimit is the send rate limit, if one is set.
	RateLimit *BroadcastRateLimit `json:"rate_limit,omitempty"`
	// AudienceCount is how many people the trigger targets.
	AudienceCount int `json:"audience_count"`
}

// BroadcastRateLimit limits how fast a broadcast trigger sends.
type BroadcastRateLimit struct {
	// Rate is how many messages go out per Period.
	Rate int `json:"rate"`
	// Period is "minute", "hour" or "day".
	Period string `json:"period"`
	// Spread is true when sends are spread evenly across each period, and
	// false when the whole rate goes out at the start of each period. The API
	// leaves it out when it is the default, true, so nil means true.
	Spread *bool `json:"spread,omitempty"`
}

// BroadcastTriggersOptions pages GetBroadcastTriggers. The zero value returns
// the newest triggers with the API's default page size.
type BroadcastTriggersOptions struct {
	// Start returns only triggers older than the trigger with this ID. Pass
	// the ID of the last trigger on the previous page to read the next one;
	// zero starts at the newest trigger. The API returns no cursor of its own.
	//
	// No trigger is older than ID 1, so Start 1 returns an empty slice without
	// sending a request. (The API reads start 1 as "from the newest trigger",
	// which would hand back the first page again and loop forever.) Stop
	// paging when a page comes back empty.
	Start int
	// Limit is the most triggers to return on a page. The API defaults to 10
	// and allows at most 100.
	Limit int
}

func (o BroadcastTriggersOptions) values() url.Values {
	q := url.Values{}
	if o.Start != 0 {
		q.Set("start", strconv.Itoa(o.Start))
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	return q
}

// ListBroadcasts lists the API-triggered broadcasts in the workspace by
// sending a GET to /v1/broadcasts.
func (c *APIClient) ListBroadcasts(ctx context.Context) ([]Broadcast, error) {
	var resp struct {
		Broadcasts []Broadcast `json:"broadcasts"`
	}
	if err := c.doBroadcastRequest(ctx, "/v1/broadcasts", &resp); err != nil {
		return nil, err
	}
	return resp.Broadcasts, nil
}

// GetBroadcast reads one broadcast by sending a GET to /v1/broadcasts/{id}.
func (c *APIClient) GetBroadcast(ctx context.Context, broadcastID int) (*Broadcast, error) {
	if broadcastID <= 0 {
		return nil, ParamError{Param: "broadcastID"}
	}

	var resp struct {
		Broadcast Broadcast `json:"broadcast"`
	}
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/broadcasts/%d", broadcastID), &resp); err != nil {
		return nil, err
	}
	return &resp.Broadcast, nil
}

// GetBroadcastActions lists the actions of a broadcast, one page at a time,
// by sending a GET to /v1/broadcasts/{id}/actions. Pass the returned Next as
// opts.Start to read the next page.
func (c *APIClient) GetBroadcastActions(ctx context.Context, broadcastID int, opts BroadcastActionsOptions) (*BroadcastActionPage, error) {
	if broadcastID <= 0 {
		return nil, ParamError{Param: "broadcastID"}
	}

	var resp BroadcastActionPage
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/broadcasts/%d/actions", broadcastID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetBroadcastAction reads one action of a broadcast by sending a GET to
// /v1/broadcasts/{id}/actions/{action_id}.
func (c *APIClient) GetBroadcastAction(ctx context.Context, broadcastID, actionID int) (*BroadcastAction, error) {
	if broadcastID <= 0 {
		return nil, ParamError{Param: "broadcastID"}
	}
	if actionID <= 0 {
		return nil, ParamError{Param: "actionID"}
	}

	var resp broadcastActionEnvelope
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/broadcasts/%d/actions/%d", broadcastID, actionID), &resp); err != nil {
		return nil, err
	}
	return &resp.Action, nil
}

// GetBroadcastActionLanguage reads the language variant of a broadcast action
// by sending a GET to /v1/broadcasts/{id}/actions/{action_id}/language/{language}.
func (c *APIClient) GetBroadcastActionLanguage(ctx context.Context, broadcastID, actionID int, language string) (*BroadcastAction, error) {
	if broadcastID <= 0 {
		return nil, ParamError{Param: "broadcastID"}
	}
	if actionID <= 0 {
		return nil, ParamError{Param: "actionID"}
	}
	if language == "" {
		return nil, ParamError{Param: "language"}
	}

	var resp broadcastActionEnvelope
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/broadcasts/%d/actions/%d/language/%s", broadcastID, actionID, language), &resp); err != nil {
		return nil, err
	}
	return &resp.Action, nil
}

// GetBroadcastTriggers lists the times a broadcast was triggered, newest
// first, by sending a GET to /v1/broadcasts/{id}/triggers. To read the next
// page, pass the ID of the last trigger returned as opts.Start; an empty page
// means there are no more. When opts.Start is 1 it returns an empty slice
// without sending a request, since no trigger is older than ID 1.
func (c *APIClient) GetBroadcastTriggers(ctx context.Context, broadcastID int, opts BroadcastTriggersOptions) ([]BroadcastTrigger, error) {
	if broadcastID <= 0 {
		return nil, ParamError{Param: "broadcastID"}
	}
	if opts.Start == 1 {
		return []BroadcastTrigger{}, nil
	}

	var resp struct {
		Triggers []BroadcastTrigger `json:"triggers"`
	}
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/broadcasts/%d/triggers", broadcastID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return resp.Triggers, nil
}

// broadcastActionEnvelope is the wire shape of the single-action calls.
type broadcastActionEnvelope struct {
	Action BroadcastAction `json:"action"`
}

// doBroadcastRequest sends a GET for the broadcast read calls and decodes a
// 200 answer into out. Any other status is a *CustomerIOError.
func (c *APIClient) doBroadcastRequest(ctx context.Context, requestPath string, out any) error {
	return c.sendBroadcastRequest(ctx, "GET", requestPath, nil, out)
}

// sendBroadcastRequest sends a broadcast call with the given verb and JSON
// payload (nil for none) and decodes a 200 answer into out. Any other status
// is a *CustomerIOError. A nil out is for calls that answer without a body,
// such as a 204: any 2xx succeeds and the body is not read.
func (c *APIClient) sendBroadcastRequest(ctx context.Context, verb, requestPath string, payload, out any) error {
	body, err := c.broadcastResponseBody(ctx, verb, requestPath, payload, out == nil, 0)
	if err != nil || out == nil {
		return err
	}
	return json.Unmarshal(body, out)
}

// broadcastResponseBody sends a broadcast call with the given verb and JSON
// payload (nil for none) and returns the body of a 200 answer, or of any 2xx
// answer when any2xx is set. Any other status is a *CustomerIOError. It is for
// calls whose body isn't a single JSON document, or can be larger than 1 MiB:
// maxBody is doHTTPMax's bound on the body, 0 for doRequest's.
func (c *APIClient) broadcastResponseBody(ctx context.Context, verb, requestPath string, payload any, any2xx bool, maxBody int64) ([]byte, error) {
	body, statusCode, err := c.doRequestMax(ctx, verb, requestPath, payload, maxBody)
	if err != nil {
		return nil, err
	}

	ok := statusCode == http.StatusOK
	if any2xx {
		ok = statusCode >= 200 && statusCode < 300
	}
	if !ok {
		return nil, &CustomerIOError{
			status: statusCode,
			url:    c.URL + requestPath,
			body:   body,
		}
	}
	return body, nil
}

// withQuery appends the encoded query, if any, to a request path.
func withQuery(requestPath string, q url.Values) string {
	if encoded := q.Encode(); encoded != "" {
		return requestPath + "?" + encoded
	}
	return requestPath
}
