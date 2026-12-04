package customerio

import (
	"context"
	"net/url"
)

// Segment describes a segment. It is returned by ListSegments and
// GetSegment.
type Segment struct {
	// ID identifies the segment.
	ID int `json:"id"`
	// DeduplicateID identifies this version of the segment.
	DeduplicateID string `json:"deduplicate_id"`
	// Name is the name of the segment.
	Name string `json:"name"`
	// Description is the segment's description.
	Description string `json:"description"`
	// State is "build" while Customer.io works out who belongs to the
	// segment, and "finished" when its membership is up to date.
	State string `json:"state"`
	// Progress is 0 while the segment is in the "build" state and nil when
	// it is "finished". It doesn't report partial progress; use State.
	Progress *float64 `json:"progress"`
	// Type is the kind of segment: "dynamic" (data-driven), "manual" or
	// "snapshot".
	Type string `json:"type"`
	// Tags are the segment's tags; nil when it has none.
	Tags []string `json:"tags"`
	// Conditions holds the rules that decide who belongs to the segment, as
	// a tree of nested "and" and "or" groups. It is nil for a manual
	// segment, which has no conditions.
	Conditions map[string]any `json:"conditions,omitempty"`
	// CreatedAt and UpdatedAt are unix timestamps in seconds.
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`
}

// SegmentMembershipPage is one page of the people in a segment, in a stable
// order.
type SegmentMembershipPage struct {
	// SegmentID identifies the segment.
	SegmentID int `json:"segment_id"`
	// Identifiers holds the id, email and cio_id of each person on this
	// page. A workspace that doesn't use email as an identifier leaves email
	// out.
	Identifiers []CustomerIdentifiers `json:"identifiers"`
	// IDs holds the id of each person on this page; empty for a person
	// without an id. Prefer Identifiers.
	IDs []string `json:"ids"`
	// Next is the Start value for the next page; empty on the last page.
	Next string `json:"next"`
}

// SegmentMembershipOptions pages GetSegmentMembership. The zero value
// returns the first page with the API's default page size.
type SegmentMembershipOptions struct {
	// Start is the Next value of the previous page.
	Start string
	// Limit is the most people to return on a page. The API defaults to
	// 1000 and returns at most 30000, whatever the limit.
	Limit int
}

func (o SegmentMembershipOptions) values() url.Values {
	q := url.Values{}
	setPage(q, o.Start, o.Limit)
	return q
}

// SegmentUsage lists what uses a segment. It is returned by
// GetSegmentUsedBy.
type SegmentUsage struct {
	// SegmentID identifies the segment.
	SegmentID int `json:"segment_id"`
	// Campaigns holds the IDs of the campaigns (automations) that use the
	// segment.
	Campaigns []int `json:"campaigns"`
	// SentNewsletters holds the IDs of the newsletters (one-time sends) that
	// use the segment and have been sent.
	SentNewsletters []int `json:"sent_newsletters"`
	// DraftNewsletters holds the IDs of the newsletters that use the segment
	// and are still drafts.
	DraftNewsletters []int `json:"draft_newsletters"`
}

// ListSegments lists the segments in the workspace by sending a GET to
// /v1/segments. Archived segments are left out.
func (c *APIClient) ListSegments(ctx context.Context) ([]Segment, error) {
	var resp struct {
		Segments []Segment `json:"segments"`
	}
	if err := c.doBroadcastRequest(ctx, "/v1/segments", &resp); err != nil {
		return nil, err
	}
	return resp.Segments, nil
}

// GetSegment reads one segment by sending a GET to /v1/segments/{id}.
func (c *APIClient) GetSegment(ctx context.Context, segmentID int) (*Segment, error) {
	if segmentID <= 0 {
		return nil, ParamError{Param: "segmentID"}
	}

	var resp struct {
		Segment Segment `json:"segment"`
	}
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/segments/%d", segmentID), &resp); err != nil {
		return nil, err
	}
	return &resp.Segment, nil
}

// GetSegmentCustomerCount returns how many people are in a segment by
// sending a GET to /v1/segments/{id}/customer_count.
func (c *APIClient) GetSegmentCustomerCount(ctx context.Context, segmentID int) (int, error) {
	if segmentID <= 0 {
		return 0, ParamError{Param: "segmentID"}
	}

	var resp struct {
		Count int `json:"count"`
	}
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/segments/%d/customer_count", segmentID), &resp); err != nil {
		return 0, err
	}
	return resp.Count, nil
}

// GetSegmentMembership lists the people in a segment, one page at a time, by
// sending a GET to /v1/segments/{id}/membership. Pass the returned Next as
// opts.Start to read the next page.
func (c *APIClient) GetSegmentMembership(ctx context.Context, segmentID int, opts SegmentMembershipOptions) (*SegmentMembershipPage, error) {
	if segmentID <= 0 {
		return nil, ParamError{Param: "segmentID"}
	}

	var resp SegmentMembershipPage
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/segments/%d/membership", segmentID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetSegmentUsedBy lists the campaigns and newsletters that use a segment by
// sending a GET to /v1/segments/{id}/used_by. The IDs come in no particular
// order, and each list is empty, not nil, when nothing of that kind uses the
// segment.
func (c *APIClient) GetSegmentUsedBy(ctx context.Context, segmentID int) (*SegmentUsage, error) {
	if segmentID <= 0 {
		return nil, ParamError{Param: "segmentID"}
	}

	var resp struct {
		UsedBy SegmentUsage `json:"used_by"`
	}
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/segments/%d/used_by", segmentID), &resp); err != nil {
		return nil, err
	}
	return &resp.UsedBy, nil
}
