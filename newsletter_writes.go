package customerio

import "context"

// NewsletterTestGroup is one A/B test group of a one-time send, returned by
// GetNewsletterTestGroups.
type NewsletterTestGroup struct {
	// ID identifies the test group within the one-time send. It can be 0. Pass
	// it to the NewsletterTestGroup* calls.
	ID int `json:"id"`
	// Name is the name of the test group, such as "A" or "B".
	Name string `json:"name"`
	// Label is the name of the test group's default-language variant.
	Label string `json:"label"`
	// Winner is true when this test group won the A/B test.
	Winner bool `json:"winner"`
	// ContentIDs lists the test group's content variants, one per language.
	ContentIDs []int `json:"content_ids"`
}

// UpdateNewsletterContentRequest holds the changes to make to a content
// variant of a one-time send with UpdateNewsletterContent,
// UpdateNewsletterLanguage or UpdateNewsletterTestGroupLanguage. Only the
// fields you set change; fields left nil are not sent and keep their current
// values. Set only the fields that apply to the one-time send's channel.
type UpdateNewsletterContentRequest struct {
	// Body is the message body, or the webhook payload. For an SMS it can't be
	// empty.
	Body *string `json:"body,omitempty"`
	// Recipient is who the message goes to, such as {{customer.email}} for an
	// email.
	Recipient *string `json:"recipient,omitempty"`

	// Subject is the subject line of an email, or the title of a push.
	Subject *string `json:"subject,omitempty"`
	// FromID identifies the sender, for an email.
	FromID *int `json:"from_id,omitempty"`
	// ReplyToID identifies the reply-to address, for an email.
	ReplyToID *int `json:"reply_to_id,omitempty"`
	// PreheaderText is the preview text shown next to an email's subject line.
	PreheaderText *string `json:"preheader_text,omitempty"`
	// BodyAMP is the AMP version of an email body.
	BodyAMP *string `json:"body_amp,omitempty"`
	// BodyPlain is the plain-text version of an email body.
	BodyPlain *string `json:"body_plain,omitempty"`

	// ImageURL is the image that makes an SMS an MMS. For an SMS linked to
	// Design Studio, send it together with Body; an empty string removes the
	// image.
	ImageURL *string `json:"image_url,omitempty"`

	// Headers are the headers of a webhook. An empty list is not sent.
	Headers []BroadcastActionHeader `json:"headers,omitempty"`
}

// CreateNewsletterLanguageRequest describes a translation to add with
// CreateNewsletterLanguage or CreateNewsletterTestGroupLanguage. Set the
// content the one-time send's channel requires, or the API answers 422: an
// email needs Subject and Body; an SMS or a webhook Body; a push Subject or
// Body; an in-app or inbox message BodyJSON. Optional content left nil is
// copied from the default-language variant untranslated.
type CreateNewsletterLanguageRequest struct {
	// Language is the required language tag of the new variant, such as "fr".
	Language string `json:"language"`

	// Subject is the subject line of an email, or the title of a push.
	Subject *string `json:"subject,omitempty"`
	// Body is the message body, or the webhook payload.
	Body *string `json:"body,omitempty"`
	// BodyJSON is the content of an in-app or inbox message, as a JSON string.
	BodyJSON *string `json:"body_json,omitempty"`
	// BodyAMP is the AMP version of an email body.
	BodyAMP *string `json:"body_amp,omitempty"`
	// BodyPlain is the plain-text version of an email body.
	BodyPlain *string `json:"body_plain,omitempty"`
	// PreheaderText is the preview text shown next to an email's subject line.
	PreheaderText *string `json:"preheader_text,omitempty"`
}

// GetNewsletterTestGroups lists the A/B test groups of a one-time send by
// sending a GET to /v1/newsletters/{id}/test_groups.
func (c *APIClient) GetNewsletterTestGroups(ctx context.Context, newsletterID int) ([]NewsletterTestGroup, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}

	var resp struct {
		TestGroups []NewsletterTestGroup `json:"test_groups"`
	}
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/newsletters/%d/test_groups", newsletterID), &resp); err != nil {
		return nil, err
	}
	return resp.TestGroups, nil
}

// GetNewsletterTestGroupLanguage reads the content variant of one A/B test
// group in one language by sending a GET to
// /v1/newsletters/{id}/test_group/{test_group_id}/language/{language}. The
// language, such as "fr", is escaped as one path segment. An empty language
// reads the test group's default-language variant. The API answers 400 when
// the test group has no variant in that language.
func (c *APIClient) GetNewsletterTestGroupLanguage(ctx context.Context, newsletterID, testGroupID int, language string) (*NewsletterContent, error) {
	if err := checkNewsletterTestGroupIDs(newsletterID, testGroupID); err != nil {
		return nil, err
	}

	var resp newsletterContentEnvelope
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/newsletters/%d/test_group/%d/language/%s", newsletterID, testGroupID, language), &resp); err != nil {
		return nil, err
	}
	return &resp.Content, nil
}

// UpdateNewsletterContent changes one content variant of a one-time send by
// sending a PUT to /v1/newsletters/{id}/contents/{content_id}, and returns
// the updated variant. Only the fields set in req change. A one-time send
// that has been sent can't be changed. Content made with the drag-and-drop
// editor, Design Studio emails, and in-app or inbox messages can't be changed
// this way.
func (c *APIClient) UpdateNewsletterContent(ctx context.Context, newsletterID, contentID int, req *UpdateNewsletterContentRequest) (*NewsletterContent, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}
	if contentID <= 0 {
		return nil, ParamError{Param: "contentID"}
	}
	if req == nil {
		return nil, ParamError{Param: "req"}
	}

	var resp newsletterContentEnvelope
	if err := c.sendBroadcastRequest(ctx, "PUT", formatPath("/v1/newsletters/%d/contents/%d", newsletterID, contentID), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Content, nil
}

// CreateNewsletterLanguage adds a translation to a one-time send by sending a
// POST to /v1/newsletters/{id}/language, and returns the one-time send with
// the new variant in ContentIDs. See CreateNewsletterLanguageRequest for the
// content to send. A one-time send that has been sent can't be changed. For
// a one-time send with A/B tests, use CreateNewsletterTestGroupLanguage.
func (c *APIClient) CreateNewsletterLanguage(ctx context.Context, newsletterID int, req *CreateNewsletterLanguageRequest) (*Newsletter, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}
	if err := checkCreateNewsletterLanguageRequest(req); err != nil {
		return nil, err
	}

	var resp newsletterEnvelope
	if err := c.sendBroadcastRequest(ctx, "POST", formatPath("/v1/newsletters/%d/language", newsletterID), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Newsletter, nil
}

// UpdateNewsletterLanguage changes the content variant of a one-time send in
// one language by sending a PUT to /v1/newsletters/{id}/language/{language},
// and returns the updated variant. The language, such as "fr", is escaped as
// one path segment; an empty language updates the default-language variant.
// Only the fields set in req change. For a one-time send with A/B tests, use
// UpdateNewsletterTestGroupLanguage.
func (c *APIClient) UpdateNewsletterLanguage(ctx context.Context, newsletterID int, language string, req *UpdateNewsletterContentRequest) (*NewsletterContent, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}
	if req == nil {
		return nil, ParamError{Param: "req"}
	}

	var resp newsletterContentEnvelope
	if err := c.sendBroadcastRequest(ctx, "PUT", formatPath("/v1/newsletters/%d/language/%s", newsletterID, language), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Content, nil
}

// DeleteNewsletterLanguage removes a translation from a one-time send by
// sending a DELETE to /v1/newsletters/{id}/language/{language}. The API
// answers with no body. The default-language variant can't be removed, so
// language can't be empty; it is escaped as one path segment. A one-time send
// that has been sent can't be changed. For a one-time send with A/B tests,
// use DeleteNewsletterTestGroupLanguage.
func (c *APIClient) DeleteNewsletterLanguage(ctx context.Context, newsletterID int, language string) error {
	if newsletterID <= 0 {
		return ParamError{Param: "newsletterID"}
	}
	if language == "" {
		return ParamError{Param: "language"}
	}

	return c.sendBroadcastRequest(ctx, "DELETE", formatPath("/v1/newsletters/%d/language/%s", newsletterID, language), nil, nil)
}

// CreateNewsletterTestGroup adds an A/B test group to a one-time send by
// sending a POST with no body to /v1/newsletters/{id}/test_groups, and
// returns the one-time send with the new group's variants in ContentIDs. The
// new group starts as a copy of the existing content; find its ID with
// GetNewsletterTestGroups. A one-time send that has been sent can't be
// changed.
func (c *APIClient) CreateNewsletterTestGroup(ctx context.Context, newsletterID int) (*Newsletter, error) {
	if newsletterID <= 0 {
		return nil, ParamError{Param: "newsletterID"}
	}

	var resp newsletterEnvelope
	if err := c.sendBroadcastRequest(ctx, "POST", formatPath("/v1/newsletters/%d/test_groups", newsletterID), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Newsletter, nil
}

// CreateNewsletterTestGroupLanguage adds a translation to one A/B test group
// of a one-time send by sending a POST to
// /v1/newsletters/{id}/test_group/{test_group_id}/language, and returns the
// one-time send with the new variant in ContentIDs. It takes the same
// request as CreateNewsletterLanguage.
func (c *APIClient) CreateNewsletterTestGroupLanguage(ctx context.Context, newsletterID, testGroupID int, req *CreateNewsletterLanguageRequest) (*Newsletter, error) {
	if err := checkNewsletterTestGroupIDs(newsletterID, testGroupID); err != nil {
		return nil, err
	}
	if err := checkCreateNewsletterLanguageRequest(req); err != nil {
		return nil, err
	}

	var resp newsletterEnvelope
	if err := c.sendBroadcastRequest(ctx, "POST", formatPath("/v1/newsletters/%d/test_group/%d/language", newsletterID, testGroupID), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Newsletter, nil
}

// UpdateNewsletterTestGroupLanguage changes the content variant of one A/B
// test group in one language by sending a PUT to
// /v1/newsletters/{id}/test_group/{test_group_id}/language/{language}, and
// returns the updated variant. The language is escaped as one path segment;
// an empty language updates the test group's default-language variant. Only
// the fields set in req change.
func (c *APIClient) UpdateNewsletterTestGroupLanguage(ctx context.Context, newsletterID, testGroupID int, language string, req *UpdateNewsletterContentRequest) (*NewsletterContent, error) {
	if err := checkNewsletterTestGroupIDs(newsletterID, testGroupID); err != nil {
		return nil, err
	}
	if req == nil {
		return nil, ParamError{Param: "req"}
	}

	var resp newsletterContentEnvelope
	if err := c.sendBroadcastRequest(ctx, "PUT", formatPath("/v1/newsletters/%d/test_group/%d/language/%s", newsletterID, testGroupID, language), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Content, nil
}

// DeleteNewsletterTestGroupLanguage removes a translation from one A/B test
// group of a one-time send by sending a DELETE to
// /v1/newsletters/{id}/test_group/{test_group_id}/language/{language}. The
// API answers with no body. The default-language variant can't be removed, so
// language can't be empty; it is escaped as one path segment.
func (c *APIClient) DeleteNewsletterTestGroupLanguage(ctx context.Context, newsletterID, testGroupID int, language string) error {
	if err := checkNewsletterTestGroupIDs(newsletterID, testGroupID); err != nil {
		return err
	}
	if language == "" {
		return ParamError{Param: "language"}
	}

	return c.sendBroadcastRequest(ctx, "DELETE", formatPath("/v1/newsletters/%d/test_group/%d/language/%s", newsletterID, testGroupID, language), nil, nil)
}

// newsletterEnvelope is the wire shape of the calls that answer with the
// one-time send.
type newsletterEnvelope struct {
	Newsletter Newsletter `json:"newsletter"`
}

// checkNewsletterTestGroupIDs returns a ParamError for a newsletter ID that
// is not positive or a negative test group ID. A test group ID can be 0.
func checkNewsletterTestGroupIDs(newsletterID, testGroupID int) error {
	if newsletterID <= 0 {
		return ParamError{Param: "newsletterID"}
	}
	if testGroupID < 0 {
		return ParamError{Param: "testGroupID"}
	}
	return nil
}

// checkCreateNewsletterLanguageRequest returns a ParamError for a nil request
// or an empty Language.
func checkCreateNewsletterLanguageRequest(req *CreateNewsletterLanguageRequest) error {
	if req == nil {
		return ParamError{Param: "req"}
	}
	if req.Language == "" {
		return ParamError{Param: "Language"}
	}
	return nil
}
