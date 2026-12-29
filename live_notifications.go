package customerio

import (
	"context"
)

// LiveNotificationIdentifiers identifies the person to start a live
// notification for. Set exactly one of ID, Email, Phone or CioID; empty
// fields are not sent. The person must already exist: anonymous profiles
// can't be targeted.
type LiveNotificationIdentifiers struct {
	// ID is the person's id attribute.
	ID string `json:"id,omitempty"`
	// Email is the person's email address.
	Email string `json:"email,omitempty"`
	// Phone is the person's phone number.
	Phone string `json:"phone,omitempty"`
	// CioID is the unique identifier Customer.io sets for the person, their
	// cio_id, like "03000001", without the "cio_" prefix other endpoints
	// use. The API answers 400 for a prefixed value.
	CioID string `json:"cio_id,omitempty"`
	// Internal is the older name for CioID, sent as "internal". The API
	// still accepts it; prefer CioID. It takes the person's cio_id without
	// the "cio_" prefix, and the API answers 400 for a prefixed value.
	Internal string `json:"internal,omitempty"`
}

func (i LiveNotificationIdentifiers) empty() bool {
	return i.ID == "" && i.Email == "" && i.Phone == "" && i.CioID == "" && i.Internal == ""
}

// LiveNotificationAlert is the alert shown with a live notification start,
// update or end.
type LiveNotificationAlert struct {
	// Title is the alert title.
	Title string `json:"title"`
	// Body is the alert body.
	Body string `json:"body"`
	// Sound is the sound to play. Empty is not sent.
	Sound string `json:"sound,omitempty"`
}

// LiveNotificationPushPayload is the push sent with a live notification
// start, update or end.
type LiveNotificationPushPayload struct {
	// Alert is the alert to show. When set, it needs both a Title and a
	// Body. Nil is not sent.
	Alert *LiveNotificationAlert `json:"alert,omitempty"`
}

// StartLiveNotificationRequest is the activity StartLiveNotification starts.
// Identifiers, NotificationType, Attributes and ContentState are required.
// Empty optional fields are not sent.
type StartLiveNotificationRequest struct {
	// InstanceID is your own ID for the activity: a ULID you generated in
	// the last 24 hours. Use a new one for each person and each activity. If
	// you repeat a start with the same InstanceID, Customer.io returns a 200
	// with that ID and doesn't start a second activity, even if the first
	// start failed, so you can safely retry a start you got no response to.
	// An InstanceID you already used for another person or another
	// NotificationType gets a 409 (or a 200 that sends nothing, if that
	// first start isn't processed yet), and one that isn't a recent ULID
	// gets a 400. Leave it empty and Customer.io generates one.
	InstanceID string `json:"instance_id,omitempty"`
	// Identifiers is the person to start the activity for. Set exactly one
	// of its fields.
	Identifiers LiveNotificationIdentifiers `json:"identifiers"`
	// NotificationType is the reverse-DNS identifier of the activity type,
	// like "io.customer.livenotifications.segments". It must match a type
	// your app registered with the SDK.
	NotificationType string `json:"notification_type"`
	// Attributes holds the static fields used to create the activity, like
	// an order number, a flight's origin and destination, or the teams in a
	// match. It needs at least one field. On iOS they can't change after
	// start. The shape depends on NotificationType.
	Attributes map[string]any `json:"attributes,omitempty"`
	// ContentState is the initial dynamic content the device renders, like
	// the status, score or ETA. It needs at least one field. Send the
	// complete state on every call: partial updates aren't supported. The
	// shape depends on NotificationType; date fields are epoch seconds.
	ContentState map[string]any `json:"content_state,omitempty"`
	// DeviceID is the device token identifying the device to start the
	// activity on.
	DeviceID string `json:"device_id,omitempty"`
	// Platform is the device platform: "ios" or "android".
	Platform string `json:"platform,omitempty"`
	// AppIdentifier is the app to start the activity on: a bundle ID on iOS
	// or a package name on Android. It only matters when your workspace has
	// multiple apps; leave it empty to target the workspace's default app. A
	// value that doesn't match an app in your workspace fails with a 400.
	AppIdentifier string `json:"app_identifier,omitempty"`
	// PushPayload is the alert shown when the activity starts. It is
	// required for iOS.
	PushPayload *LiveNotificationPushPayload `json:"push_payload,omitempty"`
	// DeepLink is a link to open when the person taps the activity.
	DeepLink string `json:"deep_link,omitempty"`
	// Expiration is when Customer.io marks the activity expired, as a unix
	// timestamp in seconds, no more than 8 hours in the future; a later one
	// gets a 400. After that, Customer.io doesn't send any more updates or
	// ends for the activity. It doesn't change or remove anything on the
	// person's phone: to tell an iPhone when the content is out of date, use
	// StaleDate. Zero, or a time in the past, expires the activity 8 hours
	// after it starts.
	Expiration int64 `json:"expiration,omitempty"`
	// StaleDate is when the activity's content goes out of date on an
	// iPhone, like when a delivery should have arrived, as a unix timestamp
	// in seconds. It must be in the future, and no more than 8 hours away.
	// At about that time, iOS tells your app's widget, and your widget
	// chooses what to show. Set it at least a few minutes ahead, because an
	// iPhone doesn't show an activity that arrives after its stale date. Nil
	// is not sent. Android ignores it. A value that isn't in the future, or
	// one more than 8 hours ahead (such as a timestamp in milliseconds), gets
	// a 400.
	StaleDate *int64 `json:"stale_date,omitempty"`
}

// UpdateLiveNotificationRequest is the new content UpdateLiveNotification
// pushes to a running activity. InstanceID and ContentState are required.
// Empty optional fields are not sent.
type UpdateLiveNotificationRequest struct {
	// InstanceID is the activity's instance ID, returned when you started
	// it.
	InstanceID string `json:"instance_id"`
	// ContentState is the complete new content state for the activity. Send
	// every field, not just the ones that changed: the platforms don't
	// support partial updates. Date fields are epoch seconds.
	ContentState map[string]any `json:"content_state,omitempty"`
	// Attributes holds static activity fields, for renderers that need them
	// alongside the content state. On iOS, attributes can't change after
	// start.
	Attributes map[string]any `json:"attributes,omitempty"`
	// PushPayload is the alert to accompany the update. Nil sends a silent
	// update.
	PushPayload *LiveNotificationPushPayload `json:"push_payload,omitempty"`
	// DeepLink is a link to open when the person taps the activity.
	DeepLink string `json:"deep_link,omitempty"`
	// StaleDate is when the new content goes out of date on an iPhone, as a
	// unix timestamp in seconds, up to 8 hours in the future. At about that
	// time, iOS tells your app's widget, and your widget chooses what to
	// show. If the time has already passed, the content is out of date as
	// soon as it arrives. Nil is not sent, and an update without a stale
	// date clears the earlier one, so set it on every update. Android
	// ignores it. A negative value, or one more than 8 hours ahead (such as
	// a timestamp in milliseconds), gets a 400.
	StaleDate *int64 `json:"stale_date,omitempty"`
}

// EndLiveNotificationRequest is the activity EndLiveNotification ends.
// InstanceID is required. Empty optional fields are not sent.
type EndLiveNotificationRequest struct {
	// InstanceID is the activity's instance ID, returned when you started
	// it.
	InstanceID string `json:"instance_id"`
	// ContentState is the final content state to show before the activity
	// ends. Nil keeps the last state you sent.
	ContentState map[string]any `json:"content_state,omitempty"`
	// Attributes holds static activity fields, for renderers that need them
	// alongside the content state.
	Attributes map[string]any `json:"attributes,omitempty"`
	// PushPayload is the alert to accompany the end. Nil sends a silent end.
	PushPayload *LiveNotificationPushPayload `json:"push_payload,omitempty"`
	// DeepLink is a link to open when the person taps the activity.
	DeepLink string `json:"deep_link,omitempty"`
	// DismissalDate is when iOS removes the ended activity from the Lock
	// Screen, as a unix timestamp in seconds, up to 4 hours in the future.
	// Point it at 0 or a time in the past to remove it right away. Nil is
	// not sent: iOS decides when to remove it, and it can stay for up to 4
	// hours. Android ignores it. A negative value, or one more than 4 hours
	// ahead (such as a timestamp in milliseconds), gets a 400.
	DismissalDate *int64 `json:"dismissal_date,omitempty"`
}

// LiveNotificationInstance is returned by StartLiveNotification,
// UpdateLiveNotification and EndLiveNotification.
type LiveNotificationInstance struct {
	// InstanceID is the activity's instance ID (a ULID). Use it to update,
	// end, or check the status of the activity.
	InstanceID string `json:"instance_id"`
}

// LiveNotificationDelivery is the most recent delivery for a live
// notification.
type LiveNotificationDelivery struct {
	// ID is the delivery ID.
	ID string `json:"id"`
	// Operation is the lifecycle operation the delivery carried: "start",
	// "update" or "end".
	Operation string `json:"operation"`
	// Status is the delivery's status: "queued", "sent", "failed" or
	// "undeliverable".
	Status string `json:"status"`
	// Source is where the operation originated: the API or the device.
	Source string `json:"source"`
	// CreatedAt is when the delivery was created, as a unix timestamp in
	// seconds.
	CreatedAt int64 `json:"created_at"`
}

// LiveNotificationStatus is a live notification's current state, lifecycle
// timestamps and most recent delivery. It is returned by
// GetLiveNotification.
type LiveNotificationStatus struct {
	// InstanceID is the activity's instance ID.
	InstanceID string `json:"instance_id"`
	// NotificationType is the activity's reverse-DNS type identifier.
	NotificationType string `json:"notification_type"`
	// Platform is the device platform: "ios" or "android". It can be
	// empty, as when the start named no platform.
	Platform string `json:"platform"`
	// State is the activity's lifecycle state: "active", "ended", "expired"
	// or "failed".
	State string `json:"state"`
	// FailureReason is why the activity failed, when State is "failed". It
	// is nil otherwise.
	FailureReason *string `json:"failure_reason"`
	// StartedAt is when the activity started, as a unix timestamp in
	// seconds.
	StartedAt int64 `json:"started_at"`
	// EndedAt is when the activity ended, as a unix timestamp in seconds. It
	// can be nil.
	EndedAt *int64 `json:"ended_at"`
	// ExpiresAt is when the activity expires, as a unix timestamp in
	// seconds. It can be nil.
	ExpiresAt *int64 `json:"expires_at"`
	// LastDelivery is the most recent delivery for the activity. It is nil
	// when there is none.
	LastDelivery *LiveNotificationDelivery `json:"last_delivery"`
}

// StartLiveNotification starts a live notification (an iOS Live Activity or
// an Android live notification) for a person, by sending a POST to
// /v1/live_notifications/start. It returns the activity's instance ID, the
// InstanceID you sent or one Customer.io generated; pass it to
// UpdateLiveNotification, EndLiveNotification and GetLiveNotification.
//
// On iOS this delivers a push-to-start event through APNs, so the person's
// device must have a registered push-to-start token for the
// NotificationType, and the request needs a PushPayload alert with a title
// and body. Push-to-start requires iOS 17.2 or later. On Android it delivers
// an FCM data message, which the SDK renders without your app being open.
//
// The activity is queued, so GetLiveNotification can answer 404 for a moment
// after this returns. For a person who doesn't exist the API answers 404, a
// *CustomerIOError.
func (c *APIClient) StartLiveNotification(ctx context.Context, req *StartLiveNotificationRequest) (*LiveNotificationInstance, error) {
	if req == nil {
		return nil, ParamError{Param: "req"}
	}
	if req.Identifiers.empty() {
		return nil, ParamError{Param: "Identifiers"}
	}
	if req.NotificationType == "" {
		return nil, ParamError{Param: "NotificationType"}
	}
	// The API refuses an empty map with a 422: "attributes is required to
	// start a live notification", and the same for content_state.
	if len(req.Attributes) == 0 {
		return nil, ParamError{Param: "attributes"}
	}
	if len(req.ContentState) == 0 {
		return nil, ParamError{Param: "content_state"}
	}

	var resp LiveNotificationInstance
	if err := c.sendBroadcastRequest(ctx, "POST", "/v1/live_notifications/start", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateLiveNotification pushes a new content state to a running activity,
// by sending a POST to /v1/live_notifications/update. The device re-renders
// the activity from the state you send, so send the full content state every
// time. An instance ID that isn't a valid ULID gets a 400, a
// *CustomerIOError.
func (c *APIClient) UpdateLiveNotification(ctx context.Context, req *UpdateLiveNotificationRequest) (*LiveNotificationInstance, error) {
	if req == nil {
		return nil, ParamError{Param: "req"}
	}
	if req.InstanceID == "" {
		return nil, ParamError{Param: "InstanceID"}
	}

	var resp LiveNotificationInstance
	if err := c.sendBroadcastRequest(ctx, "POST", "/v1/live_notifications/update", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// EndLiveNotification ends a running activity, optionally with a final
// content state to show, by sending a POST to /v1/live_notifications/end. On
// iPhone, the final content can stay on the Lock Screen for up to 4 hours;
// set DismissalDate to choose when iOS removes it. An instance ID that isn't
// a valid ULID gets a 400, a *CustomerIOError.
func (c *APIClient) EndLiveNotification(ctx context.Context, req *EndLiveNotificationRequest) (*LiveNotificationInstance, error) {
	if req == nil {
		return nil, ParamError{Param: "req"}
	}
	if req.InstanceID == "" {
		return nil, ParamError{Param: "InstanceID"}
	}

	var resp LiveNotificationInstance
	if err := c.sendBroadcastRequest(ctx, "POST", "/v1/live_notifications/end", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetLiveNotification looks up a live notification's current state,
// lifecycle timestamps and the status of its most recent delivery, by
// sending a GET to /v1/live_notifications/{instance_id}. The API answers
// 404, a *CustomerIOError, for an activity it can't find; a recently started
// one may not be processed yet. An instance ID that isn't a valid ULID gets
// a 400.
func (c *APIClient) GetLiveNotification(ctx context.Context, instanceID string) (*LiveNotificationStatus, error) {
	if instanceID == "" {
		return nil, ParamError{Param: "instanceID"}
	}

	var resp LiveNotificationStatus
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/live_notifications/%s", instanceID), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
