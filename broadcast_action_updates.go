package customerio

import "context"

// BroadcastActionHeader is one email or webhook header in an
// UpdateBroadcastActionRequest.
type BroadcastActionHeader struct {
	// Name is the header name.
	Name string `json:"name"`
	// Value is the header value.
	Value string `json:"value"`
}

// UpdateBroadcastActionRequest holds the changes to make with
// UpdateBroadcastAction or UpdateBroadcastActionLanguage, and with
// UpdateCampaignAction or UpdateCampaignActionLanguage for a campaign's
// actions. Only the fields you set change; fields left nil are not sent and
// keep their current values. Set only the fields that apply to the action's
// type.
type UpdateBroadcastActionRequest struct {
	// Body is the message body, or the webhook payload. For an SMS it can't be
	// empty.
	Body *string `json:"body,omitempty"`
	// Recipient is who the message goes to, often Liquid such as
	// {{customer.email}}.
	Recipient *string `json:"recipient,omitempty"`
	// SendingState is "automatic", "draft" or "off".
	SendingState *string `json:"sending_state,omitempty"`

	// Subject is the subject line, for an email.
	Subject *string `json:"subject,omitempty"`
	// FromID identifies the sender, for an email or an SMS.
	FromID *int `json:"from_id,omitempty"`
	// ReplyToID identifies the reply-to address, for an email.
	ReplyToID *int `json:"reply_to_id,omitempty"`
	// PreheaderText is the preview text shown next to an email's subject line.
	PreheaderText *string `json:"preheader_text,omitempty"`
	// BodyAMP is the AMP version of an email body.
	BodyAMP *string `json:"body_amp,omitempty"`
	// BodyPlain is the plain-text version of an email body.
	BodyPlain *string `json:"body_plain,omitempty"`
	// Headers are headers to add or change, for an email or a webhook. An
	// empty list is not sent.
	Headers []BroadcastActionHeader `json:"headers,omitempty"`

	// ImageURL is the image that makes an SMS an MMS. Send it together with
	// Body; an empty string removes the image.
	ImageURL *string `json:"image_url,omitempty"`

	// URL is the address a webhook action calls.
	URL *string `json:"url,omitempty"`
	// Method is the HTTP method a webhook action uses, such as "post".
	Method *string `json:"method,omitempty"`
}

// UpdateBroadcastAction changes an action of a broadcast by sending a PUT to
// /v1/broadcasts/{id}/actions/{action_id}, and returns the updated action.
// Only the fields set in req change. Later sends of the broadcast use the new
// content. Apart from SMS, content made in Design Studio can't be changed
// this way.
func (c *APIClient) UpdateBroadcastAction(ctx context.Context, broadcastID, actionID int, req *UpdateBroadcastActionRequest) (*BroadcastAction, error) {
	if broadcastID <= 0 {
		return nil, ParamError{Param: "broadcastID"}
	}
	if actionID <= 0 {
		return nil, ParamError{Param: "actionID"}
	}
	if req == nil {
		return nil, ParamError{Param: "req"}
	}

	var resp broadcastActionEnvelope
	if err := c.sendBroadcastRequest(ctx, "PUT", formatPath("/v1/broadcasts/%d/actions/%d", broadcastID, actionID), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Action, nil
}

// UpdateBroadcastActionLanguage changes the language variant of a broadcast
// action by sending a PUT to
// /v1/broadcasts/{id}/actions/{action_id}/language/{language}, and returns
// the updated variant. Only the fields set in req change. Content made in
// Design Studio can't be changed this way.
func (c *APIClient) UpdateBroadcastActionLanguage(ctx context.Context, broadcastID, actionID int, language string, req *UpdateBroadcastActionRequest) (*BroadcastAction, error) {
	if broadcastID <= 0 {
		return nil, ParamError{Param: "broadcastID"}
	}
	if actionID <= 0 {
		return nil, ParamError{Param: "actionID"}
	}
	if language == "" {
		return nil, ParamError{Param: "language"}
	}
	if req == nil {
		return nil, ParamError{Param: "req"}
	}

	var resp broadcastActionEnvelope
	if err := c.sendBroadcastRequest(ctx, "PUT", formatPath("/v1/broadcasts/%d/actions/%d/language/%s", broadcastID, actionID, language), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Action, nil
}
