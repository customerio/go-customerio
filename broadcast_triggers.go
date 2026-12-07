package customerio

import (
	"context"
	"net/url"
	"strconv"
)

// BroadcastTriggerErrorsOptions pages GetBroadcastTriggerErrors. The zero
// value returns the first page with the API's default page size.
type BroadcastTriggerErrorsOptions struct {
	// Start is the Next value of the previous page; zero starts at the first
	// error.
	Start int
	// Limit is the most errors to return on a page.
	Limit int
}

func (o BroadcastTriggerErrorsOptions) values() url.Values {
	q := url.Values{}
	if o.Start != 0 {
		q.Set("start", strconv.Itoa(o.Start))
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	return q
}

// BroadcastTriggerErrorPage is one page of the errors a broadcast trigger
// produced while resolving its audience or data file.
type BroadcastTriggerErrorPage struct {
	// Errors holds the error messages on this page, in the form
	// "line <x>: <error text>".
	Errors []string `json:"errors"`
	// Next is the Start value for the next page. It is 0 when there are no
	// more errors: stop paging then, or when Errors comes back empty, since a
	// Start of 0 returns the first page again.
	Next int `json:"next"`
}

// broadcastTriggerEnvelope is the wire shape of the single-trigger calls.
type broadcastTriggerEnvelope struct {
	Trigger BroadcastTrigger `json:"trigger"`
}

// GetBroadcastTriggerStatus reads one trigger of a broadcast, the ID that
// TriggerBroadcast returns, by sending a GET to
// /v1/campaigns/{broadcast_id}/triggers/{trigger_id}. ProcessedAt is zero
// until the trigger is processed, and ScheduledAt and CancelledAt are zero
// unless it was scheduled or cancelled.
func (c *APIClient) GetBroadcastTriggerStatus(ctx context.Context, broadcastID, triggerID int) (*BroadcastTrigger, error) {
	if err := checkBroadcastTriggerIDs(broadcastID, triggerID); err != nil {
		return nil, err
	}

	var resp broadcastTriggerEnvelope
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/campaigns/%d/triggers/%d", broadcastID, triggerID), &resp); err != nil {
		return nil, err
	}
	return &resp.Trigger, nil
}

// GetBroadcastTriggerErrors lists the errors a broadcast trigger produced
// while resolving its audience or data file, one page at a time, by sending a
// GET to /v1/campaigns/{broadcast_id}/triggers/{trigger_id}/errors. Pass the
// returned Next as opts.Start to read the next page, and stop when Next is 0
// or Errors is empty: a Start of 0 returns the first page again, so a loop
// that keeps following Next never ends.
func (c *APIClient) GetBroadcastTriggerErrors(ctx context.Context, broadcastID, triggerID int, opts BroadcastTriggerErrorsOptions) (*BroadcastTriggerErrorPage, error) {
	if err := checkBroadcastTriggerIDs(broadcastID, triggerID); err != nil {
		return nil, err
	}

	var resp BroadcastTriggerErrorPage
	requestPath := withQuery(formatPath("/v1/campaigns/%d/triggers/%d/errors", broadcastID, triggerID), opts.values())
	if err := c.doBroadcastRequest(ctx, requestPath, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CancelBroadcastTrigger cancels a trigger scheduled with
// BroadcastOptions.ScheduledAt before it fires, by sending a POST with no body
// to /v1/campaigns/{broadcast_id}/triggers/{trigger_id}/cancel. It returns the
// trigger with CancelledAt set.
//
// A trigger with a RateLimit can also be cancelled while it sends: no more
// people enter the broadcast, and people who already entered continue through
// the workflow. Cancelling a trigger doesn't cancel the broadcast, so it can
// be triggered again. The API answers 409, returned as a *CustomerIOError,
// when the trigger is resolving its audience, is sending without a RateLimit,
// or has already sent.
func (c *APIClient) CancelBroadcastTrigger(ctx context.Context, broadcastID, triggerID int) (*BroadcastTrigger, error) {
	if err := checkBroadcastTriggerIDs(broadcastID, triggerID); err != nil {
		return nil, err
	}

	var resp broadcastTriggerEnvelope
	if err := c.sendBroadcastRequest(ctx, "POST", formatPath("/v1/campaigns/%d/triggers/%d/cancel", broadcastID, triggerID), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Trigger, nil
}

// checkBroadcastTriggerIDs returns a ParamError for the first ID that is not
// positive.
func checkBroadcastTriggerIDs(broadcastID, triggerID int) error {
	if broadcastID <= 0 {
		return ParamError{Param: "broadcastID"}
	}
	if triggerID <= 0 {
		return ParamError{Param: "triggerID"}
	}
	return nil
}
