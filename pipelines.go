package customerio

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// PipelinesURL returns the Pipelines API host for the region:
// https://cdp-eu.customer.io for RegionEU, otherwise https://cdp.customer.io.
// Like APIURL and TrackURL, it has no path; PipelinesClient adds /v1/... to it.
func (r Region) PipelinesURL() string {
	if r == RegionEU {
		return "https://cdp-eu.customer.io"
	}
	return "https://cdp.customer.io"
}

// pipelinesLibraryName is the context.library name PipelinesClient sends.
const pipelinesLibraryName = "go-customerio"

// PipelinesClient sends identify, track, page, screen, group and alias calls to
// the Customer.io Pipelines (Data Pipelines) API, one at a time or batched, see:
// https://docs.customer.io/integrations/api/cdp/
//
// Create one with NewPipelinesClient. Payloads use the Pipelines wire names
// (userId, anonymousId, groupId, previousId, messageId), which are camelCase
// unlike the Track and App APIs.
//
// Every call fills in messageId (a random UUID), timestamp (now) and
// context.library when the payload leaves them unset; values in the payload
// always win. Every call returns a *CustomerIOError when the API answers with a
// non-2xx status.
type PipelinesClient struct {
	key            string
	bearer         bool
	url            string
	userAgent      string
	client         HTTPClient
	strict         bool
	defaultContext *PipelinesContext
}

// NewPipelinesClient prepares a client for the Pipelines API from a secret
// (sk_…) API key, sent as a Bearer token, or from a legacy Data Pipelines
// source write key, sent with HTTP Basic auth as the username with a blank
// password. A secret key made without a source is refused by the Pipelines
// API until a source is attached to it.
//
// For pk_us_, sk_us_, pk_eu_ and sk_eu_ keys the region comes from the key,
// and WithRegion, if given, must match it. A write key uses RegionUS unless
// WithRegion says otherwise.
//
// It accepts WithRegion, WithURL, WithHTTPClient and WithUserAgent, plus
// WithPipelinesStrictMode and WithPipelinesDefaultContext. WithURL replaces the
// region's host (requests go to its /v1/... paths) and, with an API key, must
// start with https:// since the key goes out with every request.
//
// NewPipelinesClient returns an error if the key is empty, WithRegion
// contradicts the key's region, or WithURL is not an https:// URL with an API
// key.
func NewPipelinesClient(key string, opts ...Option) (*PipelinesClient, error) {
	// Keys read from secret files often end in a newline, which would hide the prefix.
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, errors.New("customerio: key is required")
	}

	_, keyRegion, prefixed := parseKey(key)
	region := RegionUS
	if prefixed {
		region = keyRegion
	}

	c := &PipelinesClient{
		key:       key,
		bearer:    prefixed,
		client:    newDefaultHTTPClient(),
		userAgent: DefaultUserAgent,
	}

	var url string
	for _, opt := range opts {
		switch o := opt.(type) {
		case option:
			if o.url != "" {
				if prefixed {
					if err := requireHTTPS(o.url); err != nil {
						return nil, err
					}
				}
				url = o.url
			}
			if o.region != "" {
				// A prefixed key belongs to one region, so the other one can only fail.
				if prefixed && o.region != keyRegion {
					return nil, fmt.Errorf("customerio: region %s does not match the %s region of this key", o.region, keyRegion)
				}
				region = o.region
			}
			// WithHTTPClient and WithUserAgent set these on the App API client;
			// read them back from a scratch one.
			scratch := &APIClient{Client: c.client, UserAgent: c.userAgent}
			o.applyAPI(scratch)
			c.client, c.userAgent = scratch.Client, scratch.UserAgent
		case pipelinesOption:
			o.apply(c)
		}
	}

	c.url = region.PipelinesURL()
	if url != "" {
		c.url = strings.TrimRight(url, "/")
	}
	return c, nil
}

// pipelinesOption is an Option that only NewPipelinesClient reads; the App
// API and Track clients ignore it.
type pipelinesOption struct {
	apply func(*PipelinesClient)
}

func (pipelinesOption) applyAPI(*APIClient)    {}
func (pipelinesOption) applyTrack(*CustomerIO) {}

// WithPipelinesStrictMode makes a PipelinesClient send X-Strict-Mode: 1 on
// every request, so the Pipelines API validates each call and answers with an
// error status instead of accepting and dropping a bad one. Only
// NewPipelinesClient reads it.
func WithPipelinesStrictMode() Option {
	return pipelinesOption{apply: func(c *PipelinesClient) {
		c.strict = true
	}}
}

// WithPipelinesDefaultContext sets context values a PipelinesClient merges
// under every call's Context, for things like IP or Locale that stay the same
// for the client. A field set in the call's Context wins over the same field
// here. Library is always the client's own unless the call sets it. Only
// NewPipelinesClient reads it.
func WithPipelinesDefaultContext(ctx *PipelinesContext) Option {
	var copied *PipelinesContext
	if ctx != nil {
		v := *ctx
		copied = &v
	}
	return pipelinesOption{apply: func(c *PipelinesClient) {
		c.defaultContext = copied
	}}
}

// PipelinesContext is the server-side part of a Pipelines call's context
// object. Every field is optional.
type PipelinesContext struct {
	// Active reports whether the call comes from an active user.
	Active *bool `json:"active,omitempty"`
	// Campaign holds the UTM parameters that brought the person in.
	Campaign *PipelinesCampaign `json:"campaign,omitempty"`
	// IP is the person's IP address.
	IP string `json:"ip,omitempty"`
	// Library names the library that made the call. PipelinesClient fills it
	// with this package's name and version unless the call sets it.
	Library *PipelinesLibrary `json:"library,omitempty"`
	// Locale is the person's locale, like en-US.
	Locale string `json:"locale,omitempty"`
	// Location is where the person is.
	Location *PipelinesLocation `json:"location,omitempty"`
	// Page describes the web page the call came from.
	Page *PipelinesPage `json:"page,omitempty"`
	// Referrer describes where the person came from.
	Referrer *PipelinesReferrer `json:"referrer,omitempty"`
	// Timezone is the person's time zone, like Europe/Amsterdam.
	Timezone string `json:"timezone,omitempty"`
	// GroupID is a group the call relates to.
	GroupID string `json:"groupId,omitempty"`
	// Traits are traits of the person to send with a call that isn't an identify.
	Traits map[string]any `json:"traits,omitempty"`
	// UserAgent is the user agent of the device the call came from.
	UserAgent string `json:"userAgent,omitempty"`
	// UserAgentData is the client hints of the device the call came from.
	UserAgentData map[string]any `json:"userAgentData,omitempty"`
}

// PipelinesCampaign holds the UTM parameters of a call's context.
type PipelinesCampaign struct {
	// Name is utm_campaign.
	Name string `json:"name,omitempty"`
	// Source is utm_source.
	Source string `json:"source,omitempty"`
	// Medium is utm_medium.
	Medium string `json:"medium,omitempty"`
	// Term is utm_term.
	Term string `json:"term,omitempty"`
	// Content is utm_content.
	Content string `json:"content,omitempty"`
}

// PipelinesLibrary names the library that made a call.
type PipelinesLibrary struct {
	// Name is the library's name.
	Name string `json:"name"`
	// Version is the library's version.
	Version string `json:"version"`
}

// PipelinesLocation is where the person is.
type PipelinesLocation struct {
	// City is the city name.
	City string `json:"city,omitempty"`
	// Country is the country name.
	Country string `json:"country,omitempty"`
	// Latitude is the latitude in degrees.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude is the longitude in degrees.
	Longitude *float64 `json:"longitude,omitempty"`
	// Region is the region or state.
	Region string `json:"region,omitempty"`
	// Speed is the speed of the device.
	Speed *float64 `json:"speed,omitempty"`
}

// PipelinesPage describes the web page a call came from.
type PipelinesPage struct {
	// Hash is the URL fragment.
	Hash string `json:"hash,omitempty"`
	// Path is the URL path.
	Path string `json:"path,omitempty"`
	// Referrer is the previous page's URL.
	Referrer string `json:"referrer,omitempty"`
	// Search is the URL query string.
	Search string `json:"search,omitempty"`
	// Title is the page title.
	Title string `json:"title,omitempty"`
	// URL is the full page URL.
	URL string `json:"url,omitempty"`
}

// PipelinesReferrer describes where the person came from.
type PipelinesReferrer struct {
	// Type is the kind of referrer.
	Type string `json:"type,omitempty"`
	// Name is the referrer's name.
	Name string `json:"name,omitempty"`
	// URL is the referrer's URL.
	URL string `json:"url,omitempty"`
	// Link is the referrer's link.
	Link string `json:"link,omitempty"`
}

// PipelinesCommon holds the fields every Pipelines payload shares. Embed it to
// set them; PipelinesClient fills MessageID, Timestamp and Context.Library
// when they're unset (Timestamp only when OriginalTimestamp is unset too).
// SentAt and OriginalTimestamp are never filled.
type PipelinesCommon struct {
	// MessageID identifies the call, for deduplication. A random UUID when unset.
	MessageID string `json:"messageId,omitempty"`
	// Timestamp is when the call happened, sent as ISO-8601. Now when unset,
	// unless OriginalTimestamp is set, in which case no timestamp is sent;
	// set it to backfill past calls.
	Timestamp time.Time `json:"timestamp"`
	// SentAt is when the call was sent, as ISO-8601. Not sent when nil. It
	// must be the real send time: the stored time of the call shifts by any
	// difference between SentAt and when the call is received.
	SentAt *time.Time `json:"sentAt,omitempty"`
	// OriginalTimestamp is when the call was invoked on the client, as
	// ISO-8601. Not sent when nil. It is used when no Timestamp is sent, so
	// setting it without Timestamp stops PipelinesClient filling Timestamp in;
	// a Timestamp you set still wins. In general, set Timestamp rather than
	// OriginalTimestamp to backfill past calls.
	OriginalTimestamp *time.Time `json:"originalTimestamp,omitempty"`
	// Context carries information about the call's circumstances.
	Context *PipelinesContext `json:"context,omitempty"`
	// Integrations turns destinations on or off for the call, by name.
	Integrations map[string]bool `json:"integrations,omitempty"`
}

// IdentifyPayload is the payload of PipelinesClient.Identify. UserID or
// AnonymousID is required.
type IdentifyPayload struct {
	// UserID is the person's ID in your system.
	UserID string `json:"userId,omitempty"`
	// AnonymousID identifies a person you don't know yet.
	AnonymousID string `json:"anonymousId,omitempty"`
	// Traits are the person's attributes.
	Traits map[string]any `json:"traits,omitempty"`
	PipelinesCommon
}

// TrackPayload is the payload of PipelinesClient.Track. Event is required,
// and so is one of UserID, AnonymousID or GroupID.
type TrackPayload struct {
	// UserID is the person's ID in your system.
	UserID string `json:"userId,omitempty"`
	// AnonymousID identifies a person you don't know yet.
	AnonymousID string `json:"anonymousId,omitempty"`
	// GroupID is the ID of a group, like an account or organization, the
	// event relates to. It can stand in for UserID and AnonymousID. It is
	// sent at the top level, apart from Context.GroupID.
	GroupID string `json:"groupId,omitempty"`
	// Event is the event's name.
	Event string `json:"event"`
	// Properties are the event's attributes.
	Properties map[string]any `json:"properties,omitempty"`
	PipelinesCommon
}

// PagePayload is the payload of PipelinesClient.Page. UserID or AnonymousID is
// required.
type PagePayload struct {
	// UserID is the person's ID in your system.
	UserID string `json:"userId,omitempty"`
	// AnonymousID identifies a person you don't know yet.
	AnonymousID string `json:"anonymousId,omitempty"`
	// Name is the page's name.
	Name string `json:"name,omitempty"`
	// Category is the page's category.
	Category string `json:"category,omitempty"`
	// Properties are the page view's attributes.
	Properties map[string]any `json:"properties,omitempty"`
	PipelinesCommon
}

// ScreenPayload is the payload of PipelinesClient.Screen. UserID or
// AnonymousID is required.
type ScreenPayload struct {
	// UserID is the person's ID in your system.
	UserID string `json:"userId,omitempty"`
	// AnonymousID identifies a person you don't know yet.
	AnonymousID string `json:"anonymousId,omitempty"`
	// Name is the screen's name.
	Name string `json:"name,omitempty"`
	// Category is the screen's category.
	Category string `json:"category,omitempty"`
	// Properties are the screen view's attributes.
	Properties map[string]any `json:"properties,omitempty"`
	PipelinesCommon
}

// GroupPayload is the payload of PipelinesClient.Group. GroupID is required.
// Set UserID or AnonymousID as well to associate a person with the group.
type GroupPayload struct {
	// UserID is the person's ID in your system.
	UserID string `json:"userId,omitempty"`
	// AnonymousID identifies a person you don't know yet.
	AnonymousID string `json:"anonymousId,omitempty"`
	// GroupID is the group's ID, like an account or organization.
	GroupID string `json:"groupId"`
	// Traits are the group's attributes.
	Traits map[string]any `json:"traits,omitempty"`
	PipelinesCommon
}

// AliasPayload is the payload of PipelinesClient.Alias. PreviousID is
// required, and so is UserID or AnonymousID.
type AliasPayload struct {
	// UserID is the person's ID in your system.
	UserID string `json:"userId,omitempty"`
	// AnonymousID identifies a person you don't know yet. It can stand in
	// for UserID.
	AnonymousID string `json:"anonymousId,omitempty"`
	// PreviousID is the ID to merge into UserID or AnonymousID.
	PreviousID string `json:"previousId"`
	PipelinesCommon
}

// PipelinesBatchItem is one call in a PipelinesClient.Batch request: an
// *IdentifyPayload, *TrackPayload, *PagePayload, *ScreenPayload,
// *GroupPayload or *AliasPayload.
type PipelinesBatchItem interface {
	pipelinesBatchEntry(c *PipelinesClient) (any, error)
}

// Identify adds or updates a person and their traits by sending a POST to
// /v1/identify. It returns a ParamError, without sending anything, when the
// payload is nil or has neither UserID nor AnonymousID.
func (c *PipelinesClient) Identify(ctx context.Context, payload *IdentifyPayload) error {
	if payload == nil {
		return ParamError{Param: "payload"}
	}
	if err := payload.validate(); err != nil {
		return err
	}
	p := *payload
	p.PipelinesCommon = c.envelope(p.PipelinesCommon)
	return c.post(ctx, "/v1/identify", p.wire(""))
}

// Track records an event for a person or a group by sending a POST to
// /v1/track. It returns a ParamError, without sending anything, when the
// payload is nil, has none of UserID, AnonymousID and GroupID, or has no
// Event.
func (c *PipelinesClient) Track(ctx context.Context, payload *TrackPayload) error {
	if payload == nil {
		return ParamError{Param: "payload"}
	}
	if err := payload.validate(); err != nil {
		return err
	}
	p := *payload
	p.PipelinesCommon = c.envelope(p.PipelinesCommon)
	return c.post(ctx, "/v1/track", p.wire(""))
}

// Page records a web page view for a person by sending a POST to /v1/page. It
// returns a ParamError, without sending anything, when the payload is nil or
// has neither UserID nor AnonymousID.
func (c *PipelinesClient) Page(ctx context.Context, payload *PagePayload) error {
	if payload == nil {
		return ParamError{Param: "payload"}
	}
	if err := payload.validate(); err != nil {
		return err
	}
	p := *payload
	p.PipelinesCommon = c.envelope(p.PipelinesCommon)
	return c.post(ctx, "/v1/page", p.wire(""))
}

// Screen records a mobile screen view for a person by sending a POST to
// /v1/screen. It returns a ParamError, without sending anything, when the
// payload is nil or has neither UserID nor AnonymousID.
func (c *PipelinesClient) Screen(ctx context.Context, payload *ScreenPayload) error {
	if payload == nil {
		return ParamError{Param: "payload"}
	}
	if err := payload.validate(); err != nil {
		return err
	}
	p := *payload
	p.PipelinesCommon = c.envelope(p.PipelinesCommon)
	return c.post(ctx, "/v1/screen", p.wire(""))
}

// Group creates or updates a group, like an account or organization, and
// associates the person in UserID or AnonymousID with it when one is set, by
// sending a POST to /v1/group. It returns a ParamError, without sending
// anything, when the payload is nil or has no GroupID.
func (c *PipelinesClient) Group(ctx context.Context, payload *GroupPayload) error {
	if payload == nil {
		return ParamError{Param: "payload"}
	}
	if err := payload.validate(); err != nil {
		return err
	}
	p := *payload
	p.PipelinesCommon = c.envelope(p.PipelinesCommon)
	return c.post(ctx, "/v1/group", p.wire(""))
}

// Alias merges two identities by aliasing PreviousID to UserID, or to
// AnonymousID, by sending a POST to /v1/alias. It returns a ParamError,
// without sending anything, when the payload is nil, has neither UserID nor
// AnonymousID, or has no PreviousID.
func (c *PipelinesClient) Alias(ctx context.Context, payload *AliasPayload) error {
	if payload == nil {
		return ParamError{Param: "payload"}
	}
	if err := payload.validate(); err != nil {
		return err
	}
	p := *payload
	p.PipelinesCommon = c.envelope(p.PipelinesCommon)
	return c.post(ctx, "/v1/alias", p.wire(""))
}

// Batch sends several calls in one request by sending a POST to /v1/batch.
// Each item goes with a type naming the call it is (identify, track, page,
// screen, group or alias) and gets its own messageId, timestamp and
// context.library when unset (timestamp only when OriginalTimestamp is unset
// too). The API takes up to 500KB per batch. It returns
// a ParamError, without sending anything, when there are no items, an item is
// nil, or an item misses a field its own call requires; for the last, Param
// names the item's index and field, like "items[2].GroupID".
func (c *PipelinesClient) Batch(ctx context.Context, items ...PipelinesBatchItem) error {
	if len(items) == 0 {
		return ParamError{Param: "items"}
	}
	batch := make([]any, 0, len(items))
	for i, item := range items {
		if item == nil {
			return ParamError{Param: "items"}
		}
		entry, err := item.pipelinesBatchEntry(c)
		if err != nil {
			return batchItemError(i, err)
		}
		batch = append(batch, entry)
	}
	return c.post(ctx, "/v1/batch", map[string]any{"batch": batch})
}

// batchItemError puts the item's index in front of the field a ParamError
// names. A nil item's ParamError ("items") is returned as it is.
func batchItemError(index int, err error) error {
	var perr ParamError
	if errors.As(err, &perr) && perr.Param != "items" {
		return ParamError{Param: fmt.Sprintf("items[%d].%s", index, perr.Param)}
	}
	return err
}

func (p *IdentifyPayload) pipelinesBatchEntry(c *PipelinesClient) (any, error) {
	if p == nil {
		return nil, ParamError{Param: "items"}
	}
	if err := p.validate(); err != nil {
		return nil, err
	}
	v := *p
	v.PipelinesCommon = c.envelope(v.PipelinesCommon)
	return v.wire("identify"), nil
}

// wire is the JSON body of the call, with its type when it is a Batch item.
func (p *IdentifyPayload) wire(callType string) any {
	return struct {
		Type string `json:"type,omitempty"`
		IdentifyPayload
		Timestamp *time.Time `json:"timestamp,omitempty"`
	}{callType, *p, wireTimestamp(p.Timestamp)}
}

func (p *TrackPayload) pipelinesBatchEntry(c *PipelinesClient) (any, error) {
	if p == nil {
		return nil, ParamError{Param: "items"}
	}
	if err := p.validate(); err != nil {
		return nil, err
	}
	v := *p
	v.PipelinesCommon = c.envelope(v.PipelinesCommon)
	return v.wire("track"), nil
}

// wire is the JSON body of the call, with its type when it is a Batch item.
func (p *TrackPayload) wire(callType string) any {
	return struct {
		Type string `json:"type,omitempty"`
		TrackPayload
		Timestamp *time.Time `json:"timestamp,omitempty"`
	}{callType, *p, wireTimestamp(p.Timestamp)}
}

func (p *PagePayload) pipelinesBatchEntry(c *PipelinesClient) (any, error) {
	if p == nil {
		return nil, ParamError{Param: "items"}
	}
	if err := p.validate(); err != nil {
		return nil, err
	}
	v := *p
	v.PipelinesCommon = c.envelope(v.PipelinesCommon)
	return v.wire("page"), nil
}

// wire is the JSON body of the call, with its type when it is a Batch item.
func (p *PagePayload) wire(callType string) any {
	return struct {
		Type string `json:"type,omitempty"`
		PagePayload
		Timestamp *time.Time `json:"timestamp,omitempty"`
	}{callType, *p, wireTimestamp(p.Timestamp)}
}

func (p *ScreenPayload) pipelinesBatchEntry(c *PipelinesClient) (any, error) {
	if p == nil {
		return nil, ParamError{Param: "items"}
	}
	if err := p.validate(); err != nil {
		return nil, err
	}
	v := *p
	v.PipelinesCommon = c.envelope(v.PipelinesCommon)
	return v.wire("screen"), nil
}

// wire is the JSON body of the call, with its type when it is a Batch item.
func (p *ScreenPayload) wire(callType string) any {
	return struct {
		Type string `json:"type,omitempty"`
		ScreenPayload
		Timestamp *time.Time `json:"timestamp,omitempty"`
	}{callType, *p, wireTimestamp(p.Timestamp)}
}

func (p *GroupPayload) pipelinesBatchEntry(c *PipelinesClient) (any, error) {
	if p == nil {
		return nil, ParamError{Param: "items"}
	}
	if err := p.validate(); err != nil {
		return nil, err
	}
	v := *p
	v.PipelinesCommon = c.envelope(v.PipelinesCommon)
	return v.wire("group"), nil
}

// wire is the JSON body of the call, with its type when it is a Batch item.
func (p *GroupPayload) wire(callType string) any {
	return struct {
		Type string `json:"type,omitempty"`
		GroupPayload
		Timestamp *time.Time `json:"timestamp,omitempty"`
	}{callType, *p, wireTimestamp(p.Timestamp)}
}

func (p *AliasPayload) pipelinesBatchEntry(c *PipelinesClient) (any, error) {
	if p == nil {
		return nil, ParamError{Param: "items"}
	}
	if err := p.validate(); err != nil {
		return nil, err
	}
	v := *p
	v.PipelinesCommon = c.envelope(v.PipelinesCommon)
	return v.wire("alias"), nil
}

// wire is the JSON body of the call, with its type when it is a Batch item.
func (p *AliasPayload) wire(callType string) any {
	return struct {
		Type string `json:"type,omitempty"`
		AliasPayload
		Timestamp *time.Time `json:"timestamp,omitempty"`
	}{callType, *p, wireTimestamp(p.Timestamp)}
}

// The validate methods hold each call's required fields, shared by the call
// itself and by its Batch item.

func (p *IdentifyPayload) validate() error {
	return requireIdentity(p.UserID, p.AnonymousID)
}

func (p *TrackPayload) validate() error {
	if err := requireIdentityOrGroup(p.UserID, p.AnonymousID, p.GroupID); err != nil {
		return err
	}
	if strings.TrimSpace(p.Event) == "" {
		return ParamError{Param: "Event"}
	}
	return nil
}

func (p *PagePayload) validate() error {
	return requireIdentity(p.UserID, p.AnonymousID)
}

func (p *ScreenPayload) validate() error {
	return requireIdentity(p.UserID, p.AnonymousID)
}

func (p *GroupPayload) validate() error {
	if strings.TrimSpace(p.GroupID) == "" {
		return ParamError{Param: "GroupID"}
	}
	return nil
}

func (p *AliasPayload) validate() error {
	if err := requireIdentity(p.UserID, p.AnonymousID); err != nil {
		return err
	}
	if strings.TrimSpace(p.PreviousID) == "" {
		return ParamError{Param: "PreviousID"}
	}
	return nil
}

// requireIdentity returns a ParamError when neither id is set.
func requireIdentity(userID, anonymousID string) error {
	if strings.TrimSpace(userID) == "" && strings.TrimSpace(anonymousID) == "" {
		return ParamError{Param: "UserID or AnonymousID"}
	}
	return nil
}

// requireIdentityOrGroup returns a ParamError when none of the ids is set.
func requireIdentityOrGroup(userID, anonymousID, groupID string) error {
	if strings.TrimSpace(userID) == "" && strings.TrimSpace(anonymousID) == "" && strings.TrimSpace(groupID) == "" {
		return ParamError{Param: "UserID, AnonymousID or GroupID"}
	}
	return nil
}

// wireTimestamp is the timestamp a call sends, at a shallower depth than
// PipelinesCommon.Timestamp so it replaces that field in the JSON body. It is
// nil, so no timestamp is sent, when Timestamp is zero: envelope leaves it
// zero only when OriginalTimestamp is set, and a sent timestamp would win over
// OriginalTimestamp.
func wireTimestamp(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// envelope fills in MessageID, Timestamp and Context.Library when unset, and
// merges the default context under the call's. Timestamp stays unset when
// OriginalTimestamp is set, so the API uses OriginalTimestamp. It returns a
// copy and leaves the caller's Context untouched.
func (c *PipelinesClient) envelope(common PipelinesCommon) PipelinesCommon {
	if common.MessageID == "" {
		common.MessageID = newUUID()
	}
	if common.Timestamp.IsZero() && (common.OriginalTimestamp == nil || common.OriginalTimestamp.IsZero()) {
		common.Timestamp = time.Now().UTC().Truncate(time.Millisecond)
	}
	common.Context = c.mergeContext(common.Context)
	return common
}

// mergeContext lays the call's context over the default one, field by field,
// with the client's library underneath both.
func (c *PipelinesClient) mergeContext(call *PipelinesContext) *PipelinesContext {
	var merged PipelinesContext
	if c.defaultContext != nil {
		merged = *c.defaultContext
	}
	merged.Library = &PipelinesLibrary{Name: pipelinesLibraryName, Version: Version}
	if call == nil {
		return &merged
	}
	if call.Active != nil {
		merged.Active = call.Active
	}
	if call.Campaign != nil {
		merged.Campaign = call.Campaign
	}
	if call.IP != "" {
		merged.IP = call.IP
	}
	if call.Library != nil {
		merged.Library = call.Library
	}
	if call.Locale != "" {
		merged.Locale = call.Locale
	}
	if call.Location != nil {
		merged.Location = call.Location
	}
	if call.Page != nil {
		merged.Page = call.Page
	}
	if call.Referrer != nil {
		merged.Referrer = call.Referrer
	}
	if call.Timezone != "" {
		merged.Timezone = call.Timezone
	}
	if call.GroupID != "" {
		merged.GroupID = call.GroupID
	}
	if call.Traits != nil {
		merged.Traits = call.Traits
	}
	if call.UserAgent != "" {
		merged.UserAgent = call.UserAgent
	}
	if call.UserAgentData != nil {
		merged.UserAgentData = call.UserAgentData
	}
	return &merged
}

func (c *PipelinesClient) post(ctx context.Context, path string, body any) error {
	url := c.url + path
	respBody, statusCode, err := doHTTP(ctx, c.client, http.MethodPost, url, c.userAgent, body, func(req *http.Request) {
		if c.bearer {
			req.Header.Set("Authorization", "Bearer "+c.key)
		} else {
			req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(c.key+":")))
		}
		if c.strict {
			req.Header.Set("X-Strict-Mode", "1")
		}
	})
	if err != nil {
		return err
	}
	if statusCode < 200 || statusCode >= 300 {
		return &CustomerIOError{
			status: statusCode,
			url:    url,
			body:   respBody,
		}
	}
	return nil
}

// newUUID returns a random (version 4) UUID.
func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
