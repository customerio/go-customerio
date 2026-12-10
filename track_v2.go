package customerio

import (
	"context"
	"encoding/json"
	"net/http"
)

// BatchOperation is one Track API v2 operation: a change to a person, an
// object or a delivery. It is an entry for CustomerIO.Batch and the request of
// CustomerIO.Entity.
//
// Type and Action pick the operation, and each operation reads only the
// fields the API reference lists for it. Fields left at their zero value are
// not sent.
type BatchOperation struct {
	// Type is "person", "object" or "delivery".
	Type string `json:"type"`
	// Action is the operation. For a person: "identify", "delete", "event",
	// "screen", "page", "add_relationships", "delete_relationships",
	// "add_device", "delete_device", "merge", "suppress" or "unsuppress".
	// For an object: "identify", "identify_anonymous", "delete",
	// "add_relationships" or "delete_relationships". For a delivery: "event".
	Action string `json:"action"`
	// Identifiers names who or what the operation changes. A person takes
	// one of "id", "email", "phone" or "cio_id"; an object takes
	// "object_type_id" and "object_id", or "cio_object_id"; a delivery takes
	// "id", the delivery ID. A person "merge" uses Primary and Secondary
	// instead.
	Identifiers map[string]string `json:"identifiers,omitempty"`
	// Primary is the person a "merge" keeps, by one of "id", "email" or
	// "cio_id".
	Primary map[string]string `json:"primary,omitempty"`
	// Secondary is the person a "merge" merges into Primary and then
	// deletes, by one of "id", "email" or "cio_id".
	Secondary map[string]string `json:"secondary,omitempty"`
	// Name is the event, screen or page name for a person "event", "screen"
	// or "page", and the metric ("opened", "converted" or "delivered") for a
	// delivery "event".
	Name string `json:"name,omitempty"`
	// ID is an optional ULID that deduplicates a person "event", "screen" or
	// "page".
	ID string `json:"id,omitempty"`
	// Timestamp is when a person "identify", "event", "screen" or "page"
	// happened, as a Unix time in seconds. Without it the API uses the time
	// of the request.
	Timestamp int64 `json:"timestamp,omitempty"`
	// TimestampMs is when a person "identify" happened, as a Unix time in
	// milliseconds. A valid value takes precedence over Timestamp and orders
	// updates to the same attribute within one second.
	TimestampMs int64 `json:"timestamp_ms,omitempty"`
	// Attributes holds the person's or object's attributes for "identify"
	// and "identify_anonymous", the event data for a person "event",
	// "screen" or "page", and device_token for a delivery "event".
	Attributes map[string]any `json:"attributes,omitempty"`
	// Relationships lists the relationships to add or remove with
	// "add_relationships" and "delete_relationships", or to add with
	// "identify": objects for a person, people for an object.
	Relationships []BatchRelationship `json:"cio_relationships,omitempty"`
	// Device is the device for a person "add_device" or "delete_device".
	Device *BatchDevice `json:"device,omitempty"`
	// Bulk processes a person "identify" at a lower priority than your other
	// requests, for low-importance updates like an attribute backfill.
	Bulk bool `json:"bulk,omitempty"`
}

// BatchRelationship is one relationship in BatchOperation.Relationships.
type BatchRelationship struct {
	// Identifiers names the related object ("object_type_id" and
	// "object_id", or "cio_object_id") when the operation changes a person,
	// or the related person ("id", "email" or "cio_id") when it changes an
	// object.
	Identifiers map[string]string `json:"identifiers"`
	// Attributes holds attributes of the relationship itself.
	Attributes map[string]any `json:"relationship_attributes,omitempty"`
}

// BatchDevice is the device in BatchOperation.Device.
type BatchDevice struct {
	// Token is the device token. Required.
	Token string `json:"token"`
	// Platform is "ios", "android" or "web". Required for "add_device".
	Platform string `json:"platform,omitempty"`
	// LastUsed is when the device was last used, as a Unix time in seconds.
	// Without it the API uses the time of the request.
	LastUsed int64 `json:"last_used,omitempty"`
	// Attributes holds attributes of the device, like device_os or
	// app_version.
	Attributes map[string]any `json:"attributes,omitempty"`
}

// BatchResult is the answer of CustomerIO.Batch.
type BatchResult struct {
	// Failures lists the operations the API refused while it accepted the
	// others (a 207 answer). It is empty when every operation was accepted.
	Failures []BatchFailure `json:"errors"`
}

// BatchFailure is one refused operation in BatchResult.Failures.
type BatchFailure struct {
	// BatchIndex is the 0-based position of the refused operation in the
	// request.
	BatchIndex int `json:"batch_index"`
	// Reason is why the operation was refused.
	Reason string `json:"reason"`
	// Field is the field that caused it.
	Field string `json:"field"`
	// Message describes the problem.
	Message string `json:"message"`
}

// Batch sends several Track API v2 operations, for any mix of people,
// objects and deliveries, in one request by sending a POST to /api/v2/batch.
// The request must be smaller than 500 KB, and each operation 32 KB or
// smaller.
//
// When the API accepts some operations and refuses others, Batch returns
// them in BatchResult.Failures with a nil error: the accepted operations are
// processed, so check Failures rather than resending the whole batch. When
// it refuses every operation, or the request as a whole, Batch returns a
// *CustomerIOError whose body lists the errors. A public (pk_) key can't
// delete, suppress, unsuppress or merge a person, or delete an object; those
// operations are refused with the reason "forbidden". It returns a
// ParamError, without sending anything, when operations is empty.
func (c *CustomerIO) Batch(ctx context.Context, operations []BatchOperation) (*BatchResult, error) {
	if len(operations) == 0 {
		return nil, ParamError{Param: "operations"}
	}
	body, status, err := c.send(ctx, "POST", c.URL+"/api/v2/batch", map[string]any{"batch": operations})
	if err != nil {
		return nil, err
	}
	var result BatchResult
	if status == http.StatusMultiStatus {
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, err
		}
	}
	return &result, nil
}

// Entity sends one Track API v2 operation, a change to a single person,
// object or delivery, by sending a POST to /api/v2/entity. The request must
// be smaller than 32 KB. A refused operation is a *CustomerIOError (400)
// whose body says why; a public (pk_) key is refused this way when it
// deletes, suppresses, unsuppresses or merges a person, or deletes an object.
// It returns a ParamError, without sending anything, when operation is nil.
func (c *CustomerIO) Entity(ctx context.Context, operation *BatchOperation) error {
	if operation == nil {
		return ParamError{Param: "operation"}
	}
	_, _, err := c.send(ctx, "POST", c.URL+"/api/v2/entity", operation)
	return err
}
