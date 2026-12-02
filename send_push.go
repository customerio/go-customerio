package customerio

import (
	"context"
	"encoding/json"
)

type SendPushRequest struct {
	MessageData             map[string]any    `json:"message_data,omitempty"`
	TransactionalMessageID  string            `json:"transactional_message_id,omitempty"`
	Identifiers             map[string]string `json:"identifiers"`
	To                      string            `json:"to,omitempty"`
	DisableMessageRetention *bool             `json:"disable_message_retention,omitempty"`
	SendToUnsubscribed      *bool             `json:"send_to_unsubscribed,omitempty"`
	QueueDraft              *bool             `json:"queue_draft,omitempty"`
	SendAt                  *int64            `json:"send_at,omitempty"`
	Language                *string           `json:"language,omitempty"`

	Title         string          `json:"title,omitempty"`
	Message       string          `json:"message,omitempty"`
	ImageURL      string          `json:"image_url,omitempty"`
	Link          string          `json:"link,omitempty"`
	CustomData    json.RawMessage `json:"custom_data,omitempty"`
	CustomPayload json.RawMessage `json:"custom_payload,omitempty"`
	Device        *Device         `json:"custom_device,omitempty"`
	Sound         string          `json:"sound,omitempty"`

	// AutoCreate, when true and TransactionalMessageID is a trigger name that
	// matches no message, creates an empty message with that trigger name.
	AutoCreate *bool `json:"auto_create,omitempty"`
	// Platform overrides the devices the message goes to for this send: "all"
	// (iOS and Android), "ios", "android", "web" or "all_and_web".
	//
	// Deprecated: The API marks platform as deprecated and is retiring it on
	// December 31, 2026. To send to browsers, use a web push message instead.
	Platform string `json:"platform,omitempty"`
}

type SendPushResponse struct {
	TransactionalResponse
}

// SendPush sends a single transactional push using the Customer.io transactional API
func (c *APIClient) SendPush(ctx context.Context, req *SendPushRequest) (*SendPushResponse, error) {
	resp, err := c.sendTransactional(ctx, TransactionalTypePush, req)
	if err != nil {
		return nil, err
	}

	return &SendPushResponse{
		*resp,
	}, nil
}
