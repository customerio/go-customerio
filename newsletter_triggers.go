package customerio

import "context"

// TriggerNewsletterRequest is the body of TriggerNewsletter: who gets the
// repeatable send, the data for its message, and when and how fast it sends.
//
// Set at most one of Recipients, IDs, Emails, Phones, PerUserData and
// DataFileURL; the API refuses more than one with a 422. With none of them,
// the trigger goes to the people who match the conditions set on the
// repeatable send, and the API refuses it with a 422 when the repeatable send
// has no conditions.
//
// A nil list or map is not sent. A list or map that is not nil is sent as
// given, even when it is empty: the API refuses an empty IDs, Emails, Phones
// or PerUserData with a 422, instead of sending to the repeatable send's
// conditions. Other fields left at their zero value are not sent.
type TriggerNewsletterRequest struct {
	// Recipients is the conditions that define the people who get the
	// repeatable send, such as
	// map[string]any{"segment": map[string]any{"id": 3}}. Conditions combine
	// with "and", "or" and "not". A Recipients filter sets the audience when
	// the trigger sends.
	Recipients map[string]any
	// IDs are the IDs of the people who get the repeatable send, up to 10000.
	// Each ID must belong to a person who already exists. If the workspace
	// identifies people by email, use Emails instead.
	IDs []string
	// Emails are the email addresses of the people who get the repeatable
	// send, up to 10000. Each address must belong to a person who already
	// exists.
	Emails []string
	// Phones are the phone numbers of the people who get the repeatable send,
	// up to 10000, matched to the phone attribute of people who already exist.
	// Include the country code, such as "+12065550101".
	Phones []string
	// PerUserData lists the people who get the repeatable send, up to 10000,
	// each an object with an "id", "email" or "phone" key and a "data" object
	// for that person's message.
	PerUserData []map[string]any
	// DataFileURL is the URL of a JSON Lines file with one person per line,
	// each identified by an "id", "email" or "phone" key with that person's
	// "data". The file can be gzip-compressed.
	DataFileURL string

	// Filter limits the audience to the people who also match these
	// conditions, checked when the trigger sends. Send it with Recipients, a
	// list that is not empty, or DataFileURL: the API refuses it with a 422
	// otherwise.
	Filter map[string]any

	// Data is the data to use in the message, referenced with liquid as
	// {{trigger.<property>}}. By default it can be up to 50KB.
	Data map[string]any

	// IDIgnoreMissing skips an ID that matches no person instead of failing
	// the trigger. It applies to IDs, PerUserData and DataFileURL.
	IDIgnoreMissing *bool
	// EmailIgnoreMissing skips an email address that matches no person
	// instead of failing the trigger. It applies to Emails, PerUserData and
	// DataFileURL.
	EmailIgnoreMissing *bool
	// EmailAddDuplicates sends to every person with an email address that
	// belongs to more than one person, instead of failing the trigger. It
	// applies to Emails, PerUserData and DataFileURL.
	EmailAddDuplicates *bool
	// PhoneIgnoreMissing skips a phone number that matches no person instead
	// of failing the trigger. It applies to Phones and to the "phone" key in
	// PerUserData and DataFileURL.
	PhoneIgnoreMissing *bool
	// PhoneAddDuplicates sends to every person with a phone number that
	// belongs to more than one person, instead of failing the trigger. It
	// applies to Phones and to the "phone" key in PerUserData and DataFileURL.
	PhoneAddDuplicates *bool

	// ScheduledAt is the unix timestamp, in seconds, when the trigger sends.
	// Zero sends right away. The API refuses a time more than 5 minutes in the
	// past. A scheduled trigger can be cancelled with CancelNewsletterTrigger.
	ScheduledAt int64
	// ExpiresAfter is the number of seconds after the send starts that the
	// trigger expires, up to 2592000 (30 days); messages not sent by then are
	// discarded. Zero uses the expiry of the repeatable send.
	ExpiresAfter int
	// RateLimit sends to the audience at a fixed rate, not all at the same
	// time. Nil uses the rate limit of the repeatable send. The API refuses
	// the trigger with a 422 when the repeatable send uses the Daily ramp
	// rate limit.
	RateLimit *BroadcastRateLimit
}

// newsletterTriggerPayload is the wire shape of TriggerNewsletterRequest.
// Lists and maps are pointers so that a nil one is left out while an empty
// one is still sent.
type newsletterTriggerPayload struct {
	Recipients         *map[string]any     `json:"recipients,omitempty"`
	IDs                *[]string           `json:"ids,omitempty"`
	Emails             *[]string           `json:"emails,omitempty"`
	Phones             *[]string           `json:"phones,omitempty"`
	PerUserData        *[]map[string]any   `json:"per_user_data,omitempty"`
	DataFileURL        string              `json:"data_file_url,omitempty"`
	Filter             *map[string]any     `json:"filter,omitempty"`
	Data               map[string]any      `json:"data,omitempty"`
	IDIgnoreMissing    *bool               `json:"id_ignore_missing,omitempty"`
	EmailIgnoreMissing *bool               `json:"email_ignore_missing,omitempty"`
	EmailAddDuplicates *bool               `json:"email_add_duplicates,omitempty"`
	PhoneIgnoreMissing *bool               `json:"phone_ignore_missing,omitempty"`
	PhoneAddDuplicates *bool               `json:"phone_add_duplicates,omitempty"`
	ScheduledAt        int64               `json:"scheduled_at,omitempty"`
	ExpiresAfter       int                 `json:"expires_after,omitempty"`
	RateLimit          *BroadcastRateLimit `json:"rate_limit,omitempty"`
}

func (r *TriggerNewsletterRequest) payload() newsletterTriggerPayload {
	return newsletterTriggerPayload{
		Recipients:         mapIfSet(r.Recipients),
		IDs:                sliceIfSet(r.IDs),
		Emails:             sliceIfSet(r.Emails),
		Phones:             sliceIfSet(r.Phones),
		PerUserData:        sliceIfSet(r.PerUserData),
		DataFileURL:        r.DataFileURL,
		Filter:             mapIfSet(r.Filter),
		Data:               r.Data,
		IDIgnoreMissing:    r.IDIgnoreMissing,
		EmailIgnoreMissing: r.EmailIgnoreMissing,
		EmailAddDuplicates: r.EmailAddDuplicates,
		PhoneIgnoreMissing: r.PhoneIgnoreMissing,
		PhoneAddDuplicates: r.PhoneAddDuplicates,
		ScheduledAt:        r.ScheduledAt,
		ExpiresAfter:       r.ExpiresAfter,
		RateLimit:          r.RateLimit,
	}
}

func sliceIfSet[T any](s []T) *[]T {
	if s == nil {
		return nil
	}
	return &s
}

func mapIfSet(m map[string]any) *map[string]any {
	if m == nil {
		return nil
	}
	return &m
}

// TriggerNewsletterResponse is the answer to TriggerNewsletter.
type TriggerNewsletterResponse struct {
	// ID is the trigger ID, for CancelNewsletterTrigger.
	ID int `json:"id"`
}

// CancelNewsletterTriggerResponse is the answer to CancelNewsletterTrigger.
type CancelNewsletterTriggerResponse struct {
	// ID is the ID of the cancelled trigger.
	ID int `json:"id"`
	// CancelledAt is the unix timestamp, in seconds, when the trigger was
	// cancelled. Cancelling a trigger again returns the time of the first
	// cancel.
	CancelledAt int64 `json:"cancelled_at"`
}

// TriggerNewsletter triggers a repeatable send (a "newsletter" in the API) by
// sending a POST to /v1/newsletters/{newsletter_id}/triggers, and returns the
// trigger ID. See TriggerNewsletterRequest for the audience, data, schedule
// and pace; &TriggerNewsletterRequest{} sends to the people who match the
// conditions of the repeatable send.
//
// The repeatable send must be active and not paused: the API answers 400
// otherwise, and 404 when it does not exist. By default the API accepts 1
// trigger request every 10 seconds across all the repeatable sends and
// broadcasts in the workspace, and up to 5 unfinished triggers for each
// repeatable send; past either, it answers 429. Every refusal is returned as
// a *CustomerIOError. A nil req returns a ParamError without calling the API.
func (c *APIClient) TriggerNewsletter(ctx context.Context, newsletterID int, req *TriggerNewsletterRequest) (*TriggerNewsletterResponse, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}
	if req == nil {
		return nil, ParamError{Param: "req"}
	}

	var resp TriggerNewsletterResponse
	if err := c.sendBroadcastRequest(ctx, "POST", formatPath("/v1/newsletters/%d/triggers", newsletterID), req.payload(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CancelNewsletterTrigger cancels a trigger that TriggerNewsletter sent, by
// sending a POST with no body to
// /v1/newsletters/{newsletter_id}/triggers/{trigger_id}/cancel. A trigger
// that has not started never sends, and one that is sending with a rate limit
// stops at its next batch. Cancelling a trigger that is already cancelled
// succeeds and returns the time of the first cancel.
//
// The API answers 404 when the trigger does not exist for this repeatable
// send, and 409 when the trigger already ended or expired, or is sending
// without a rate limit, both returned as a *CustomerIOError.
func (c *APIClient) CancelNewsletterTrigger(ctx context.Context, newsletterID, triggerID int) (*CancelNewsletterTriggerResponse, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}
	if triggerID <= 0 {
		return nil, ParamError{Param: "triggerID"}
	}

	var resp CancelNewsletterTriggerResponse
	if err := c.sendBroadcastRequest(ctx, "POST", formatPath("/v1/newsletters/%d/triggers/%d/cancel", newsletterID, triggerID), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
