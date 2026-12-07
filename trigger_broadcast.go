package customerio

import (
	"context"
	"encoding/json"
	"net/http"
)

// BroadcastRecipients defines who receives a broadcast trigger.
// Set Segment for segment-based targeting, or set exactly one of
// Ids, Emails, PerUserData, DataFileURL, or Phones for direct targeting.
type BroadcastRecipients struct {
	Segment     map[string]any   `json:"segment,omitempty"`
	Ids         []string         `json:"ids,omitempty"`
	Emails      []string         `json:"emails,omitempty"`
	PerUserData []map[string]any `json:"per_user_data,omitempty"`
	DataFileURL string           `json:"data_file_url,omitempty"`
	// Phones sends the broadcast to the people whose phone attribute matches
	// one of these numbers. Include the country code, such as "+12065550101";
	// the people must already exist. The API allows at most 10000 numbers.
	// When another direct recipient field is set too, that field wins and
	// Phones is not sent.
	Phones []string `json:"phones,omitempty"`
	// Filter narrows the audience to the people who also match this filter,
	// such as only the listed people who have a device:
	//
	//	map[string]any{"device_attribute": map[string]any{"field": "id", "operator": "exists"}}
	//
	// It takes segment, attribute and device_attribute conditions, combined
	// with and, or and not. It is sent at the top level of the request next to
	// whichever recipient field is set, never inside Segment's recipients
	// filter. It needs an audience to narrow, Segment or a non-empty direct
	// recipient field: the API refuses it without one, since the broadcast's
	// saved audience can't be narrowed. The API checks it when the send
	// fires.
	Filter map[string]any `json:"-"`
}

// BroadcastOptions controls how the API processes direct recipients, and
// when and how fast the broadcast sends.
// Each flag only applies to certain recipient types; flags that don't
// apply to the chosen recipient type are dropped before sending, since
// extra fields cause server-side rejection. ScheduledAt, ExpiresAfter and
// RateLimit apply to every recipient type, Segment and none included.
type BroadcastOptions struct {
	IDIgnoreMissing    *bool
	EmailIgnoreMissing *bool
	EmailAddDuplicates *bool
	// PhoneIgnoreMissing skips phone numbers that match no person instead of
	// failing the trigger. It applies to Phones and to the "phone" key of
	// PerUserData and DataFileURL entries.
	PhoneIgnoreMissing *bool
	// PhoneAddDuplicates sends to every person who holds a phone number;
	// without it, a number that belongs to more than one person fails the
	// trigger. It applies to Phones and to the "phone" key of PerUserData and
	// DataFileURL entries.
	PhoneAddDuplicates *bool
	// ScheduledAt is the unix timestamp, in seconds, to send at. Zero sends
	// right away. The API refuses a time more than 5 minutes in the past.
	// Direct recipients are resolved when the request is made, while a
	// Segment filter is evaluated when the send fires. A scheduled trigger
	// can be cancelled with CancelBroadcastTrigger until it fires.
	ScheduledAt int64
	// ExpiresAfter is how many seconds after the send starts messages that
	// haven't gone out yet are discarded instead of delivered late, up to
	// 2592000 (30 days). Zero means no expiry, or 30 days when RateLimit is
	// set. The window starts at ScheduledAt when the send is scheduled, and
	// when the API receives the request otherwise.
	ExpiresAfter int
	// RateLimit lets people enter the broadcast at a fixed rate instead of all
	// at once. For a broadcast with one message this is the send rate; later
	// messages in a longer workflow can go out faster. The audience is fixed
	// on the first run.
	RateLimit *BroadcastRateLimit
}

// BroadcastResponse is returned when a broadcast is successfully triggered.
type BroadcastResponse struct {
	ID int `json:"id"`
}

// broadcastInput bundles the inputs to buildBroadcastPayload.
type broadcastInput struct {
	Data       map[string]any
	Recipients BroadcastRecipients
	Options    BroadcastOptions
}

// broadcastPayload is the wire shape for /v1/campaigns/{id}/triggers.
// Direct recipient fields (Ids/Emails/PerUserData/DataFileURL/Phones) sit at the top
// level; for segment-based targeting, the full BroadcastRecipients goes under
// Recipients. omitempty enforces mutual exclusion at marshal time.
type broadcastPayload struct {
	Data               map[string]any       `json:"data"`
	Ids                []string             `json:"ids,omitempty"`
	Emails             []string             `json:"emails,omitempty"`
	PerUserData        []map[string]any     `json:"per_user_data,omitempty"`
	DataFileURL        string               `json:"data_file_url,omitempty"`
	Recipients         *BroadcastRecipients `json:"recipients,omitempty"`
	IDIgnoreMissing    *bool                `json:"id_ignore_missing,omitempty"`
	EmailIgnoreMissing *bool                `json:"email_ignore_missing,omitempty"`
	EmailAddDuplicates *bool                `json:"email_add_duplicates,omitempty"`
	Phones             []string             `json:"phones,omitempty"`
	PhoneIgnoreMissing *bool                `json:"phone_ignore_missing,omitempty"`
	PhoneAddDuplicates *bool                `json:"phone_add_duplicates,omitempty"`
	ScheduledAt        int64                `json:"scheduled_at,omitempty"`
	ExpiresAfter       int                  `json:"expires_after,omitempty"`
	RateLimit          *BroadcastRateLimit  `json:"rate_limit,omitempty"`
	Filter             map[string]any       `json:"filter,omitempty"`
}

// TriggerBroadcast triggers a broadcast by POSTing to /v1/campaigns/{id}/triggers.
// For segment-based targeting, set recipients.Segment. For direct targeting, set exactly one
// of recipients.Ids, recipients.Emails, recipients.PerUserData, recipients.DataFileURL, or
// recipients.Phones. recipients.Filter narrows either kind.
// opts.IDIgnoreMissing/EmailIgnoreMissing/EmailAddDuplicates/PhoneIgnoreMissing/PhoneAddDuplicates
// apply only to direct targeting and are filtered to the recipient type in use;
// opts.ScheduledAt/ExpiresAfter/RateLimit are sent with any recipients.
// The returned ID identifies the trigger, for GetBroadcastTriggerStatus,
// GetBroadcastTriggerErrors and CancelBroadcastTrigger.
func (c *APIClient) TriggerBroadcast(ctx context.Context, broadcastID int, data map[string]any, recipients BroadcastRecipients, opts BroadcastOptions) (*BroadcastResponse, error) {
	if broadcastID <= 0 {
		return nil, ParamError{Param: "broadcastID"}
	}

	payload := buildBroadcastPayload(broadcastInput{Data: data, Recipients: recipients, Options: opts})

	requestPath := formatPath("/v1/campaigns/%d/triggers", broadcastID)
	body, statusCode, err := c.doRequest(ctx, "POST", requestPath, payload)
	if err != nil {
		return nil, err
	}

	if statusCode != http.StatusOK {
		return nil, &CustomerIOError{
			status: statusCode,
			url:    c.URL + requestPath,
			body:   body,
		}
	}

	var resp BroadcastResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// If a direct recipient field (ids, emails, per_user_data, data_file_url, phones) is present,
// it and its allowed companion options are flattened to the top level alongside data.
// Otherwise the full recipients struct is nested under a "recipients" key.
// The filter and the schedule, expiry and rate limit options go at the top level
// with any recipients.
func buildBroadcastPayload(in broadcastInput) broadcastPayload {
	r := in.Recipients
	o := in.Options
	p := broadcastPayload{Data: in.Data}

	switch {
	case len(r.Ids) > 0:
		p.Ids = r.Ids
		p.IDIgnoreMissing = o.IDIgnoreMissing
	case len(r.Emails) > 0:
		p.Emails = r.Emails
		p.EmailIgnoreMissing = o.EmailIgnoreMissing
		p.EmailAddDuplicates = o.EmailAddDuplicates
	case len(r.PerUserData) > 0:
		p.PerUserData = r.PerUserData
		p.IDIgnoreMissing = o.IDIgnoreMissing
		p.EmailIgnoreMissing = o.EmailIgnoreMissing
		p.EmailAddDuplicates = o.EmailAddDuplicates
		p.PhoneIgnoreMissing = o.PhoneIgnoreMissing
		p.PhoneAddDuplicates = o.PhoneAddDuplicates
	case r.DataFileURL != "":
		p.DataFileURL = r.DataFileURL
		p.IDIgnoreMissing = o.IDIgnoreMissing
		p.EmailIgnoreMissing = o.EmailIgnoreMissing
		p.EmailAddDuplicates = o.EmailAddDuplicates
		p.PhoneIgnoreMissing = o.PhoneIgnoreMissing
		p.PhoneAddDuplicates = o.PhoneAddDuplicates
	case len(r.Phones) > 0:
		p.Phones = r.Phones
		p.PhoneIgnoreMissing = o.PhoneIgnoreMissing
		p.PhoneAddDuplicates = o.PhoneAddDuplicates
	default:
		p.Recipients = &r
	}

	p.ScheduledAt = o.ScheduledAt
	p.ExpiresAfter = o.ExpiresAfter
	p.RateLimit = o.RateLimit
	p.Filter = r.Filter

	return p
}
