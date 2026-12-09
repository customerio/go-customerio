package customerio

import (
	"context"
	"net/url"
)

// ListOptoutsOptions filters and pages ListOptouts. The zero value returns
// the first page of everyone opted out of any sender, with the API's default
// page size.
type ListOptoutsOptions struct {
	// From returns only the people opted out of this sender, on any
	// channel: for SMS a sender phone number (E.164), an alphanumeric sender
	// ID or a messaging-service SID; for WhatsApp the sender phone number.
	From string
	// Start is the Next value of the previous page.
	Start string
	// Limit is the most people to return on a page. The API defaults to 100
	// and allows at most 1000.
	Limit int
}

func (o ListOptoutsOptions) values() url.Values {
	q := url.Values{}
	if o.From != "" {
		q.Set("from", o.From)
	}
	setPage(q, o.Start, o.Limit)
	return q
}

// OptedOutPerson is one person in an OptoutPage and the senders they have
// opted out of.
type OptedOutPerson struct {
	// CustomerID is the person's ID. Empty for a person without one.
	CustomerID string `json:"customer_id"`
	// CioID is the person's cio_id, the same value as CustomerIdentifiers.CioID.
	CioID string `json:"cio_id"`
	// Optouts holds the senders the person has opted out of, one entry per
	// sender and channel. With ListOptoutsOptions.From set, it holds only
	// that sender.
	Optouts []CustomerOptout `json:"optouts"`
}

// OptoutPage is one page of ListOptouts.
type OptoutPage struct {
	// Optouts holds the people on this page, one entry per person.
	Optouts []OptedOutPerson `json:"optouts"`
	// Next is the Start value for the next page; empty on the last page.
	Next string `json:"next"`
}

// ListOptouts lists the people in the workspace who have opted out of a
// sender, across every opt-out channel (SMS and WhatsApp), one page at a
// time, by sending a GET to /v1/optouts. Each entry is one person with the
// senders they have opted out of. Pass the returned Next as opts.Start to read
// the next page.
func (c *APIClient) ListOptouts(ctx context.Context, opts ListOptoutsOptions) (*OptoutPage, error) {
	var resp OptoutPage
	if err := c.doBroadcastRequest(ctx, withQuery("/v1/optouts", opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
