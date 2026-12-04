package customerio_test

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestGetBroadcastMessagesRejectsInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	_, err := api.GetBroadcastMessages(ctx, 0, customerio.BroadcastMessagesOptions{})
	checkParamError(t, err, "broadcastID")
}

func TestGetBroadcastMessages(t *testing.T) {
	response := `{"messages":[{"id":"dgOq6QWq6QUDAAF2","deduplicate_id":"dgOq6QWq6QUDAAF2:1609957872","customer_id":"42","customer_identifiers":{"id":"42","email":null,"cio_id":"03000001"},"recipient":"person@example.com","subject":"Hello","metrics":{"sent":1609957832,"delivered":1609957872},"created":1609957805,"failure_message":null,"campaign_id":null,"action_id":96,"parent_action_id":null,"newsletter_id":null,"content_id":null,"broadcast_id":2,"trigger_id":5,"trigger_event_id":null,"forgotten":false,"type":"email","tracked_responses":{"cool-button":{"id":1,"ts":1715769600}}}],"next":"MDox"}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/broadcasts/2/messages", url.Values{
			"start":                 {"MDow"},
			"limit":                 {"10"},
			"metric":                {"delivered"},
			"type":                  {"email"},
			"start_ts":              {"1609900000"},
			"end_ts":                {"1609999999"},
			"get_tracked_responses": {"true"},
		})
	})
	defer srv.Close()

	page, err := api.GetBroadcastMessages(context.Background(), 2, customerio.BroadcastMessagesOptions{
		Start:               "MDow",
		Limit:               10,
		Metric:              "delivered",
		Type:                "email",
		StartTS:             1609900000,
		EndTS:               1609999999,
		GetTrackedResponses: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "MDox" || len(page.Messages) != 1 {
		t.Fatalf("unexpected page: %#v", page)
	}
	m := page.Messages[0]
	if m.ID != "dgOq6QWq6QUDAAF2" || m.Type != "email" || m.Created != 1609957805 || m.Recipient != "person@example.com" {
		t.Errorf("unexpected delivery: %#v", m)
	}
	if m.CustomerID == nil || *m.CustomerID != "42" {
		t.Errorf("expected customer_id 42, got %v", m.CustomerID)
	}
	if m.CustomerIdentifiers == nil || m.CustomerIdentifiers.ID == nil || *m.CustomerIdentifiers.ID != "42" || m.CustomerIdentifiers.Email != nil || m.CustomerIdentifiers.CioID != "03000001" {
		t.Errorf("unexpected identifiers: %#v", m.CustomerIdentifiers)
	}
	if m.ActionID == nil || *m.ActionID != 96 || m.BroadcastID == nil || *m.BroadcastID != 2 || m.CampaignID != nil || m.FailureMessage != nil {
		t.Errorf("unexpected source ids: %#v", m)
	}
	if m.TriggerID == nil || *m.TriggerID != 5 {
		t.Errorf("expected trigger_id 5, got %v", m.TriggerID)
	}
	if !reflect.DeepEqual(m.Metrics, map[string]int64{"sent": 1609957832, "delivered": 1609957872}) {
		t.Errorf("unexpected metrics: %#v", m.Metrics)
	}
	if !reflect.DeepEqual(m.TrackedResponses, map[string]customerio.TrackedResponse{"cool-button": {ID: 1, TS: 1715769600}}) {
		t.Errorf("unexpected tracked responses: %#v", m.TrackedResponses)
	}
}
