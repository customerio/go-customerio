package customerio_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/customerio/go-customerio/v3"
)

const testAuditLogEntry = `{"id":9001,"timestamp":1764547200,"account_id":0,"user_id":42,"ip_addr":"203.0.113.7","object_type":"Segment","object_id":"17","version":3,"action":"Updated","data":{"id":17,"name":"VIPs"},"meta":{"source":"ui"},"changed_from":{"name":"VIP"},"changed_to":{"name":"VIPs"},"related_logs":[{"id":8990,"timestamp":1764540000,"account_id":0,"user_id":42,"ip_addr":"203.0.113.7","object_type":"Condition","object_id":"5","version":0,"action":"Created","data":{"id":5},"changed_from":null,"changed_to":{"id":5}}]}`

func wantAuditLogEntry() customerio.AuditLogEntry {
	return customerio.AuditLogEntry{
		ID:          9001,
		Timestamp:   1764547200,
		UserID:      42,
		IPAddr:      "203.0.113.7",
		ObjectType:  "Segment",
		ObjectID:    "17",
		Version:     3,
		Action:      "Updated",
		Data:        json.RawMessage(`{"id":17,"name":"VIPs"}`),
		Meta:        json.RawMessage(`{"source":"ui"}`),
		ChangedFrom: json.RawMessage(`{"name":"VIP"}`),
		ChangedTo:   json.RawMessage(`{"name":"VIPs"}`),
		RelatedLogs: []customerio.AuditLogEntry{{
			ID:          8990,
			Timestamp:   1764540000,
			UserID:      42,
			IPAddr:      "203.0.113.7",
			ObjectType:  "Condition",
			ObjectID:    "5",
			Action:      "Created",
			Data:        json.RawMessage(`{"id":5}`),
			ChangedFrom: json.RawMessage(`null`),
			ChangedTo:   json.RawMessage(`{"id":5}`),
		}},
	}
}

func TestAuditLogCallsRejectInvalidIDs(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	for _, id := range []int64{0, -1} {
		detail, err := api.GetAuditLog(ctx, id)
		checkParamError(t, err, "auditLogID")
		if detail != nil {
			t.Errorf("expected nil detail, got %#v", detail)
		}
		detail, err = api.GetAccountAuditLog(ctx, id)
		checkParamError(t, err, "auditLogID")
		if detail != nil {
			t.Errorf("expected nil detail, got %#v", detail)
		}
	}
}

func TestListAuditLogs(t *testing.T) {
	response := `{"data":[` + testAuditLogEntry + `,{"id":9000,"timestamp":1764500000,"account_id":0,"user_id":0,"service_account_id":8,"ip_addr":"198.51.100.2","object_type":"Campaign","object_id":"3","version":1,"action":"Created","data":{"id":3}}],` +
		`"users":[{"user_id":42,"email":"teammate@example.com"},{"user_id":43,"email":"former@example.com","deleted":true}],` +
		`"service_accounts":[{"service_account_id":8,"name":"Deploy bot","account_type":"agent"}],` +
		`"pagination":{"limit":2,"sort_order":"desc","next_cursor":9000}}`
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 11, 30, 23, 59, 59, 500, time.FixedZone("EST", -5*60*60))
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/audit_logs", url.Values{
			"limit":              {"2"},
			"sort_order":         {"desc"},
			"cursor":             {"9100"},
			"user_id":            {"42"},
			"service_account_id": {"8"},
			"ip_addr":            {"203.0."},
			"start_time":         {"2026-11-01T00:00:00Z"},
			"end_time":           {"2026-11-30T23:59:59-05:00"},
			"object_type":        {"CampaignAction"},
			"object_id":          {"12"},
			"action":             {"updated"},
			"attribute_name":     {"name"},
			"campaign_id":        {"3"},
			"campaign_type":      {"triggered_broadcast"},
		})
	})
	defer srv.Close()

	page, err := api.ListAuditLogs(context.Background(), customerio.AuditLogsOptions{
		Limit:            2,
		SortOrder:        "desc",
		Cursor:           9100,
		UserID:           42,
		ServiceAccountID: 8,
		IPAddr:           "203.0.",
		StartTime:        start,
		EndTime:          end,
		ObjectType:       "CampaignAction",
		ObjectID:         "12",
		Action:           "updated",
		AttributeName:    "name",
		CampaignID:       3,
		CampaignType:     "triggered_broadcast",
	})
	if err != nil {
		t.Fatal(err)
	}
	serviceAccountID := 8
	want := &customerio.AuditLogPage{
		Entries: []customerio.AuditLogEntry{
			wantAuditLogEntry(),
			{
				ID:               9000,
				Timestamp:        1764500000,
				ServiceAccountID: &serviceAccountID,
				IPAddr:           "198.51.100.2",
				ObjectType:       "Campaign",
				ObjectID:         "3",
				Version:          1,
				Action:           "Created",
				Data:             json.RawMessage(`{"id":3}`),
			},
		},
		Users: []customerio.AuditLogUser{
			{UserID: 42, Email: "teammate@example.com"},
			{UserID: 43, Email: "former@example.com", Deleted: true},
		},
		ServiceAccounts: []customerio.AuditLogServiceAccount{
			{ServiceAccountID: 8, Name: "Deploy bot", AccountType: "agent"},
		},
		Pagination: customerio.AuditLogPagination{Limit: 2, SortOrder: "desc", NextCursor: 9000},
	}
	if !reflect.DeepEqual(page, want) {
		t.Errorf("want %#v got %#v", want, page)
	}
}

func TestListAuditLogsDefaults(t *testing.T) {
	response := `{"data":[],"users":[],"pagination":{"limit":20,"sort_order":"desc","next_cursor":0}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/audit_logs", nil)
	})
	defer srv.Close()

	page, err := api.ListAuditLogs(context.Background(), customerio.AuditLogsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Entries) != 0 || page.ServiceAccounts != nil {
		t.Errorf("expected an empty page, got %#v", page)
	}
	if want := (customerio.AuditLogPagination{Limit: 20, SortOrder: "desc"}); page.Pagination != want {
		t.Errorf("want %#v got %#v", want, page.Pagination)
	}
}

func TestListAuditLogsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusBadRequest, `{"errors":[{"detail":"Invalid start_time, must be RFC3339 format","status":"400"}]}`, nil)
	defer srv.Close()

	page, err := api.ListAuditLogs(context.Background(), customerio.AuditLogsOptions{})
	checkStatusError(t, err, http.StatusBadRequest)
	if page != nil {
		t.Errorf("expected nil page, got %#v", page)
	}
}

func TestGetAuditLog(t *testing.T) {
	response := `{"data":` + testAuditLogEntry + `,"user":{"user_id":42,"email":"teammate@example.com"}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/audit_logs/9001", nil)
	})
	defer srv.Close()

	detail, err := api.GetAuditLog(context.Background(), 9001)
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.AuditLogDetail{
		Entry: wantAuditLogEntry(),
		User:  &customerio.AuditLogUser{UserID: 42, Email: "teammate@example.com"},
	}
	if !reflect.DeepEqual(detail, want) {
		t.Errorf("want %#v got %#v", want, detail)
	}
}

func TestGetAuditLogError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"audit log not found","status":"404"}]}`, nil)
	defer srv.Close()

	detail, err := api.GetAuditLog(context.Background(), 1)
	checkStatusError(t, err, http.StatusNotFound)
	if detail != nil {
		t.Errorf("expected nil detail, got %#v", detail)
	}
}

func TestListAccountAuditLogs(t *testing.T) {
	response := `{"data":[{"id":77,"timestamp":1764547200,"account_id":5,"user_id":0,"ip_addr":"192.0.2.1","object_type":"FailedLogin","object_id":"42","version":0,"action":"Created","data":{"login_method":"password","reason":"invalid_password","user_agent":"curl"}}],` +
		`"users":[],"pagination":{"limit":1,"sort_order":"asc","next_cursor":77}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/account/audit_logs", url.Values{
			"limit":              {"1"},
			"sort_order":         {"asc"},
			"cursor":             {"76"},
			"user_id":            {"42"},
			"service_account_id": {"8"},
			"ip_addr":            {"192.0.2."},
			"start_time":         {"2026-11-01T00:00:00Z"},
			"end_time":           {"2026-11-02T00:00:00Z"},
			"object_type":        {"FailedLogin"},
			"object_id":          {"42"},
			"action":             {"created"},
			"attribute_name":     {"reason"},
		})
	})
	defer srv.Close()

	page, err := api.ListAccountAuditLogs(context.Background(), customerio.AccountAuditLogsOptions{
		Limit:            1,
		SortOrder:        "asc",
		Cursor:           76,
		UserID:           42,
		ServiceAccountID: 8,
		IPAddr:           "192.0.2.",
		StartTime:        time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		EndTime:          time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC),
		ObjectType:       "FailedLogin",
		ObjectID:         "42",
		Action:           "created",
		AttributeName:    "reason",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.AuditLogPage{
		Entries: []customerio.AuditLogEntry{{
			ID:         77,
			Timestamp:  1764547200,
			AccountID:  5,
			IPAddr:     "192.0.2.1",
			ObjectType: "FailedLogin",
			ObjectID:   "42",
			Action:     "Created",
			Data:       json.RawMessage(`{"login_method":"password","reason":"invalid_password","user_agent":"curl"}`),
		}},
		Users:      []customerio.AuditLogUser{},
		Pagination: customerio.AuditLogPagination{Limit: 1, SortOrder: "asc", NextCursor: 77},
	}
	if !reflect.DeepEqual(page, want) {
		t.Errorf("want %#v got %#v", want, page)
	}
}

func TestListAccountAuditLogsDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"data":[],"users":[],"pagination":{"limit":20,"sort_order":"desc","next_cursor":0}}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/account/audit_logs", nil)
	})
	defer srv.Close()

	if _, err := api.ListAccountAuditLogs(context.Background(), customerio.AccountAuditLogsOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestListAccountAuditLogsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusForbidden, `{"errors":[{"detail":"needs a key created with the read:audit scope","status":"403"}]}`, nil)
	defer srv.Close()

	page, err := api.ListAccountAuditLogs(context.Background(), customerio.AccountAuditLogsOptions{})
	checkStatusError(t, err, http.StatusForbidden)
	if page != nil {
		t.Errorf("expected nil page, got %#v", page)
	}
}

func TestGetAccountAuditLog(t *testing.T) {
	response := `{"data":{"id":77,"timestamp":1764547200,"account_id":5,"user_id":0,"service_account_id":8,"ip_addr":"192.0.2.1","object_type":"ApiKey","object_id":"4","version":0,"action":"Deleted"},"service_account":{"service_account_id":8,"name":"Old bot","account_type":"agent","deleted":true}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/account/audit_logs/77", nil)
	})
	defer srv.Close()

	detail, err := api.GetAccountAuditLog(context.Background(), 77)
	if err != nil {
		t.Fatal(err)
	}
	serviceAccountID := 8
	want := &customerio.AuditLogDetail{
		Entry: customerio.AuditLogEntry{
			ID:               77,
			Timestamp:        1764547200,
			AccountID:        5,
			ServiceAccountID: &serviceAccountID,
			IPAddr:           "192.0.2.1",
			ObjectType:       "ApiKey",
			ObjectID:         "4",
			Action:           "Deleted",
		},
		ServiceAccount: &customerio.AuditLogServiceAccount{ServiceAccountID: 8, Name: "Old bot", AccountType: "agent", Deleted: true},
	}
	if !reflect.DeepEqual(detail, want) {
		t.Errorf("want %#v got %#v", want, detail)
	}
}

func TestGetAccountAuditLogError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusForbidden, `{"errors":[{"detail":"needs a key created with the read:audit scope","status":"403"}]}`, nil)
	defer srv.Close()

	detail, err := api.GetAccountAuditLog(context.Background(), 77)
	checkStatusError(t, err, http.StatusForbidden)
	if detail != nil {
		t.Errorf("expected nil detail, got %#v", detail)
	}
}
