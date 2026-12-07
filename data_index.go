package customerio

import (
	"context"
	"fmt"
)

// DataIndexAttribute describes one attribute to add to the workspace's data
// index, or to update there, with BatchUpdateAttributes.
type DataIndexAttribute struct {
	// Name is the required name of the attribute. A name the data index
	// doesn't have yet is added.
	Name string `json:"name"`
	// Description says what the attribute means, up to 255 characters; the
	// API answers 422 for a longer one. It helps Customer.io's AI tools
	// understand your data. An empty Description is not sent.
	Description string `json:"description,omitempty"`
	// PrivacyLevel marks the attribute as sensitive: 0 for not sensitive, 1
	// for sensitive. It is available on Premium plans; on other plans the API
	// answers 422 for any value. Nil is not sent.
	PrivacyLevel *int `json:"privacy_level,omitempty"`
}

// DataIndexEvent describes one event to add to the workspace's data index,
// or to update there, with BatchUpdateEvents.
type DataIndexEvent struct {
	// Name is the required name of the event. A name the data index doesn't
	// have yet is added.
	Name string `json:"name"`
	// Description says what the event means, up to 255 characters; the API
	// answers 422 for a longer one. It helps Customer.io's AI tools
	// understand your data. An empty Description is not sent.
	Description string `json:"description,omitempty"`
}

// BatchUpdateAttributes adds attributes to the workspace's data index, or
// updates the ones it has, by sending a POST to /v1/data_index/attributes.
// It sends up to 100 attributes per call; the API answers 422, a
// *CustomerIOError, for more. It returns a ParamError, without sending
// anything, when attributes is empty or an attribute has no Name.
//
// It describes attributes; it doesn't set them on anyone. A new attribute
// appears in the data index once a person's profile has it.
func (c *APIClient) BatchUpdateAttributes(ctx context.Context, attributes []DataIndexAttribute) error {
	if len(attributes) == 0 {
		return ParamError{Param: "attributes"}
	}
	for i, attribute := range attributes {
		if attribute.Name == "" {
			return ParamError{Param: fmt.Sprintf("attributes[%d].Name", i)}
		}
	}

	return c.sendBroadcastRequest(ctx, "POST", "/v1/data_index/attributes", map[string]any{"attributes": attributes}, nil)
}

// BatchUpdateEvents adds events to the workspace's data index, or updates the
// ones it has, by sending a POST to /v1/data_index/events. It sends up to 100
// events per call; the API answers 422, a *CustomerIOError, for more. It
// returns a ParamError, without sending anything, when events is empty or an
// event has no Name.
//
// It describes events; it doesn't record them for anyone. A new event appears
// in the data index once a person has performed it.
func (c *APIClient) BatchUpdateEvents(ctx context.Context, events []DataIndexEvent) error {
	if len(events) == 0 {
		return ParamError{Param: "events"}
	}
	for i, event := range events {
		if event.Name == "" {
			return ParamError{Param: fmt.Sprintf("events[%d].Name", i)}
		}
	}

	return c.sendBroadcastRequest(ctx, "POST", "/v1/data_index/events", map[string]any{"events": events}, nil)
}
