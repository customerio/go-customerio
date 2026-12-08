package customerio

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"time"
)

// AuditLogEntry is one change recorded in an audit log. It is returned by
// ListAuditLogs, GetAuditLog, ListAccountAuditLogs and GetAccountAuditLog.
type AuditLogEntry struct {
	// ID identifies the entry. Use it as a Cursor to page through results.
	ID int64 `json:"id"`
	// Timestamp is when the change happened, as a unix timestamp in seconds.
	Timestamp int64 `json:"timestamp"`
	// AccountID is the account the change belongs to. It is 0 on workspace
	// audit log entries, which belong to the workspace your key is for.
	AccountID int `json:"account_id"`
	// UserID is the team member who made the change, matching a UserID in
	// the page's Users. It is 0 when no signed-in team member made the
	// change, like a failed sign-in.
	UserID int `json:"user_id"`
	// ServiceAccountID is the service account that made the change, if any.
	// It is nil when none did.
	ServiceAccountID *int `json:"service_account_id"`
	// IPAddr is the IP address the change came from.
	IPAddr string `json:"ip_addr"`
	// ObjectType is the kind of object that changed, like "Segment", "User"
	// or "FailedLogin".
	ObjectType string `json:"object_type"`
	// ObjectID identifies the object that changed. For a "FailedLogin"
	// entry, this is the team member whose sign-in failed.
	ObjectID string `json:"object_id"`
	// Version is the object's version number after the change. For objects
	// that keep one, like segments and automations, it generally goes up as
	// the object changes, but some updates don't change it, so use ID to
	// put an object's entries in order. It is 0 on entries that don't
	// record a version.
	Version int `json:"version"`
	// Action is the kind of change, like "Created", "Updated" or "Deleted".
	Action string `json:"action"`
	// Data is the object as it was saved after the change, as raw JSON. Its
	// shape depends on ObjectType.
	Data json.RawMessage `json:"data"`
	// Meta holds the request details recorded with the change, as raw JSON.
	Meta json.RawMessage `json:"meta"`
	// ChangedFrom holds, for an update, the values of the fields that
	// changed, before the change, as raw JSON. It is empty or the JSON
	// literal null when there are none.
	ChangedFrom json.RawMessage `json:"changed_from"`
	// ChangedTo holds, for an update, the values of the fields that
	// changed, after the change, as raw JSON. It is empty or the JSON
	// literal null when there are none.
	ChangedTo json.RawMessage `json:"changed_to"`
	// RelatedLogs holds, on a "Segment" entry, the latest "Condition" entry
	// for each of the segment's conditions, and the latest "EventType" entry
	// for each event those conditions name, from before the segment
	// changed. Each has its own ChangedFrom and ChangedTo, so you can see
	// the segment's rules as they were at the time. It is nil on other
	// entries.
	RelatedLogs []AuditLogEntry `json:"related_logs"`
}

// AuditLogUser is a team member named in audit log entries.
type AuditLogUser struct {
	// UserID is the team member's ID.
	UserID int `json:"user_id"`
	// Email is the team member's email address.
	Email string `json:"email"`
	// Deleted reports whether the team member was removed from the account.
	Deleted bool `json:"deleted"`
}

// AuditLogServiceAccount is a service account named in audit log entries.
type AuditLogServiceAccount struct {
	// ServiceAccountID is the service account's ID.
	ServiceAccountID int `json:"service_account_id"`
	// Name is the service account's name.
	Name string `json:"name"`
	// AccountType is the kind of service account.
	AccountType string `json:"account_type"`
	// Deleted reports whether the service account was deleted.
	Deleted bool `json:"deleted"`
}

// AuditLogPagination describes a page of audit log entries.
type AuditLogPagination struct {
	// Limit is the number of entries per page. If you asked for more than
	// 100, it is 100.
	Limit int `json:"limit"`
	// SortOrder is the order of the results: "desc" or "asc".
	SortOrder string `json:"sort_order"`
	// NextCursor is the Cursor for the next page. It is 0 on the last page,
	// which can still hold entries.
	NextCursor int64 `json:"next_cursor"`
}

// AuditLogPage is one page of audit log entries. It is returned by
// ListAuditLogs and ListAccountAuditLogs.
type AuditLogPage struct {
	// Entries holds the audit log entries on this page.
	Entries []AuditLogEntry `json:"data"`
	// Users holds the team members named in Entries, with their email
	// addresses.
	Users []AuditLogUser `json:"users"`
	// ServiceAccounts holds the service accounts named in Entries. It is nil
	// when Entries names none.
	ServiceAccounts []AuditLogServiceAccount `json:"service_accounts"`
	// Pagination describes the page. Pass Pagination.NextCursor as the
	// Cursor option to get the next page.
	Pagination AuditLogPagination `json:"pagination"`
}

// AuditLogDetail is one audit log entry with the team member or service
// account that made the change. It is returned by GetAuditLog and
// GetAccountAuditLog.
type AuditLogDetail struct {
	// Entry is the audit log entry. For an update, it includes the fields
	// that changed.
	Entry AuditLogEntry `json:"data"`
	// User is the team member who made the change. It is nil when no team
	// member did.
	User *AuditLogUser `json:"user"`
	// ServiceAccount is the service account that made the change. It is nil
	// when no service account did.
	ServiceAccount *AuditLogServiceAccount `json:"service_account"`
}

// AccountAuditLogsOptions filters and pages ListAccountAuditLogs. The zero
// value returns the first page, newest first, with the API's defaults; a
// zero field is not sent.
type AccountAuditLogsOptions struct {
	// Limit is the number of entries to return, up to 100. If you ask for
	// more, you get 100. The API's default is 20.
	Limit int
	// SortOrder is the order of the results. "desc", the API's default,
	// returns the newest entries first. Use "asc" to poll for new entries:
	// pass the ID of the last entry you received as Cursor to get only the
	// entries after it.
	SortOrder string
	// Cursor is an audit log entry ID. It returns the entries after it when
	// SortOrder is "asc", or before it when SortOrder is "desc". Pass the
	// Pagination.NextCursor of your previous page to get the next page.
	Cursor int64
	// UserID returns entries for actions taken by this team member.
	UserID int
	// ServiceAccountID returns entries for actions taken by this service
	// account.
	ServiceAccountID int
	// IPAddr returns entries from IP addresses that start with this value.
	IPAddr string
	// StartTime returns entries at or after this time. It is sent in RFC
	// 3339 format, to the second. If the time is earlier than your plan's
	// audit log history, results start at the earliest entry your plan
	// includes.
	StartTime time.Time
	// EndTime returns entries at or before this time. It is sent in RFC
	// 3339 format, to the second.
	EndTime time.Time
	// ObjectType returns entries for one kind of object, using the names in
	// the ObjectType field of each entry, like "Segment" or "User".
	ObjectType string
	// ObjectID returns entries for one object. Requires ObjectType.
	ObjectID string
	// Action returns entries for one kind of change: "created", "updated"
	// or "deleted". Requires ObjectType or ObjectID.
	Action string
	// AttributeName returns entries where this field changed. Requires
	// ObjectType or ObjectID.
	AttributeName string
}

func (o AccountAuditLogsOptions) values() url.Values {
	q := url.Values{}
	if o.Limit != 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.SortOrder != "" {
		q.Set("sort_order", o.SortOrder)
	}
	if o.Cursor != 0 {
		q.Set("cursor", strconv.FormatInt(o.Cursor, 10))
	}
	if o.UserID != 0 {
		q.Set("user_id", strconv.Itoa(o.UserID))
	}
	if o.ServiceAccountID != 0 {
		q.Set("service_account_id", strconv.Itoa(o.ServiceAccountID))
	}
	if o.IPAddr != "" {
		q.Set("ip_addr", o.IPAddr)
	}
	if !o.StartTime.IsZero() {
		q.Set("start_time", o.StartTime.Format(time.RFC3339))
	}
	if !o.EndTime.IsZero() {
		q.Set("end_time", o.EndTime.Format(time.RFC3339))
	}
	if o.ObjectType != "" {
		q.Set("object_type", o.ObjectType)
	}
	if o.ObjectID != "" {
		q.Set("object_id", o.ObjectID)
	}
	if o.Action != "" {
		q.Set("action", o.Action)
	}
	if o.AttributeName != "" {
		q.Set("attribute_name", o.AttributeName)
	}
	return q
}

// AuditLogsOptions filters and pages ListAuditLogs. It has the fields of
// AccountAuditLogsOptions plus the two campaign filters. The zero value
// returns the first page, newest first, with the API's defaults; a zero
// field is not sent.
type AuditLogsOptions struct {
	// Limit is the number of entries to return, up to 100. If you ask for
	// more, you get 100. The API's default is 20.
	Limit int
	// SortOrder is the order of the results. "desc", the API's default,
	// returns the newest entries first. Use "asc" to poll for new entries:
	// pass the ID of the last entry you received as Cursor to get only the
	// entries after it.
	SortOrder string
	// Cursor is an audit log entry ID. It returns the entries after it when
	// SortOrder is "asc", or before it when SortOrder is "desc". Pass the
	// Pagination.NextCursor of your previous page to get the next page.
	Cursor int64
	// UserID returns entries for actions taken by this team member.
	UserID int
	// ServiceAccountID returns entries for actions taken by this service
	// account.
	ServiceAccountID int
	// IPAddr returns entries from IP addresses that start with this value.
	IPAddr string
	// StartTime returns entries at or after this time. It is sent in RFC
	// 3339 format, to the second. If the time is earlier than your plan's
	// audit log history, results start at the earliest entry your plan
	// includes.
	StartTime time.Time
	// EndTime returns entries at or before this time. It is sent in RFC
	// 3339 format, to the second.
	EndTime time.Time
	// ObjectType returns entries for one kind of object, using the names in
	// the ObjectType field of each entry, like "Segment" or "User".
	ObjectType string
	// ObjectID returns entries for one object. Requires ObjectType.
	ObjectID string
	// Action returns entries for one kind of change: "created", "updated"
	// or "deleted". Requires ObjectType or ObjectID.
	Action string
	// AttributeName returns entries where this field changed. Requires
	// ObjectType or ObjectID.
	AttributeName string
	// CampaignID returns entries for the actions in one automation.
	// Requires ObjectType "CampaignAction".
	CampaignID int
	// CampaignType returns only API-triggered broadcasts
	// ("triggered_broadcast"), or excludes them
	// ("exclude_triggered_broadcast"). Requires ObjectType "Campaign".
	CampaignType string
}

func (o AuditLogsOptions) values() url.Values {
	q := AccountAuditLogsOptions{
		Limit:            o.Limit,
		SortOrder:        o.SortOrder,
		Cursor:           o.Cursor,
		UserID:           o.UserID,
		ServiceAccountID: o.ServiceAccountID,
		IPAddr:           o.IPAddr,
		StartTime:        o.StartTime,
		EndTime:          o.EndTime,
		ObjectType:       o.ObjectType,
		ObjectID:         o.ObjectID,
		Action:           o.Action,
		AttributeName:    o.AttributeName,
	}.values()
	if o.CampaignID != 0 {
		q.Set("campaign_id", strconv.Itoa(o.CampaignID))
	}
	if o.CampaignType != "" {
		q.Set("campaign_type", o.CampaignType)
	}
	return q
}

// ListAuditLogs lists the activity in the workspace your key belongs to,
// like changes to automations, segments and imports, by sending a GET to
// /v1/audit_logs. It returns one page, newest first by default; page with
// opts.Cursor set to the previous page's Pagination.NextCursor. To collect
// logs from several workspaces, use a key from each one. Entries include the
// IP address of each change and the email address of each team member named.
// Results cover the audit log history your plan includes. On large
// workspaces, filter by opts.ObjectType and page with opts.Cursor rather
// than raising opts.Limit.
func (c *APIClient) ListAuditLogs(ctx context.Context, opts AuditLogsOptions) (*AuditLogPage, error) {
	var resp AuditLogPage
	if err := c.doBroadcastRequest(ctx, withQuery("/v1/audit_logs", opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetAuditLog reads one audit log entry from the workspace your key belongs
// to, by sending a GET to /v1/audit_logs/{id}. For an update, the entry
// includes the fields that changed.
func (c *APIClient) GetAuditLog(ctx context.Context, auditLogID int64) (*AuditLogDetail, error) {
	if auditLogID <= 0 {
		return nil, ParamError{Param: "auditLogID"}
	}

	var resp AuditLogDetail
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/audit_logs/%d", auditLogID), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListAccountAuditLogs lists account-wide activity: sign-ins and failed
// sign-ins, team members, roles, API keys and single sign-on (SSO) settings,
// by sending a GET to /v1/account/audit_logs. It pages like ListAuditLogs.
//
// It requires an audit log key, which an account admin creates, and works
// only while the team member who created the key is an account admin. Other
// App API keys get a 403, a *CustomerIOError.
func (c *APIClient) ListAccountAuditLogs(ctx context.Context, opts AccountAuditLogsOptions) (*AuditLogPage, error) {
	var resp AuditLogPage
	if err := c.doBroadcastRequest(ctx, withQuery("/v1/account/audit_logs", opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetAccountAuditLog reads one account audit log entry, by sending a GET to
// /v1/account/audit_logs/{id}. For an update, the entry includes the fields
// that changed. Like ListAccountAuditLogs, it requires an audit log key;
// other App API keys get a 403, a *CustomerIOError.
func (c *APIClient) GetAccountAuditLog(ctx context.Context, auditLogID int64) (*AuditLogDetail, error) {
	if auditLogID <= 0 {
		return nil, ParamError{Param: "auditLogID"}
	}

	var resp AuditLogDetail
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/account/audit_logs/%d", auditLogID), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
