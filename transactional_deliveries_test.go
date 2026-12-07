package customerio_test

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestGetTransactionalMessageDeliveriesRejectsInvalidParams(t *testing.T) {
	api, srv := transactionalAPIServerNeverCalled(t)
	defer srv.Close()

	_, err := api.GetTransactionalMessageDeliveries(context.Background(), 0, customerio.TransactionalDeliveriesOptions{})
	checkParamError(t, err, "transactionalID")
}

func TestGetTransactionalMessageDeliveries(t *testing.T) {
	response := `{"messages":[{"id":"dgOq6QWq6QUDAAF2","deduplicate_id":"dgOq6QWq6QUDAAF2:1609957872","customer_id":"42","customer_identifiers":{"id":"42","email":"person@example.com","cio_id":"03000001"},"recipient":"person@example.com","subject":"Reset your password","metrics":{"sent":1609957832,"delivered":1609957872},"created":1609957805,"failure_message":null,"campaign_id":null,"action_id":null,"parent_action_id":null,"newsletter_id":null,"content_id":null,"broadcast_id":null,"trigger_event_id":null,"forgotten":false,"type":"email","tracked_responses":{"cool-button":{"id":1,"ts":1715769600}}}],"next":"MDox"}`
	api, srv := transactionalAPIServer(t, http.StatusOK, response, func(req *http.Request, body []byte) {
		expectTransactionalGet(t, req, body, "/v1/transactional/2/messages")
		expectQuery(t, req, url.Values{
			"start":                 {"MDow"},
			"limit":                 {"10"},
			"metric":                {"delivered"},
			"start_ts":              {"1609900000"},
			"end_ts":                {"1609999999"},
			"get_tracked_responses": {"true"},
		})
	})
	defer srv.Close()

	page, err := api.GetTransactionalMessageDeliveries(context.Background(), 2, customerio.TransactionalDeliveriesOptions{
		Start:               "MDow",
		Limit:               10,
		Metric:              "delivered",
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
	if m.ID != "dgOq6QWq6QUDAAF2" || m.Type != "email" || m.Created != 1609957805 || m.Subject != "Reset your password" {
		t.Errorf("unexpected delivery: %#v", m)
	}
	if m.CustomerIdentifiers == nil || m.CustomerIdentifiers.Email == nil || *m.CustomerIdentifiers.Email != "person@example.com" {
		t.Errorf("unexpected identifiers: %#v", m.CustomerIdentifiers)
	}
	if m.ActionID != nil || m.BroadcastID != nil || m.CampaignID != nil || m.NewsletterID != nil || m.TriggerID != nil {
		t.Errorf("expected no source ids on a transactional delivery: %#v", m)
	}
	if !reflect.DeepEqual(m.Metrics, map[string]int64{"sent": 1609957832, "delivered": 1609957872}) {
		t.Errorf("unexpected metrics: %#v", m.Metrics)
	}
	if !reflect.DeepEqual(m.TrackedResponses, map[string]customerio.TrackedResponse{"cool-button": {ID: 1, TS: 1715769600}}) {
		t.Errorf("unexpected tracked responses: %#v", m.TrackedResponses)
	}
}

func TestGetTransactionalMessageDeliveriesDefaults(t *testing.T) {
	api, srv := transactionalAPIServer(t, http.StatusOK, `{"messages":[],"next":""}`, func(req *http.Request, body []byte) {
		expectTransactionalGet(t, req, body, "/v1/transactional/2/messages")
		expectQuery(t, req, nil)
	})
	defer srv.Close()

	page, err := api.GetTransactionalMessageDeliveries(context.Background(), 2, customerio.TransactionalDeliveriesOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Messages) != 0 || page.Next != "" {
		t.Errorf("expected an empty last page, got %#v", page)
	}
}

func TestGetTransactionalMessageDeliveriesError(t *testing.T) {
	api, srv := transactionalAPIServer(t, http.StatusNotFound, `{"errors":[{"detail":"not found","status":"404"}]}`, nil)
	defer srv.Close()

	_, err := api.GetTransactionalMessageDeliveries(context.Background(), 2, customerio.TransactionalDeliveriesOptions{})
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, cioErr.StatusCode())
	}
}
