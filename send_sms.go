package customerio

import (
	"context"
)

type SendSMSRequest struct {
	MessageData             map[string]any    `json:"message_data,omitempty"`
	TransactionalMessageID  string            `json:"transactional_message_id,omitempty"`
	Identifiers             map[string]string `json:"identifiers"`
	DisableMessageRetention *bool             `json:"disable_message_retention,omitempty"`
	SendToUnsubscribed      *bool             `json:"send_to_unsubscribed,omitempty"`
	QueueDraft              *bool             `json:"queue_draft,omitempty"`
	SendAt                  *int64            `json:"send_at,omitempty"`
	Language                *string           `json:"language,omitempty"`

	// From overrides the transactional message's sender. It must be an E.164
	// phone number (or Liquid that renders to one); a sender ID is rejected
	// with a 400.
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`

	// AutoCreate, when true and TransactionalMessageID is a trigger name that
	// matches no message, creates an empty message with that trigger name.
	AutoCreate *bool `json:"auto_create,omitempty"`
	// Tracked sets whether link clicks in this SMS are tracked, overriding the
	// transactional message's own setting.
	Tracked *bool `json:"tracked,omitempty"`
}

type SendSMSResponse struct {
	TransactionalResponse
}

// SendSMS sends a single transactional SMS using the Customer.io transactional API
func (c *APIClient) SendSMS(ctx context.Context, req *SendSMSRequest) (*SendSMSResponse, error) {
	resp, err := c.sendTransactional(ctx, TransactionalTypeSMS, req)
	if err != nil {
		return nil, err
	}

	return &SendSMSResponse{
		*resp,
	}, nil
}
