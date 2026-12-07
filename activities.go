package customerio

import (
	"context"
	"net/url"
)

// ListActivitiesOptions filters and pages ListActivities. The zero value
// returns the newest activities across the workspace with the API's
// defaults.
type ListActivitiesOptions struct {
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
	// CustomerID returns only the activities of this person.
	CustomerID string
	// IDType is the kind of identifier CustomerID is. The API defaults to
	// IdentifierTypeID.
	IDType IdentifierType
}

func (o ListActivitiesOptions) values() url.Values {
	q := url.Values{}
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
	if o.CustomerID != "" {
		q.Set("customer_id", o.CustomerID)
	}
	setIDType(q, o.IDType)
	return q
}

// ListActivities lists the activities across the workspace, like its
// activity log, newest first, one page at a time, by sending a GET to
// /v1/activities. Pass the returned Next as opts.Start to read the next page.
// The API is sure to return the past 30 days of activity; older activity may
// be missing.
func (c *APIClient) ListActivities(ctx context.Context, opts ListActivitiesOptions) (*CustomerActivityPage, error) {
	var resp CustomerActivityPage
	if err := c.doBroadcastRequest(ctx, withQuery("/v1/activities", opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
