package customerio

import (
	"context"
	"net/url"
	"strconv"
)

// CustomerIdentifiers holds a person's identifiers. ID and Email are nil
// when the person doesn't have them, except in GetCustomersByEmail results:
// there the API returns id as a plain string, so a person without an ID has
// an ID that points to an empty string, not nil.
type CustomerIdentifiers struct {
	// ID is the person's ID. It is nil when the person has no ID, except in
	// GetCustomersByEmail results, where it points to an empty string.
	ID *string `json:"id"`
	// Email is the person's email address.
	Email *string `json:"email"`
	// CioID is the identifier Customer.io assigns to every person.
	CioID string `json:"cio_id"`
}

// Customer is a person's profile, returned by GetCustomerAttributes and
// GetCustomersAttributes.
type Customer struct {
	// ID is the person's ID; empty when the person has no ID.
	ID string `json:"id"`
	// Identifiers holds the person's id, email and cio_id.
	Identifiers *CustomerIdentifiers `json:"identifiers,omitempty"`
	// Attributes holds the person's attributes. The API returns every
	// attribute value as a string.
	Attributes map[string]string `json:"attributes"`
	// Timestamps maps each attribute name to when it was set, as a unix
	// timestamp in seconds.
	Timestamps map[string]int64 `json:"timestamps"`
	// Unsubscribed is true when the person is unsubscribed from all
	// messages.
	Unsubscribed bool `json:"unsubscribed"`
	// Devices lists the person's devices. Each holds the device's id,
	// platform, last_used and attributes, and token_type for an FCM device.
	Devices []map[string]any `json:"devices"`
}

// CustomerLookupOptions sets the identifier kind for GetCustomerAttributes,
// GetCustomerSegments and GetCustomersAttributes. The zero value uses the
// API's default.
type CustomerLookupOptions struct {
	// IDType is the kind of identifier the customer IDs are. The API
	// defaults to IdentifierTypeID.
	IDType IdentifierType
}

func (o CustomerLookupOptions) values() url.Values {
	q := url.Values{}
	setIDType(q, o.IDType)
	return q
}

// CustomerActivity is one thing a person did, or that happened to them, such
// as an event, a page view, an attribute change or a message.
type CustomerActivity struct {
	// ID identifies the activity.
	ID string `json:"id"`
	// CustomerID is the person's ID; nil when the person has no ID.
	CustomerID *string `json:"customer_id"`
	// CustomerIdentifiers holds the person's id, email and cio_id.
	CustomerIdentifiers *CustomerIdentifiers `json:"customer_identifiers,omitempty"`
	// Type is the kind of activity, such as "event", "page",
	// "attribute_change" or "sent_email".
	Type string `json:"type"`
	// Timestamp is when the activity happened, as a unix timestamp in
	// seconds.
	Timestamp int64 `json:"timestamp"`
	// Data holds the activity's details; its keys depend on Type.
	Data map[string]any `json:"data"`
	// Name is the event or screen name, or for a "consent" activity the
	// consent action. Empty for other types.
	Name string `json:"name,omitempty"`
	// URL is the page address, for a "page" activity.
	URL string `json:"url,omitempty"`
	// DeliveryID and DeliveryType identify the message, for a message
	// activity.
	DeliveryID   string `json:"delivery_id,omitempty"`
	DeliveryType string `json:"delivery_type,omitempty"`
	// DeletedCustomerID is the ID the person had before they were deleted,
	// for an activity of a deleted person; CustomerID is nil then. The API
	// returns these activities only when CustomerActivitiesOptions.Deleted is
	// set. Empty otherwise.
	DeletedCustomerID string `json:"deleted_customer_id,omitempty"`
	// OriginalProfileID is the cio_id of the profile the activity happened
	// on, when that profile was later merged into this person. Empty
	// otherwise.
	OriginalProfileID string `json:"original_profile_id,omitempty"`
}

// CustomerActivityPage is one page of a person's activities.
type CustomerActivityPage struct {
	// Activities holds the activities on this page, newest first.
	Activities []CustomerActivity `json:"activities"`
	// Next is the Start value for the next page; empty on the last page.
	Next string `json:"next"`
}

// CustomerActivitiesOptions filters and pages GetCustomerActivities. The zero
// value returns the newest activities with the API's defaults.
type CustomerActivitiesOptions struct {
	// IDType is the kind of identifier customerID is. The API defaults to
	// IdentifierTypeID.
	IDType IdentifierType
	// Start is the Next value of the previous page.
	Start string
	// Limit is the most activities to return on a page. The API defaults to
	// 10 and allows at most 100.
	Limit int
	// Type returns only activities of this type, such as "event", "page",
	// "attribute_change" or "sent_email".
	Type string
	// Name returns only activities with this name, such as an event name.
	// The API needs Type to be "event", "attribute_change",
	// "profile_create", "profile_delete" or "consent" with it.
	Name string
	// Deleted also returns the activities of deleted people when true. It is
	// sent only when true.
	Deleted bool
}

func (o CustomerActivitiesOptions) values() url.Values {
	q := url.Values{}
	setIDType(q, o.IDType)
	setPage(q, o.Start, o.Limit)
	if o.Type != "" {
		q.Set("type", o.Type)
	}
	if o.Name != "" {
		q.Set("name", o.Name)
	}
	if o.Deleted {
		q.Set("deleted", "true")
	}
	return q
}

// CustomerMessagesOptions filters and pages GetCustomerMessages. The zero
// value returns the first page with the API's defaults.
type CustomerMessagesOptions struct {
	// IDType is the kind of identifier customerID is. The API defaults to
	// IdentifierTypeID.
	IDType IdentifierType
	// Start is the Next value of the previous page.
	Start string
	// Limit is the most deliveries to return on a page. The API defaults to
	// 50 and allows at most 1000.
	Limit int
	// StartTS and EndTS limit the deliveries to those created in this range,
	// as unix timestamps in seconds. Without them the API returns the last 6
	// months.
	StartTS int64
	EndTS   int64
}

func (o CustomerMessagesOptions) values() url.Values {
	q := url.Values{}
	setIDType(q, o.IDType)
	setPage(q, o.Start, o.Limit)
	if o.StartTS != 0 {
		q.Set("start_ts", strconv.FormatInt(o.StartTS, 10))
	}
	if o.EndTS != 0 {
		q.Set("end_ts", strconv.FormatInt(o.EndTS, 10))
	}
	return q
}

// ObjectIdentifiers holds an object's identifiers.
type ObjectIdentifiers struct {
	// ObjectID is the object's ID.
	ObjectID string `json:"object_id"`
	// CioObjectID is the identifier Customer.io assigns to every object.
	CioObjectID string `json:"cio_object_id"`
}

// CustomerRelationship is an object a person is related to.
type CustomerRelationship struct {
	// ObjectTypeID identifies the object's type. The API sends it as a
	// string; ObjectTypeID holds it as a number.
	ObjectTypeID int `json:"object_type_id,string"`
	// ObjectTypeDisabled is true when the object's type is disabled in the
	// workspace.
	ObjectTypeDisabled bool `json:"object_type_disabled,omitempty"`
	// Identifiers holds the object's object_id and cio_object_id.
	Identifiers ObjectIdentifiers `json:"identifiers"`
	// Attributes holds the attributes of the relationship. The API returns
	// every value as a string.
	Attributes map[string]string `json:"attributes"`
	// Timestamps maps each attribute name to when it was set, as a unix
	// timestamp in seconds.
	Timestamps map[string]int64 `json:"timestamps"`
}

// CustomerRelationshipPage is one page of a person's relationships.
type CustomerRelationshipPage struct {
	// Relationships holds the relationships on this page.
	Relationships []CustomerRelationship `json:"cio_relationships"`
	// Next is the Start value for the next page; empty on the last page.
	Next string `json:"next"`
}

// CustomerRelationshipsOptions pages GetCustomerRelationships. The zero value
// returns the first page with the API's defaults.
type CustomerRelationshipsOptions struct {
	// IDType is the kind of identifier customerID is. The API defaults to
	// IdentifierTypeID.
	IDType IdentifierType
	// Start is the Next value of the previous page.
	Start string
	// Limit is the most relationships to return on a page. The API defaults
	// to 50 and allows at most 1000.
	Limit int
}

func (o CustomerRelationshipsOptions) values() url.Values {
	q := url.Values{}
	setIDType(q, o.IDType)
	setPage(q, o.Start, o.Limit)
	return q
}

// CustomerSegment is a segment a person belongs to.
type CustomerSegment struct {
	// ID identifies the segment.
	ID int `json:"id"`
	// Name is the name of the segment.
	Name string `json:"name"`
	// Description is the segment's description.
	Description string `json:"description"`
}

// CustomerSubscriptionPreferences is a person's subscription preferences, as
// their subscription center shows them.
type CustomerSubscriptionPreferences struct {
	// ID is the person's ID; empty when the person has no ID.
	ID string `json:"id"`
	// Identifiers holds the person's id, email and cio_id.
	Identifiers *CustomerIdentifiers `json:"identifiers,omitempty"`
	// Topics lists every subscription topic and whether the person is
	// subscribed to it.
	Topics []SubscriptionTopicPreference `json:"topics"`
	// Channels lists the channels on the subscription center and whether
	// the person is subscribed to each.
	Channels []SubscriptionChannelPreference `json:"channels"`
	// Unsubscribed is true when the person is unsubscribed from all
	// messages, whatever their topic preferences.
	Unsubscribed bool `json:"unsubscribed"`
	// Header is the header of the subscription preferences page.
	Header SubscriptionPreferencesHeader `json:"header"`
}

// SubscriptionTopicPreference is one subscription topic and whether a person
// is subscribed to it.
type SubscriptionTopicPreference struct {
	// ID identifies the topic.
	ID int `json:"id"`
	// Subscribed is true when the person is subscribed to the topic.
	Subscribed bool `json:"subscribed"`
	// Name is the topic's name.
	Name string `json:"name"`
	// Description is the topic's description, if any.
	Description string `json:"description"`
}

// SubscriptionChannelPreference is one channel on a subscription center and
// whether a person is subscribed to it.
type SubscriptionChannelPreference struct {
	// Channel is the kind of channel, such as "email", "push" or "web_push".
	Channel string `json:"channel"`
	// Subscribed is true when the person is subscribed to the channel.
	Subscribed bool `json:"subscribed"`
	// Name is the channel's name.
	Name string `json:"name"`
	// Description is the channel's description, if any.
	Description string `json:"description"`
}

// SubscriptionPreferencesHeader is the header of a subscription preferences
// page.
type SubscriptionPreferencesHeader struct {
	// Title is the page's header.
	Title string `json:"title"`
	// Subtitle is the line beneath the header.
	Subtitle string `json:"subtitle"`
}

// CustomerSubscriptionPreferencesOptions sets the identifier kind and the
// language for GetCustomerSubscriptionPreferences. The zero value uses the
// API's defaults.
type CustomerSubscriptionPreferencesOptions struct {
	// IDType is the kind of identifier customerID is. The API defaults to
	// IdentifierTypeID.
	IDType IdentifierType
	// Language is a language tag, such as "fr", to translate the topic names
	// and the header into. Without it the API uses the subscription center's
	// default language.
	Language string
}

func (o CustomerSubscriptionPreferencesOptions) values() url.Values {
	q := url.Values{}
	setIDType(q, o.IDType)
	if o.Language != "" {
		q.Set("language", o.Language)
	}
	return q
}

// CustomerOptout is a sender a person has opted out of on one channel.
type CustomerOptout struct {
	// From is the sender: for SMS a phone number, an alphanumeric sender ID
	// or a messaging-service SID; for WhatsApp a phone number.
	From string `json:"from"`
	// Channel is "sms" or "whatsapp".
	Channel string `json:"channel"`
	// Name is the SMS sender's name, if the sender has one. Empty for
	// WhatsApp.
	Name string `json:"name,omitempty"`
}

// CustomerOptoutUpdate opts a person out of, or back in to, one sender on one
// channel. It is an entry for UpdateCustomerOptouts.
type CustomerOptoutUpdate struct {
	// From is the sender: for SMS a phone number, an alphanumeric sender ID
	// or a messaging-service SID; for WhatsApp a phone number. Required.
	From string `json:"from"`
	// Optout is true to opt the person out of the sender and false to opt
	// them back in.
	Optout bool `json:"optout"`
	// Channel is "sms" or "whatsapp". Left empty, it is not sent and the API
	// uses "sms".
	Channel string `json:"channel,omitempty"`
}

// CustomerSearchPage is one page of people matching a SearchCustomers
// filter.
type CustomerSearchPage struct {
	// Identifiers holds the id, email and cio_id of each person on this
	// page.
	Identifiers []CustomerIdentifiers `json:"identifiers"`
	// IDs holds the id of each person on this page; empty for a person
	// without an id. Prefer Identifiers.
	IDs []string `json:"ids"`
	// Next is the Start value for the next page; empty on the last page.
	Next string `json:"next"`
}

// SearchCustomersOptions pages SearchCustomers. The zero value returns the
// first page with the API's defaults.
type SearchCustomersOptions struct {
	// Start is the Next value of the previous page.
	Start string
	// Limit is the most people to return on a page. The API defaults to 50
	// and allows at most 1000.
	Limit int
}

func (o SearchCustomersOptions) values() url.Values {
	q := url.Values{}
	setPage(q, o.Start, o.Limit)
	return q
}

// GetCustomersByEmail finds the people with an email address by sending a
// GET to /v1/customers. It returns an empty list when nobody matches.
func (c *APIClient) GetCustomersByEmail(ctx context.Context, email string) ([]CustomerIdentifiers, error) {
	if email == "" {
		return nil, ParamError{Param: "email"}
	}

	var resp struct {
		Results []CustomerIdentifiers `json:"results"`
	}
	if err := c.doBroadcastRequest(ctx, withQuery("/v1/customers", url.Values{"email": {email}}), &resp); err != nil {
		return nil, err
	}
	return resp.Results, nil
}

// GetCustomerAttributes reads a person's attributes and devices by sending a
// GET to /v1/customers/{id}/attributes.
func (c *APIClient) GetCustomerAttributes(ctx context.Context, customerID string, opts CustomerLookupOptions) (*Customer, error) {
	if customerID == "" {
		return nil, ParamError{Param: "customerID"}
	}

	var resp struct {
		Customer Customer `json:"customer"`
	}
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/customers/%s/attributes", customerID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp.Customer, nil
}

// GetCustomerActivities lists a person's activities, newest first, one page
// at a time, by sending a GET to /v1/customers/{id}/activities. Pass the
// returned Next as opts.Start to read the next page.
func (c *APIClient) GetCustomerActivities(ctx context.Context, customerID string, opts CustomerActivitiesOptions) (*CustomerActivityPage, error) {
	if customerID == "" {
		return nil, ParamError{Param: "customerID"}
	}

	var resp CustomerActivityPage
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/customers/%s/activities", customerID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetCustomerMessages lists the deliveries sent to a person, one page at a
// time, by sending a GET to /v1/customers/{id}/messages. Pass the returned
// Next as opts.Start to read the next page.
func (c *APIClient) GetCustomerMessages(ctx context.Context, customerID string, opts CustomerMessagesOptions) (*DeliveryPage, error) {
	if customerID == "" {
		return nil, ParamError{Param: "customerID"}
	}

	var resp DeliveryPage
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/customers/%s/messages", customerID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetCustomerRelationships lists the objects a person is related to, one page
// at a time, by sending a GET to /v1/customers/{id}/relationships. Pass the
// returned Next as opts.Start to read the next page.
func (c *APIClient) GetCustomerRelationships(ctx context.Context, customerID string, opts CustomerRelationshipsOptions) (*CustomerRelationshipPage, error) {
	if customerID == "" {
		return nil, ParamError{Param: "customerID"}
	}

	var resp CustomerRelationshipPage
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/customers/%s/relationships", customerID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetCustomerSegments lists the segments a person belongs to by sending a GET
// to /v1/customers/{id}/segments.
func (c *APIClient) GetCustomerSegments(ctx context.Context, customerID string, opts CustomerLookupOptions) ([]CustomerSegment, error) {
	if customerID == "" {
		return nil, ParamError{Param: "customerID"}
	}

	var resp struct {
		Segments []CustomerSegment `json:"segments"`
	}
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/customers/%s/segments", customerID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return resp.Segments, nil
}

// GetCustomerSubscriptionPreferences reads a person's subscription
// preferences by sending a GET to /v1/customers/{id}/subscription_preferences.
func (c *APIClient) GetCustomerSubscriptionPreferences(ctx context.Context, customerID string, opts CustomerSubscriptionPreferencesOptions) (*CustomerSubscriptionPreferences, error) {
	if customerID == "" {
		return nil, ParamError{Param: "customerID"}
	}

	var resp struct {
		Customer CustomerSubscriptionPreferences `json:"customer"`
	}
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/customers/%s/subscription_preferences", customerID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp.Customer, nil
}

// GetCustomerOptouts lists the senders a person has opted out of, on every
// channel, by sending a GET to /v1/customers/{id}/optouts. customerID is the
// person's id or cio_id. It returns an empty list when the person hasn't
// opted out of anything.
func (c *APIClient) GetCustomerOptouts(ctx context.Context, customerID string) ([]CustomerOptout, error) {
	if customerID == "" {
		return nil, ParamError{Param: "customerID"}
	}

	var resp struct {
		Optouts []CustomerOptout `json:"optouts"`
	}
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/customers/%s/optouts", customerID), &resp); err != nil {
		return nil, err
	}
	return resp.Optouts, nil
}

// UpdateCustomerOptouts opts a person out of, or back in to, the given
// senders by sending a PUT to /v1/customers/{id}/optouts. customerID is the
// person's id or cio_id. Each entry sets one sender on one channel; senders
// not listed are left as they are. The API answers with no body and applies
// the change in the background, so GetCustomerOptouts may not show it right
// away. It answers a blank From or an unknown Channel with a 400.
func (c *APIClient) UpdateCustomerOptouts(ctx context.Context, customerID string, optouts []CustomerOptoutUpdate) error {
	if customerID == "" {
		return ParamError{Param: "customerID"}
	}
	if len(optouts) == 0 {
		return ParamError{Param: "optouts"}
	}

	payload := map[string]any{"optouts": optouts}
	return c.sendBroadcastRequest(ctx, "PUT", formatPath("/v1/customers/%s/optouts", customerID), payload, nil)
}

// SearchCustomers finds the people matching a filter, one page at a time, by
// sending a POST to /v1/customers. The filter is the JSON filter object, such
// as {"and": [{"segment": {"id": 4}}, {"attribute": {"field": "plan",
// "operator": "eq", "value": "pro"}}]}. Pass the returned Next as opts.Start
// to read the next page.
func (c *APIClient) SearchCustomers(ctx context.Context, filter map[string]any, opts SearchCustomersOptions) (*CustomerSearchPage, error) {
	if len(filter) == 0 {
		return nil, ParamError{Param: "filter"}
	}

	var resp CustomerSearchPage
	if err := c.sendBroadcastRequest(ctx, "POST", withQuery("/v1/customers", opts.values()), map[string]any{"filter": filter}, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetCustomersAttributes reads the attributes and devices of up to 100 people
// in one request by sending a POST to /v1/customers/attributes. People that
// don't exist are left out of the result, and the API ignores IDs past the
// first 100.
func (c *APIClient) GetCustomersAttributes(ctx context.Context, customerIDs []string, opts CustomerLookupOptions) ([]Customer, error) {
	if len(customerIDs) == 0 {
		return nil, ParamError{Param: "customerIDs"}
	}

	var resp struct {
		Customers []Customer `json:"customers"`
	}
	if err := c.sendBroadcastRequest(ctx, "POST", withQuery("/v1/customers/attributes", opts.values()), map[string]any{"ids": customerIDs}, &resp); err != nil {
		return nil, err
	}
	return resp.Customers, nil
}

// setIDType sets the id_type query parameter when t is set.
func setIDType(q url.Values, t IdentifierType) {
	if t != "" {
		q.Set("id_type", string(t))
	}
}

// setPage sets the start and limit query parameters when they are set.
func setPage(q url.Values, start string, limit int) {
	if start != "" {
		q.Set("start", start)
	}
	if limit != 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
}
