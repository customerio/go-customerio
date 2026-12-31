package customerio

import (
	"context"
	"net/url"
	"strconv"
)

// Campaign describes a campaign (automation). It is returned by ListCampaigns
// and GetCampaign. Fields that only apply to some kinds of trigger are left
// empty for the others.
type Campaign struct {
	// ID identifies the campaign.
	ID int `json:"id"`
	// DeduplicateID identifies this version of the campaign.
	DeduplicateID string `json:"deduplicate_id"`
	// Name is the name of the campaign.
	Name string `json:"name"`
	// Description is the campaign's description, if one was set.
	Description string `json:"description"`
	// Created and Updated are unix timestamps in seconds.
	Created int64 `json:"created"`
	Updated int64 `json:"updated"`
	// Active is true when the campaign is active and can still send messages.
	Active bool `json:"active"`
	// State is the state of the campaign, such as "running", "draft" or
	// "stopped".
	State string `json:"state"`
	// Actions lists the campaign's message actions by ID and type, the same
	// shape as a broadcast's.
	Actions []BroadcastActionSummary `json:"actions"`
	// FirstStarted is when the campaign was first started, as a unix
	// timestamp in seconds.
	FirstStarted int64 `json:"first_started"`
	// Tags are the campaign's tags.
	Tags []string `json:"tags"`
	// TriggerSegmentIDs lists the segments in the campaign's trigger, for a
	// segment-triggered campaign.
	TriggerSegmentIDs []int `json:"trigger_segment_ids,omitempty"`
	// FilterSegmentIDs lists the segments the campaign's audience is filtered
	// on, if any.
	FilterSegmentIDs []int `json:"filter_segment_ids,omitempty"`

	// EventName is the name of the event that triggers an event-triggered
	// campaign.
	EventName string `json:"event_name,omitempty"`

	// Frequency is how often a date-triggered campaign sends to a person:
	// "once", "monthly" or "yearly".
	Frequency string `json:"frequency,omitempty"`
	// DateAttribute is the profile attribute that holds the date of a
	// date-triggered campaign.
	DateAttribute string `json:"date_attribute,omitempty"`
	// Timezone is the time zone of a date-triggered campaign, such as
	// "America/Chicago".
	Timezone string `json:"timezone,omitempty"`
	// UseCustomerTimezone is true when a date-triggered campaign uses each
	// person's own time zone instead of Timezone.
	UseCustomerTimezone bool `json:"use_customer_timezone,omitempty"`
	// StartHour and StartMinutes are when a date-triggered campaign triggers,
	// on the 24-hour clock.
	StartHour    int `json:"start_hour,omitempty"`
	StartMinutes int `json:"start_minutes,omitempty"`

	// ObjectTypeID is the object type of an object- or relationship-triggered
	// campaign.
	ObjectTypeID int `json:"object_type_id,omitempty"`
	// FilterObjectAttributes and FilterRelationshipAttributes are the object
	// and relationship attribute filters on the campaign's audience, as
	// JSON-encoded strings. They are empty when the audience isn't filtered
	// that way.
	FilterObjectAttributes       string `json:"filter_object_attributes,omitempty"`
	FilterRelationshipAttributes string `json:"filter_relationship_attributes,omitempty"`
	// Audience is who starts a journey in an object- or relationship-triggered
	// campaign. It is nil for other campaigns.
	Audience *CampaignAudience `json:"audience,omitempty"`
	// ObjectAttributeTriggers is the object attribute conditions that trigger
	// an object-triggered campaign, and RelationshipAttributeTriggers the
	// relationship attribute conditions that trigger a relationship-triggered
	// campaign. The API returns each as a JSON-encoded string, like the
	// filters above; they are empty when not set.
	ObjectAttributeTriggers       string `json:"object_attribute_triggers,omitempty"`
	RelationshipAttributeTriggers string `json:"relationship_attribute_triggers,omitempty"`

	// WebhookID identifies the webhook trigger Customer.io generated for a
	// webhook-triggered campaign. The API returns it as a string. It is
	// empty for other campaigns.
	WebhookID string `json:"webhook_id,omitempty"`
}

// CampaignAudience is the Audience of an object- or relationship-triggered
// Campaign. The API returns it as an object whose filters are JSON-encoded
// strings.
type CampaignAudience struct {
	// Type is the audience type: 0 is the person in the relationship
	// (relationship-triggered campaigns only), 1 is every person related to
	// the object, or only those matching the filters below.
	Type int `json:"type"`
	// PersonFilters and RelationshipFilters are the profile and relationship
	// attribute filters on a type 1 audience, as JSON-encoded strings. They
	// are empty when the audience isn't filtered that way.
	PersonFilters       string `json:"person_filters,omitempty"`
	RelationshipFilters string `json:"relationship_filters,omitempty"`
}

// CampaignAction is one message or webhook action of a campaign. It holds the
// fields of every action type; those that don't apply to the action's Type
// are left empty. The API sends the action ID as a string; ID holds it as a
// number, like the actionID parameters.
type CampaignAction struct {
	// ID identifies the action.
	ID int `json:"id,string"`
	// CampaignID identifies the campaign the action belongs to.
	CampaignID int `json:"campaign_id"`
	// ParentActionID identifies the action's parent, such as a randomized
	// split, when it has one.
	ParentActionID *int `json:"parent_action_id,omitempty"`
	// MultiLanguageBranchActionID is set when the action is a language variant
	// of a multi-language message. It is the same for every variant: pass it
	// to GetCampaignActionMetrics for the metrics of all of them.
	MultiLanguageBranchActionID *int `json:"multi_language_branch_action_id,omitempty"`
	// DeduplicateID identifies this version of the action.
	DeduplicateID string `json:"deduplicate_id"`
	// Name is the name of the action.
	Name string `json:"name"`
	// Layout is the layout the action uses, if any.
	Layout string `json:"layout"`
	// Created and Updated are unix timestamps in seconds.
	Created int64 `json:"created"`
	Updated int64 `json:"updated"`
	// Body is the message body, or the webhook payload.
	Body string `json:"body"`
	// Type is the kind of action, such as "email", "twilio" (SMS), "push" or
	// "webhook".
	Type string `json:"type"`
	// Language is the language of this variant; empty for the default variant.
	Language string `json:"language"`
	// SendingState is "automatic", "draft" or "off".
	SendingState string `json:"sending_state"`
	// Recipient is the recipient, often Liquid such as {{customer.email}}.
	Recipient string `json:"recipient"`

	// From is the sender, for an email or an SMS.
	From string `json:"from"`
	// FromID identifies the sender, for an email or an SMS.
	FromID *int `json:"from_id"`
	// ReplyTo is the reply-to address, for an email.
	ReplyTo string `json:"reply_to"`
	// ReplyToID identifies the reply-to address, for an email.
	ReplyToID *int `json:"reply_to_id"`
	// Preprocessor is the CSS preprocessor, for an email.
	Preprocessor string `json:"preprocessor"`
	// Subject is the subject line, for an email.
	Subject string `json:"subject"`
	// CC and BCC are the carbon-copy and blind-copy addresses, for an email.
	CC  string `json:"cc"`
	BCC string `json:"bcc"`
	// FakeBCC is true when BCC addresses get a copy with the recipient in the
	// subject line instead of a true copy.
	FakeBCC bool `json:"fake_bcc"`
	// PreheaderText is the preview text shown next to the subject line.
	PreheaderText string `json:"preheader_text"`
	// BodyAMP is the AMP version of an email body.
	BodyAMP string `json:"body_amp"`
	// Headers holds the headers as a JSON-encoded string, for an email or a
	// webhook.
	Headers string `json:"headers"`

	// ImageURL is the image that makes an SMS an MMS.
	ImageURL string `json:"image_url"`

	// URL is the address a webhook action calls.
	URL string `json:"url"`
	// RequestMethod is the HTTP method a webhook action uses, such as "POST".
	RequestMethod string `json:"request_method"`
}

// CampaignActionPage is one page of campaign actions.
type CampaignActionPage struct {
	// Actions holds the actions on this page.
	Actions []CampaignAction `json:"actions"`
	// Next is the Start value for the next page; empty on the last page.
	Next string `json:"next"`
}

// CampaignMessagesOptions filters and pages GetCampaignMessages. The zero
// value returns the first page of sent messages with the API's defaults.
type CampaignMessagesOptions struct {
	// Start is the Next value of the previous page.
	Start string
	// Limit is the most deliveries to return on a page. The API defaults to
	// 50 and allows at most 1000.
	Limit int
	// Type returns only deliveries on this channel, such as "email", "push"
	// or "in_app".
	Type string
	// Metric returns only deliveries that reached this metric, such as
	// "sent", "delivered", "opened", "clicked" or "bounced".
	Metric string
	// Drafts returns drafts (messages not sent yet) instead of sent
	// messages when true. It is sent only when true.
	Drafts bool
	// StartTS and EndTS limit the deliveries to those created in this range,
	// as unix timestamps in seconds. Without them the API returns the last 6
	// months.
	StartTS int64
	EndTS   int64
	// GetTrackedResponses includes each delivery's tracked responses.
	GetTrackedResponses bool
}

func (o CampaignMessagesOptions) values() url.Values {
	q := url.Values{}
	setPage(q, o.Start, o.Limit)
	if o.Type != "" {
		q.Set("type", o.Type)
	}
	if o.Metric != "" {
		q.Set("metric", o.Metric)
	}
	if o.Drafts {
		q.Set("drafts", "true")
	}
	if o.StartTS != 0 {
		q.Set("start_ts", strconv.FormatInt(o.StartTS, 10))
	}
	if o.EndTS != 0 {
		q.Set("end_ts", strconv.FormatInt(o.EndTS, 10))
	}
	if o.GetTrackedResponses {
		q.Set("get_tracked_responses", "true")
	}
	return q
}

// ListCampaigns lists the campaigns (automations) in the workspace by sending
// a GET to /v1/campaigns.
func (c *APIClient) ListCampaigns(ctx context.Context) ([]Campaign, error) {
	var resp struct {
		Campaigns []Campaign `json:"campaigns"`
	}
	if err := c.doBroadcastRequest(ctx, "/v1/campaigns", &resp); err != nil {
		return nil, err
	}
	return resp.Campaigns, nil
}

// GetCampaign reads one campaign by sending a GET to /v1/campaigns/{id}.
func (c *APIClient) GetCampaign(ctx context.Context, campaignID int) (*Campaign, error) {
	if campaignID <= 0 {
		return nil, ParamError{Param: "campaignID"}
	}

	var resp struct {
		Campaign Campaign `json:"campaign"`
	}
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/campaigns/%d", campaignID), &resp); err != nil {
		return nil, err
	}
	return &resp.Campaign, nil
}

// GetCampaignActions lists the message and webhook actions of a campaign, one
// page at a time, by sending a GET to /v1/campaigns/{id}/actions. Pass the
// returned Next as opts.Start to read the next page. Campaign actions page
// exactly like broadcast actions (Start, Limit up to 100, Sort "asc" or
// "desc"), so opts is a BroadcastActionsOptions.
func (c *APIClient) GetCampaignActions(ctx context.Context, campaignID int, opts BroadcastActionsOptions) (*CampaignActionPage, error) {
	if campaignID <= 0 {
		return nil, ParamError{Param: "campaignID"}
	}

	var resp CampaignActionPage
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/campaigns/%d/actions", campaignID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetCampaignAction reads one action of a campaign by sending a GET to
// /v1/campaigns/{id}/actions/{action_id}.
func (c *APIClient) GetCampaignAction(ctx context.Context, campaignID, actionID int) (*CampaignAction, error) {
	if campaignID <= 0 {
		return nil, ParamError{Param: "campaignID"}
	}
	if actionID <= 0 {
		return nil, ParamError{Param: "actionID"}
	}

	var resp campaignActionEnvelope
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/campaigns/%d/actions/%d", campaignID, actionID), &resp); err != nil {
		return nil, err
	}
	return &resp.Action, nil
}

// GetCampaignActionLanguage reads the language variant of a campaign action
// by sending a GET to /v1/campaigns/{id}/actions/{action_id}/language/{language}.
// The language, such as "fr", is escaped as one path segment.
func (c *APIClient) GetCampaignActionLanguage(ctx context.Context, campaignID, actionID int, language string) (*CampaignAction, error) {
	if campaignID <= 0 {
		return nil, ParamError{Param: "campaignID"}
	}
	if actionID <= 0 {
		return nil, ParamError{Param: "actionID"}
	}
	if language == "" {
		return nil, ParamError{Param: "language"}
	}

	var resp campaignActionEnvelope
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/campaigns/%d/actions/%d/language/%s", campaignID, actionID, language), &resp); err != nil {
		return nil, err
	}
	return &resp.Action, nil
}

// GetCampaignMessages lists the deliveries of a campaign, one page at a time,
// by sending a GET to /v1/campaigns/{id}/messages. Pass the returned Next as
// opts.Start to read the next page.
func (c *APIClient) GetCampaignMessages(ctx context.Context, campaignID int, opts CampaignMessagesOptions) (*DeliveryPage, error) {
	if campaignID <= 0 {
		return nil, ParamError{Param: "campaignID"}
	}

	var resp DeliveryPage
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/campaigns/%d/messages", campaignID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// campaignActionEnvelope is the wire shape of the single-action calls.
type campaignActionEnvelope struct {
	Action CampaignAction `json:"action"`
}
