package customerio

import "context"

// SubscriptionTopic is a subscription topic in the workspace: a kind of
// message people can opt in to or out of on their subscription center. It is
// returned by ListSubscriptionTopics.
type SubscriptionTopic struct {
	// ID identifies the topic. IDs count up from 1.
	ID int `json:"id"`
	// Identifier is the topic's key, in the format "topic_<id>".
	Identifier string `json:"identifier"`
	// Name is the name of the topic.
	Name string `json:"name"`
	// Description is the description given to the topic, if any.
	Description string `json:"description"`
	// SubscribedByDefault is true when people are opted in to the topic by
	// default, and false when they are opted out until they opt in.
	SubscribedByDefault bool `json:"subscribed_by_default"`
}

// SubscriptionChannel is a delivery channel (email, SMS, push and so on) that
// people can subscribe to or unsubscribe from on their subscription center.
// It is returned by ListSubscriptionChannels.
type SubscriptionChannel struct {
	// ID identifies the channel.
	ID int `json:"id"`
	// Type is the kind of channel, such as "email", "twilio" (SMS), "push",
	// "web_push" (web browsers), "in_app", "inbox" or "whatsapp".
	Type string `json:"type"`
	// Name is the display name of the channel.
	Name string `json:"name"`
	// Description is the description of the channel, if any.
	Description string `json:"description"`
	// SubscribedByDefault is true when people are subscribed to the channel
	// by default, and false when they are unsubscribed until they opt in.
	SubscribedByDefault bool `json:"subscribed_by_default"`
}

// SubscriptionCenterToken is a signed link to a person's standalone
// subscription center page. It is returned by GetSubscriptionCenterToken and
// is valid for 24 hours.
type SubscriptionCenterToken struct {
	// Token is the signed token for the person's subscription center. To use
	// a custom link tracking domain, link to
	// https://<your-tracking-domain>/u/i/<token>, optionally followed by
	// /<language-code>.
	Token string `json:"token"`
	// URL is the full URL of the person's subscription center page, ready to
	// use as a link.
	URL string `json:"url"`
}

// ListSubscriptionTopics lists the subscription topics in the workspace by
// sending a GET to /v1/subscription_topics. It returns an empty list when the
// workspace has no topics.
func (c *APIClient) ListSubscriptionTopics(ctx context.Context) ([]SubscriptionTopic, error) {
	var resp struct {
		Topics []SubscriptionTopic `json:"topics"`
	}
	if err := c.doBroadcastRequest(ctx, "/v1/subscription_topics", &resp); err != nil {
		return nil, err
	}
	return resp.Topics, nil
}

// ListSubscriptionChannels lists the channels on the workspace's subscription
// center by sending a GET to /v1/subscription_channels. It returns an empty
// list when the subscription center has no channel options set up.
func (c *APIClient) ListSubscriptionChannels(ctx context.Context) ([]SubscriptionChannel, error) {
	var resp struct {
		Channels []SubscriptionChannel `json:"channels"`
	}
	if err := c.doBroadcastRequest(ctx, "/v1/subscription_channels", &resp); err != nil {
		return nil, err
	}
	return resp.Channels, nil
}

// GetSubscriptionCenterToken creates a signed token and link to a person's
// standalone subscription center page, where they can manage their
// subscription preferences, by sending a GET to
// /v1/subscription_center/{id}/token. customerID is the person's ID (their
// id attribute) or their cio_id, without a "cio_" prefix; an email address
// works only when it is the person's ID. The API answers 400, a
// *CustomerIOError, when customerID matches nobody in the workspace.
func (c *APIClient) GetSubscriptionCenterToken(ctx context.Context, customerID string) (*SubscriptionCenterToken, error) {
	if customerID == "" {
		return nil, ParamError{Param: "customerID"}
	}

	var resp SubscriptionCenterToken
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/subscription_center/%s/token", customerID), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
