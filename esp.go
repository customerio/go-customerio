package customerio

import (
	"context"
	"net/url"
	"strconv"
)

// SuppressionType names a list of addresses the email service provider (ESP)
// suppressed, by the reason it suppressed them. The API validates the value.
//
// Only SuppressionTypeBounces and SuppressionTypeSpamReports hold addresses,
// and only they can be written with CreateSuppression and DeleteSuppression;
// the API answers 400, a *CustomerIOError, for a write to any other type.
// ListSuppressions also accepts SuppressionTypeBlocks and
// SuppressionTypeInvalidEmails, which return no addresses.
type SuppressionType string

const (
	SuppressionTypeBlocks        SuppressionType = "blocks"
	SuppressionTypeBounces       SuppressionType = "bounces"
	SuppressionTypeSpamReports   SuppressionType = "spam_reports"
	SuppressionTypeInvalidEmails SuppressionType = "invalid_emails"
)

// Suppression is an address the ESP suppressed.
type Suppression struct {
	// Created is when the ESP suppressed the address, in Unix seconds.
	Created int64 `json:"created"`
	// Email is the suppressed address.
	Email string `json:"email"`
	// Reason is the reason for the suppression, as the ESP recorded it. It
	// is empty for a spam report.
	Reason string `json:"reason"`
	// Status is the status code for the suppression, as the ESP recorded it,
	// normally "550". It is empty for a spam report.
	Status string `json:"status"`
}

// SuppressionList holds suppressed addresses and the list they are on. It is
// returned by SearchSuppression and ListSuppressions.
type SuppressionList struct {
	// Category is the list the addresses are on: SuppressionTypeBounces or
	// SuppressionTypeSpamReports. It is empty when Suppressions is.
	Category SuppressionType `json:"category"`
	// Suppressions holds the suppressed addresses, nil when none match.
	Suppressions []Suppression `json:"suppressions"`
}

// DomainSuppressionPage is one page of the addresses suppressed on a sending
// domain. It is returned by ListDomainSuppressions.
type DomainSuppressionPage struct {
	// Category is the list the addresses are on: SuppressionTypeBounces or
	// SuppressionTypeSpamReports. It is empty when Suppressions is.
	Category SuppressionType `json:"category"`
	// Suppressions holds the suppressed addresses on this page.
	Suppressions []Suppression `json:"suppressions"`
	// Next is the Start value for the next page.
	Next string `json:"next"`
}

// SuppressionsOptions filters and pages ListSuppressions. The zero value
// returns the first page, across all sending domains, with the API's
// defaults.
type SuppressionsOptions struct {
	// Limit is the most addresses to return: up to 1000, 100 by default.
	Limit int
	// Offset is the number of addresses to skip.
	Offset int
	// Domain limits the addresses to one sending domain, such as
	// "mail.example.com".
	Domain string
}

func (o SuppressionsOptions) values() url.Values {
	q := url.Values{}
	if o.Limit != 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Offset != 0 {
		q.Set("offset", strconv.Itoa(o.Offset))
	}
	if o.Domain != "" {
		q.Set("domain", o.Domain)
	}
	return q
}

// DomainSuppressionsOptions filters and pages ListDomainSuppressions. The
// zero value returns the first page with the API's defaults.
type DomainSuppressionsOptions struct {
	// Limit is the most addresses to return on a page: up to 1000, 100 by
	// default.
	Limit int
	// Email limits the result to one address. The page then holds at most
	// one suppression and Start does not apply.
	Email string
	// Start is the Next value of the previous page.
	Start string
}

func (o DomainSuppressionsOptions) values() url.Values {
	q := url.Values{}
	setPage(q, o.Start, o.Limit)
	if o.Email != "" {
		q.Set("email", o.Email)
	}
	return q
}

// SearchSuppression looks up whether, and why, the ESP suppressed an address,
// by sending a GET to /v1/esp/search_suppression/{email}. It checks the
// bounces and spam reports on all of the workspace's sending domains. When
// the address isn't suppressed, the returned list has no Category and nil
// Suppressions.
func (c *APIClient) SearchSuppression(ctx context.Context, email string) (*SuppressionList, error) {
	if email == "" {
		return nil, ParamError{Param: "email"}
	}

	var resp SuppressionList
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/esp/search_suppression/%s", email), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListSuppressions lists the addresses the ESP suppressed for one reason, by
// sending a GET to /v1/esp/suppression/{type}. Page with opts.Offset. An
// address can be suppressed on more than one sending domain, so with several
// domains, read one at a time with opts.Domain. For a large list,
// ListDomainSuppressions is faster.
func (c *APIClient) ListSuppressions(ctx context.Context, suppressionType SuppressionType, opts SuppressionsOptions) (*SuppressionList, error) {
	if suppressionType == "" {
		return nil, ParamError{Param: "suppressionType"}
	}

	var resp SuppressionList
	path := withQuery(formatPath("/v1/esp/suppression/%s", string(suppressionType)), opts.values())
	if err := c.doBroadcastRequest(ctx, path, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListDomainSuppressions lists the addresses the ESP suppressed for one
// reason on one sending domain, one page at a time, by sending a GET to
// /v1/esp/domains/{domain_name}/suppression/{type}. suppressionType is
// SuppressionTypeBounces or SuppressionTypeSpamReports; the API answers 400,
// a *CustomerIOError, for another type, and 404 for a domain that isn't one
// of the workspace's sending domains. Pass the returned Next as opts.Start to
// read the next page; a page with no suppressions is the end.
func (c *APIClient) ListDomainSuppressions(ctx context.Context, domainName string, suppressionType SuppressionType, opts DomainSuppressionsOptions) (*DomainSuppressionPage, error) {
	if domainName == "" {
		return nil, ParamError{Param: "domainName"}
	}
	if suppressionType == "" {
		return nil, ParamError{Param: "suppressionType"}
	}

	var resp DomainSuppressionPage
	path := withQuery(formatPath("/v1/esp/domains/%s/suppression/%s", domainName, string(suppressionType)), opts.values())
	if err := c.doBroadcastRequest(ctx, path, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateSuppression suppresses an address at the ESP, on every sending
// domain, by sending a POST to /v1/esp/suppression/{type}/{email}.
// suppressionType is SuppressionTypeBounces or SuppressionTypeSpamReports.
// The address is suppressed only at the ESP, not in Customer.io: the person
// stays in the workspace, but the ESP blocks email to the address.
func (c *APIClient) CreateSuppression(ctx context.Context, suppressionType SuppressionType, email string) error {
	if suppressionType == "" {
		return ParamError{Param: "suppressionType"}
	}
	if email == "" {
		return ParamError{Param: "email"}
	}

	return c.sendBroadcastRequest(ctx, "POST", formatPath("/v1/esp/suppression/%s/%s", string(suppressionType), email), nil, nil)
}

// DeleteSuppression removes an address from one of the ESP's suppression
// lists by sending a DELETE to /v1/esp/suppression/{type}/{email}.
// suppressionType is SuppressionTypeBounces or SuppressionTypeSpamReports.
// Removing an address that isn't on the list succeeds.
func (c *APIClient) DeleteSuppression(ctx context.Context, suppressionType SuppressionType, email string) error {
	if suppressionType == "" {
		return ParamError{Param: "suppressionType"}
	}
	if email == "" {
		return ParamError{Param: "email"}
	}

	return c.sendBroadcastRequest(ctx, "DELETE", formatPath("/v1/esp/suppression/%s/%s", string(suppressionType), email), nil, nil)
}
