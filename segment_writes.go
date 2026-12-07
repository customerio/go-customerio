package customerio

import "context"

// CreateSegmentRequest describes a manual segment to create with
// CreateSegment.
type CreateSegmentRequest struct {
	// Name is the required name of the segment.
	Name string `json:"name"`
	// Description is an optional note about what the segment is for. An
	// empty Description is not sent.
	Description string `json:"description,omitempty"`
}

// createSegmentEnvelope is the wire shape for POST /v1/segments.
type createSegmentEnvelope struct {
	Segment *CreateSegmentRequest `json:"segment"`
}

// CreateSegment creates an empty manual segment by sending a POST to
// /v1/segments, and returns the new segment. Add people to it with the Track
// client's AddPeopleToSegment. Data-driven and snapshot segments can't be
// created this way.
func (c *APIClient) CreateSegment(ctx context.Context, req *CreateSegmentRequest) (*Segment, error) {
	if req == nil {
		return nil, ParamError{Param: "req"}
	}
	if req.Name == "" {
		return nil, ParamError{Param: "Name"}
	}

	var resp struct {
		Segment Segment `json:"segment"`
	}
	if err := c.sendBroadcastRequest(ctx, "POST", "/v1/segments", createSegmentEnvelope{Segment: req}, &resp); err != nil {
		return nil, err
	}
	return &resp.Segment, nil
}

// DeleteSegment deletes a manual segment by sending a DELETE to
// /v1/segments/{id}. The API answers with no body. Data-driven and snapshot
// segments can't be deleted, nor can a manual segment used in another
// segment, an automation, an unsent one-time send or a SQL import: the API
// answers those with a 422, returned as a *CustomerIOError.
func (c *APIClient) DeleteSegment(ctx context.Context, segmentID int) error {
	if segmentID <= 0 {
		return ParamError{Param: "segmentID"}
	}

	return c.sendBroadcastRequest(ctx, "DELETE", formatPath("/v1/segments/%d", segmentID), nil, nil)
}
