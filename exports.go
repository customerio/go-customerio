package customerio

import "context"

// Export describes an export of people or delivery data. It is returned by
// ListExports, GetExport, CreateCustomersExport and CreateDeliveriesExport.
type Export struct {
	// ID identifies the export.
	ID int `json:"id"`
	// UserID is the user who created the export.
	UserID int `json:"user_id"`
	// UserEmail is the email of the user who created the export.
	UserEmail string `json:"user_email"`
	// Total is the number of entries in the export. It is 0 until the export
	// is done.
	Total int `json:"total"`
	// DeduplicateID identifies this version of the export.
	DeduplicateID string `json:"deduplicate_id"`
	// Type is the kind of data in the export: "customers" or "deliveries".
	Type string `json:"type"`
	// Failed is true when the export was unsuccessful.
	Failed bool `json:"failed"`
	// Status is "done" when the export can be downloaded with DownloadExport,
	// "pending" while it is not ready yet, and "failed" when it failed and
	// will never be downloadable.
	Status string `json:"status"`
	// Description describes the export.
	Description string `json:"description"`
	// Downloads counts how many times the export has been downloaded.
	Downloads int `json:"downloads"`
	// CreatedAt and UpdatedAt are unix timestamps in seconds.
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`
}

// ExportDownload is the answer of DownloadExport.
type ExportDownload struct {
	// URL is a signed link to the export's file. It expires after 15
	// minutes; call DownloadExport again for a new one.
	URL string `json:"url"`
}

// CreateCustomersExportRequest describes the people to export with
// CreateCustomersExport.
type CreateCustomersExportRequest struct {
	// Filters is the required audience filter: the JSON filter object
	// SearchCustomers takes, such as {"and": [{"segment": {"id": 4}},
	// {"attribute": {"field": "plan", "operator": "eq", "value": "pro"}}]}.
	Filters map[string]any `json:"filters"`
	// Attributes are optional profile attributes to add to the export as
	// extra columns. Nil or empty is not sent.
	Attributes []string `json:"attributes,omitempty"`
}

// CreateDeliveriesExportRequest describes the deliveries to export with
// CreateDeliveriesExport. Every field is optional, and fields left at their
// zero value are not sent.
//
// Set at most one of ActionID, CampaignID, TemplateID, NewsletterID and
// TransactionalMessageID. With none, the export holds every delivery in the
// time range. When several are set, only the first in this order counts:
// ActionID, CampaignID, TemplateID, NewsletterID, TransactionalMessageID.
type CreateDeliveriesExportRequest struct {
	// NewsletterID exports the deliveries of a newsletter (one-time send).
	NewsletterID int `json:"newsletter_id,omitempty"`
	// CampaignID exports the deliveries of a campaign (automation).
	CampaignID int `json:"campaign_id,omitempty"`
	// ActionID exports the deliveries of one campaign or newsletter action.
	ActionID int `json:"action_id,omitempty"`
	// TemplateID exports the deliveries of one message template (content).
	TemplateID int `json:"template_id,omitempty"`
	// TransactionalMessageID exports the deliveries of a transactional
	// message.
	TransactionalMessageID int `json:"transactional_message_id,omitempty"`
	// Start and End limit the export to deliveries created in this range, as
	// unix timestamps in seconds. Without them the export holds the last 6
	// months, or every delivery of a newsletter when NewsletterID is set. A
	// range longer than 1 year is refused with a 400.
	Start int64 `json:"start,omitempty"`
	End   int64 `json:"end,omitempty"`
	// Attributes are optional profile attributes to add to the export as
	// extra columns. Event and trigger properties can't be included.
	Attributes []string `json:"attributes,omitempty"`
	// Metric exports only deliveries that reached this metric, such as
	// "sent", "delivered", "opened", "clicked" or "bounced".
	Metric string `json:"metric,omitempty"`
	// Drafts, when true, exports drafts (messages not sent yet) instead of
	// sent messages: drafts only, not both.
	Drafts bool `json:"drafts,omitempty"`
}

// exportEnvelope is the wire shape of the calls that answer with one export.
type exportEnvelope struct {
	Export Export `json:"export"`
}

// ListExports lists the workspace's recent exports by sending a GET to
// /v1/exports. It returns nil when there are none.
func (c *APIClient) ListExports(ctx context.Context) ([]Export, error) {
	var resp struct {
		Exports []Export `json:"exports"`
	}
	if err := c.doBroadcastRequest(ctx, "/v1/exports", &resp); err != nil {
		return nil, err
	}
	return resp.Exports, nil
}

// GetExport reads one export by sending a GET to /v1/exports/{id}. Use it to
// follow an export until its Status is "done".
func (c *APIClient) GetExport(ctx context.Context, exportID int) (*Export, error) {
	if exportID <= 0 {
		return nil, ParamError{Param: "exportID"}
	}

	var resp exportEnvelope
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/exports/%d", exportID), &resp); err != nil {
		return nil, err
	}
	return &resp.Export, nil
}

// DownloadExport returns a signed link to an export's file by sending a GET
// to /v1/exports/{id}/download. It does not fetch the file. The link expires
// after 15 minutes. An export that is not done yet is answered with a 404,
// and one whose file has expired with a 410, both returned as a
// *CustomerIOError.
func (c *APIClient) DownloadExport(ctx context.Context, exportID int) (*ExportDownload, error) {
	if exportID <= 0 {
		return nil, ParamError{Param: "exportID"}
	}

	var resp ExportDownload
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/exports/%d/download", exportID), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateCustomersExport starts an export of the people matching a filter by
// sending a POST to /v1/exports/customers. The export runs in the
// background: follow it with GetExport, then fetch it with DownloadExport.
func (c *APIClient) CreateCustomersExport(ctx context.Context, req *CreateCustomersExportRequest) (*Export, error) {
	if req == nil {
		return nil, ParamError{Param: "req"}
	}
	if len(req.Filters) == 0 {
		return nil, ParamError{Param: "Filters"}
	}

	var resp exportEnvelope
	if err := c.sendBroadcastRequest(ctx, "POST", "/v1/exports/customers", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Export, nil
}

// CreateDeliveriesExport starts an export of message deliveries by sending a
// POST to /v1/exports/deliveries. A nil req is the same as an empty one: every
// delivery of the last 6 months. The export runs in the background: follow it
// with GetExport, then fetch it with DownloadExport.
func (c *APIClient) CreateDeliveriesExport(ctx context.Context, req *CreateDeliveriesExportRequest) (*Export, error) {
	if req == nil {
		req = &CreateDeliveriesExportRequest{}
	}

	var resp exportEnvelope
	if err := c.sendBroadcastRequest(ctx, "POST", "/v1/exports/deliveries", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Export, nil
}
