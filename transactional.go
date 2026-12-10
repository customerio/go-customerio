package customerio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type TransactionalType int

const (
	TransactionalTypeEmail        TransactionalType = 0
	TransactionalTypePush         TransactionalType = 1
	TransactionalTypeSMS          TransactionalType = 2
	TransactionalTypeInboxMessage TransactionalType = 3
	TransactionalTypeInApp        TransactionalType = 4
	TransactionalTypeWhatsApp     TransactionalType = 5
)

var typeToApi = map[TransactionalType]string{
	TransactionalTypeEmail:        "email",
	TransactionalTypePush:         "push",
	TransactionalTypeSMS:          "sms",
	TransactionalTypeInboxMessage: "inbox_message",
	TransactionalTypeInApp:        "in_app",
	TransactionalTypeWhatsApp:     "whatsapp",
}

var ErrInvalidTransactionalMessageType = errors.New("unknown transactional message type")

func (c *APIClient) sendTransactional(ctx context.Context, typ TransactionalType, req any) (*TransactionalResponse, error) {
	api, ok := typeToApi[typ]
	if !ok {
		return nil, ErrInvalidTransactionalMessageType
	}
	if missingTransactionalMessageID(req) {
		return nil, ParamError{Param: "transactional_message_id"}
	}

	body, statusCode, err := c.doRequest(ctx, "POST", formatPath("/v1/send/%s", api), req)
	if err != nil {
		return nil, err
	}

	if statusCode != http.StatusOK {
		var meta struct {
			Meta struct {
				Err string `json:"error"`
			} `json:"meta"`
		}
		if err := json.Unmarshal(body, &meta); err != nil {
			return nil, &TransactionalError{
				StatusCode: statusCode,
				Err:        string(body),
			}
		}
		return nil, &TransactionalError{
			StatusCode: statusCode,
			Err:        meta.Meta.Err,
		}
	}

	var resp TransactionalResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// missingTransactionalMessageID reports whether req is a push, SMS, WhatsApp,
// in-app or inbox send without a TransactionalMessageID. The API refuses
// those with a 400 (Missing required field: "transactional_message_id"), so
// the send fails with a ParamError before anything is sent. Email is left
// out: it can be sent without a template.
func missingTransactionalMessageID(req any) bool {
	switch r := req.(type) {
	case *SendPushRequest:
		return r != nil && r.TransactionalMessageID == ""
	case *SendSMSRequest:
		return r != nil && r.TransactionalMessageID == ""
	case *SendWhatsAppRequest:
		return r != nil && r.TransactionalMessageID == ""
	case *SendInAppRequest:
		return r != nil && r.TransactionalMessageID == ""
	case *SendInboxMessageRequest:
		return r != nil && r.TransactionalMessageID == ""
	}
	return false
}

// TransactionalResponse  is a response to the send of a transactional message.
type TransactionalResponse struct {
	// DeliveryID is a unique id for the given message.
	DeliveryID string `json:"delivery_id"`
	// QueuedAt is when the message was queued.
	QueuedAt time.Time `json:"queued_at"`
	// SendAt is when a scheduled message is set to send. It is nil unless the
	// request set a future SendAt.
	SendAt *time.Time `json:"send_at,omitempty"`
}

func (t *TransactionalResponse) UnmarshalJSON(b []byte) error {
	var r struct {
		DeliveryID string `json:"delivery_id"`
		QueuedAt   int64  `json:"queued_at"`
		SendAt     *int64 `json:"send_at"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return err
	}
	t.DeliveryID = r.DeliveryID
	t.QueuedAt = time.Unix(r.QueuedAt, 0)
	t.SendAt = nil
	if r.SendAt != nil {
		sendAt := time.Unix(*r.SendAt, 0)
		t.SendAt = &sendAt
	}
	return nil
}

// TransactionalError is returned if a transactional message fails to send.
type TransactionalError struct {
	// Err is a more specific error message.
	Err string
	// StatusCode is the http status code for the error.
	StatusCode int
}

func (e *TransactionalError) Error() string {
	return fmt.Sprintf("%d: %s", e.StatusCode, e.Err)
}

// TransactionalMessage describes a transactional message: the template you
// send with SendEmail, SendPush and the other Send methods. It is returned by
// ListTransactionalMessages and GetTransactionalMessage.
type TransactionalMessage struct {
	// ID identifies the transactional message.
	ID int `json:"id"`
	// Name is the name set for the message.
	Name string `json:"name"`
	// Description describes the message.
	Description string `json:"description"`
	// SendToUnsubscribed is true when people whose unsubscribed attribute is
	// true can still receive the message.
	SendToUnsubscribed bool `json:"send_to_unsubscribed"`
	// LinkTracking is true when link tracking is on.
	LinkTracking bool `json:"link_tracking"`
	// OpenTracking is true when open tracking is on.
	OpenTracking bool `json:"open_tracking"`
	// HideMessageBody is true when message contents are not kept in delivery
	// history.
	HideMessageBody bool `json:"hide_message_body"`
	// QueueDrafts is true when messages queue as drafts instead of sending.
	QueueDrafts bool `json:"queue_drafts"`
	// TriggerName is the trigger name set for the message, which you can pass
	// as TransactionalMessageID when sending (with AutoCreate, to create the
	// message if none matches). It is empty when none is set.
	TriggerName string `json:"trigger_name"`
	// CreatedAt and UpdatedAt are unix timestamps in seconds.
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`
}

// TransactionalContent is one content variant (language) of a transactional
// message, including its body. It is returned by the
// GetTransactionalMessageContent* and UpdateTransactionalMessage* methods.
type TransactionalContent struct {
	// ID identifies the content variant. Pass it as contentID to
	// GetTransactionalMessageContent and UpdateTransactionalMessageContent.
	ID int `json:"id"`
	// Name is the name of the transactional message.
	Name string `json:"name"`
	// Created and Updated are unix timestamps in seconds.
	Created int64 `json:"created"`
	Updated int64 `json:"updated"`
	// Body is the message body. For an SMS linked to Design Studio, it is SMS
	// markup.
	Body string `json:"body"`
	// ImageURL is, for an SMS, the URL of the image that makes it an MMS.
	ImageURL string `json:"image_url"`
	// Language is the language of this variant; empty for the default variant.
	Language string `json:"language"`
	// Type is the kind of message, such as "email" or "push".
	Type string `json:"type"`
	// From is the sender address.
	From string `json:"from"`
	// FromID identifies the sender.
	FromID *int `json:"from_id"`
	// ReplyTo is the reply-to address.
	ReplyTo string `json:"reply_to"`
	// ReplyToID identifies the reply-to address. It is nil when none is set.
	ReplyToID *int `json:"reply_to_id"`
	// Preprocessor is the CSS preprocessor, such as "premailer".
	Preprocessor string `json:"preprocessor"`
	// Recipient is the recipient address, often Liquid such as
	// {{customer.email}}.
	Recipient string `json:"recipient"`
	// Subject is the email subject line.
	Subject string `json:"subject"`
	// CC and BCC are the carbon-copy and blind-copy addresses.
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
	// Headers holds the email headers as a JSON-encoded string, as the API
	// returns them.
	Headers string `json:"headers"`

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
}

// TransactionalHeader is one email header in an UpdateTransactionalContentRequest.
type TransactionalHeader struct {
	// Name is the header name.
	Name string `json:"name"`
	// Value is the header value.
	Value string `json:"value"`
}

// UpdateTransactionalContentRequest is the content to write with
// UpdateTransactionalMessageContent or UpdateTransactionalMessageLanguage.
// Only the fields you set change; fields left nil are not sent and keep their
// current values.
type UpdateTransactionalContentRequest struct {
	// Body is the message body. It can't be empty for an SMS.
	Body *string `json:"body,omitempty"`
	// ImageURL is, for an SMS, the image that makes it an MMS. Set it to an
	// empty string to remove the image.
	ImageURL *string `json:"image_url,omitempty"`
	// FromID identifies the sender.
	FromID *int `json:"from_id,omitempty"`
	// ReplyToID identifies the reply-to address.
	ReplyToID *int `json:"reply_to_id,omitempty"`
	// Subject is the email subject line.
	Subject *string `json:"subject,omitempty"`
	// PreheaderText is the preview text shown next to the subject line.
	PreheaderText *string `json:"preheader_text,omitempty"`
	// BodyPlain is the plain-text version of an email body.
	BodyPlain *string `json:"body_plain,omitempty"`
	// BodyAMP is the AMP version of an email body.
	BodyAMP *string `json:"body_amp,omitempty"`
	// Headers are the email headers. Leave it nil to keep the current headers;
	// point it at an empty slice to remove them all:
	//
	//	Headers: &[]TransactionalHeader{}
	Headers *[]TransactionalHeader `json:"headers,omitempty"`
}

// ListTransactionalMessages lists the transactional messages in the workspace
// by sending a GET to /v1/transactional. It returns the messages themselves,
// not their deliveries.
func (c *APIClient) ListTransactionalMessages(ctx context.Context) ([]TransactionalMessage, error) {
	var resp struct {
		Messages []TransactionalMessage `json:"messages"`
	}
	if err := c.doTransactionalRequest(ctx, "GET", "/v1/transactional", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Messages, nil
}

// GetTransactionalMessage reads one transactional message by sending a GET to
// /v1/transactional/{id}.
func (c *APIClient) GetTransactionalMessage(ctx context.Context, transactionalID int) (*TransactionalMessage, error) {
	if transactionalID <= 0 {
		return nil, ParamError{Param: "transactionalID"}
	}

	var resp struct {
		Message TransactionalMessage `json:"message"`
	}
	if err := c.doTransactionalRequest(ctx, "GET", formatPath("/v1/transactional/%d", transactionalID), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Message, nil
}

// GetTransactionalMessageContents lists the content variants of a
// transactional message, one per language, by sending a GET to
// /v1/transactional/{id}/contents.
func (c *APIClient) GetTransactionalMessageContents(ctx context.Context, transactionalID int) ([]TransactionalContent, error) {
	if transactionalID <= 0 {
		return nil, ParamError{Param: "transactionalID"}
	}

	var resp struct {
		Contents []TransactionalContent `json:"contents"`
	}
	if err := c.doTransactionalRequest(ctx, "GET", formatPath("/v1/transactional/%d/contents", transactionalID), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Contents, nil
}

// GetTransactionalMessageContent reads one content variant of a transactional
// message by its ID, by sending a GET to
// /v1/transactional/{id}/contents/{content_id}. To look a variant up by
// language instead, use GetTransactionalMessageLanguage.
func (c *APIClient) GetTransactionalMessageContent(ctx context.Context, transactionalID, contentID int) (*TransactionalContent, error) {
	if transactionalID <= 0 {
		return nil, ParamError{Param: "transactionalID"}
	}
	if contentID <= 0 {
		return nil, ParamError{Param: "contentID"}
	}

	var resp transactionalContentEnvelope
	if err := c.doTransactionalRequest(ctx, "GET", formatPath("/v1/transactional/%d/contents/%d", transactionalID, contentID), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Content, nil
}

// GetTransactionalMessageLanguage reads the content variant of a transactional
// message in one language, by sending a GET to
// /v1/transactional/{id}/language/{language}.
func (c *APIClient) GetTransactionalMessageLanguage(ctx context.Context, transactionalID int, language string) (*TransactionalContent, error) {
	if transactionalID <= 0 {
		return nil, ParamError{Param: "transactionalID"}
	}
	if language == "" {
		return nil, ParamError{Param: "language"}
	}

	var resp transactionalContentEnvelope
	if err := c.doTransactionalRequest(ctx, "GET", formatPath("/v1/transactional/%d/language/%s", transactionalID, language), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Content, nil
}

// UpdateTransactionalMessageContent updates one content variant of a
// transactional message by sending a PUT to
// /v1/transactional/{id}/content/{content_id}. Only the fields set in req
// change. Later sends use the new content, so test it first. Content made in
// Design Studio, other than SMS, can't be changed this way.
func (c *APIClient) UpdateTransactionalMessageContent(ctx context.Context, transactionalID, contentID int, req *UpdateTransactionalContentRequest) (*TransactionalContent, error) {
	if transactionalID <= 0 {
		return nil, ParamError{Param: "transactionalID"}
	}
	if contentID <= 0 {
		return nil, ParamError{Param: "contentID"}
	}
	if req == nil {
		return nil, ParamError{Param: "req"}
	}

	var resp transactionalContentEnvelope
	if err := c.doTransactionalRequest(ctx, "PUT", formatPath("/v1/transactional/%d/content/%d", transactionalID, contentID), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Content, nil
}

// UpdateTransactionalMessageLanguage updates the content variant of a
// transactional message in one language by sending a PUT to
// /v1/transactional/{id}/language/{language}. Only the fields set in req
// change. Content made in Design Studio can't be changed this way.
func (c *APIClient) UpdateTransactionalMessageLanguage(ctx context.Context, transactionalID int, language string, req *UpdateTransactionalContentRequest) (*TransactionalContent, error) {
	if transactionalID <= 0 {
		return nil, ParamError{Param: "transactionalID"}
	}
	if language == "" {
		return nil, ParamError{Param: "language"}
	}
	if req == nil {
		return nil, ParamError{Param: "req"}
	}

	var resp transactionalContentEnvelope
	if err := c.doTransactionalRequest(ctx, "PUT", formatPath("/v1/transactional/%d/language/%s", transactionalID, language), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Content, nil
}

// transactionalContentEnvelope is the wire shape of the single-variant
// content calls: {"content": {...}}. The API reference shows some of these
// answers as a one-item array, so that is accepted too.
type transactionalContentEnvelope struct {
	Content TransactionalContent
}

func (e *transactionalContentEnvelope) UnmarshalJSON(b []byte) error {
	var raw struct {
		Content json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	content := bytes.TrimSpace(raw.Content)
	if len(content) > 0 && content[0] == '[' {
		var list []TransactionalContent
		if err := json.Unmarshal(content, &list); err != nil {
			return err
		}
		if len(list) > 0 {
			e.Content = list[0]
		}
		return nil
	}
	if len(content) == 0 || bytes.Equal(content, []byte("null")) {
		return nil
	}
	return json.Unmarshal(content, &e.Content)
}

// doTransactionalRequest sends a request for the transactional message calls
// and decodes a 200 answer into out. Any other status is a *CustomerIOError.
func (c *APIClient) doTransactionalRequest(ctx context.Context, verb, requestPath string, payload, out any) error {
	body, statusCode, err := c.doRequest(ctx, verb, requestPath, payload)
	if err != nil {
		return err
	}

	if statusCode != http.StatusOK {
		return &CustomerIOError{
			status: statusCode,
			url:    c.URL + requestPath,
			body:   body,
		}
	}

	return json.Unmarshal(body, out)
}
