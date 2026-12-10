package customerio

import (
	"context"
	"strings"
)

// ReportingWebhook is a reporting webhook: a URL that Customer.io posts
// message and subscription events to, like "email_delivered" or
// "customer_unsubscribed", as they happen.
type ReportingWebhook struct {
	// ID identifies the webhook.
	ID int `json:"id"`
	// Name is the webhook's name.
	Name string `json:"name"`
	// Type is "webhook" for a standard reporting webhook or "js" for a
	// JavaScript webhook.
	Type string `json:"type"`
	// Endpoint is the URL events are posted to.
	Endpoint string `json:"endpoint"`
	// Events are the event types posted to the webhook.
	Events []string `json:"events"`
	// Disabled is true when the webhook does not post events.
	Disabled bool `json:"disabled"`
	// FullResolution is true when every open and click is posted, and false
	// when only unique ones are.
	FullResolution bool `json:"full_resolution"`
	// WithContent is true when message content is added to "sent" events,
	// topic preferences to "cio_subscription_preferences_changed" events, and
	// the new attribute value to email tracking consent events.
	WithContent bool `json:"with_content"`
}

// CreateReportingWebhookRequest describes a reporting webhook to create with
// CreateReportingWebhook. Fields left at their zero value are not sent.
type CreateReportingWebhookRequest struct {
	// Endpoint is the required URL to post events to.
	Endpoint string `json:"endpoint"`
	// Events are the event types to post, like "email_sent" or
	// "customer_unsubscribed". An enabled webhook needs at least one.
	Events []string `json:"events,omitempty"`
	// Name is the webhook's name.
	Name string `json:"name,omitempty"`
	// Disabled creates the webhook without posting events. Unless it is
	// true, the webhook starts posting events as soon as it is created.
	Disabled bool `json:"disabled,omitempty"`
	// FullResolution posts every open and click. By default only unique
	// ones are posted.
	FullResolution bool `json:"full_resolution,omitempty"`
	// WithContent adds message content to "sent" events, topic preferences
	// to "cio_subscription_preferences_changed" events, and the new attribute
	// value to email tracking consent events.
	WithContent bool `json:"with_content,omitempty"`
}

// UpdateReportingWebhookRequest holds the fields to change with
// UpdateReportingWebhook. Only the fields that are set (non-nil) are sent,
// and only those change; a field set to its zero value, like a pointer to
// false, is sent too. Events, when set, replaces the whole list.
type UpdateReportingWebhookRequest struct {
	// Endpoint is the URL to post events to.
	Endpoint *string `json:"endpoint,omitempty"`
	// Events are the event types to post. They replace the webhook's list.
	// An enabled webhook needs at least one.
	Events *[]string `json:"events,omitempty"`
	// Name is the webhook's name.
	Name *string `json:"name,omitempty"`
	// Disabled stops (true) or starts (false) posting events.
	Disabled *bool `json:"disabled,omitempty"`
	// FullResolution posts every open and click (true) or only unique ones
	// (false).
	FullResolution *bool `json:"full_resolution,omitempty"`
	// WithContent adds message content to "sent" events, topic preferences
	// to "cio_subscription_preferences_changed" events, and the new attribute
	// value to email tracking consent events.
	WithContent *bool `json:"with_content,omitempty"`
}

// ListReportingWebhooks lists the reporting webhooks in the workspace by
// sending a GET to /v1/reporting_webhooks. With no webhooks the list is
// empty.
func (c *APIClient) ListReportingWebhooks(ctx context.Context) ([]ReportingWebhook, error) {
	var resp struct {
		ReportingWebhooks []ReportingWebhook `json:"reporting_webhooks"`
	}
	if err := c.doBroadcastRequest(ctx, "/v1/reporting_webhooks", &resp); err != nil {
		return nil, err
	}
	return resp.ReportingWebhooks, nil
}

// CreateReportingWebhook creates a reporting webhook by sending a POST to
// /v1/reporting_webhooks, and returns the new webhook. Unless req.Disabled is
// true, it starts posting events to req.Endpoint as soon as it is created.
func (c *APIClient) CreateReportingWebhook(ctx context.Context, req *CreateReportingWebhookRequest) (*ReportingWebhook, error) {
	if req == nil {
		return nil, ParamError{Param: "req"}
	}
	if strings.TrimSpace(req.Endpoint) == "" {
		return nil, ParamError{Param: "Endpoint"}
	}
	// The API refuses an enabled webhook with no events: "You cannot enable
	// a webhook without selecting any events".
	if !req.Disabled && len(req.Events) == 0 {
		return nil, ParamError{Param: "events"}
	}

	var resp ReportingWebhook
	if err := c.sendBroadcastRequest(ctx, "POST", "/v1/reporting_webhooks", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetReportingWebhook reads one reporting webhook by its ID by sending a GET
// to /v1/reporting_webhooks/{id}. For an ID that doesn't exist the API answers
// with a 404, returned as a *CustomerIOError.
func (c *APIClient) GetReportingWebhook(ctx context.Context, webhookID int) (*ReportingWebhook, error) {
	if webhookID <= 0 {
		return nil, ParamError{Param: "webhookID"}
	}

	var resp ReportingWebhook
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/reporting_webhooks/%d", webhookID), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateReportingWebhook changes a reporting webhook by sending a PUT to
// /v1/reporting_webhooks/{id}, and returns the updated webhook. Only the
// fields set in req change; the others keep their values. Events, when set,
// replaces the whole list.
func (c *APIClient) UpdateReportingWebhook(ctx context.Context, webhookID int, req *UpdateReportingWebhookRequest) (*ReportingWebhook, error) {
	if webhookID <= 0 {
		return nil, ParamError{Param: "webhookID"}
	}
	if req == nil {
		return nil, ParamError{Param: "req"}
	}

	var resp ReportingWebhook
	if err := c.sendBroadcastRequest(ctx, "PUT", formatPath("/v1/reporting_webhooks/%d", webhookID), req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteReportingWebhook deletes a reporting webhook by its ID by sending a
// DELETE to /v1/reporting_webhooks/{id}, which stops its events. Any 2xx
// answer succeeds. For an ID that doesn't exist the API answers with a 404,
// returned as a *CustomerIOError.
func (c *APIClient) DeleteReportingWebhook(ctx context.Context, webhookID int) error {
	if webhookID <= 0 {
		return ParamError{Param: "webhookID"}
	}

	return c.sendBroadcastRequest(ctx, "DELETE", formatPath("/v1/reporting_webhooks/%d", webhookID), nil, nil)
}
