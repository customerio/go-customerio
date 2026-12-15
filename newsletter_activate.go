package customerio

import "context"

// ActivateNewsletter activates a repeatable send (a "newsletter" in the API)
// so that it can be triggered with TriggerNewsletter, by sending a POST with
// no body to /v1/newsletters/{newsletter_id}/activate. It returns the
// repeatable send, with TriggerActivatedAt set to when it was activated.
// Activating sends nothing: the repeatable send sends only when it is
// triggered.
//
// Create the repeatable send first with CreateNewsletter and a TriggerMode of
// "api": the API does not activate it when it is created. Then activate it,
// then trigger it.
//
// The repeatable send needs a valid channel, at least one template and a
// sender. The API answers 400 when the repeatable send was not created with a
// TriggerMode of "api", is already active, is canceled, has no channel or
// template, or uses a setting that repeatable sends do not support; 402 when
// the workspace's Flex wallet cannot pay for the send; and 404 when it does
// not exist. Every refusal is returned as a *CustomerIOError.
func (c *APIClient) ActivateNewsletter(ctx context.Context, newsletterID int) (*Newsletter, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}

	var resp newsletterEnvelope
	if err := c.sendBroadcastRequest(ctx, "POST", formatPath("/v1/newsletters/%d/activate", newsletterID), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Newsletter, nil
}
