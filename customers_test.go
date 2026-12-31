package customerio_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testCustomer = `{"id":"42","identifiers":{"id":"42","email":"person@example.com","cio_id":"03000001"},"attributes":{"id":"42","email":"person@example.com","plan":"pro"},"timestamps":{"id":1609957805,"plan":1609957872},"unsubscribed":false,"devices":[{"id":"token-1","platform":"ios","last_used":1609957900,"attributes":{"_last_status":""}}]}`

func checkCustomer(t *testing.T, c *customerio.Customer) {
	t.Helper()
	if c == nil {
		t.Fatal("expected customer")
	}
	if c.ID != "42" || c.Unsubscribed {
		t.Errorf("unexpected customer: %#v", c)
	}
	if c.Identifiers == nil || c.Identifiers.ID == nil || *c.Identifiers.ID != "42" || c.Identifiers.Email == nil || *c.Identifiers.Email != "person@example.com" || c.Identifiers.CioID != "03000001" {
		t.Errorf("unexpected identifiers: %#v", c.Identifiers)
	}
	if !reflect.DeepEqual(c.Attributes, map[string]string{"id": "42", "email": "person@example.com", "plan": "pro"}) {
		t.Errorf("unexpected attributes: %#v", c.Attributes)
	}
	if !reflect.DeepEqual(c.Timestamps, map[string]int64{"id": 1609957805, "plan": 1609957872}) {
		t.Errorf("unexpected timestamps: %#v", c.Timestamps)
	}
	if len(c.Devices) != 1 || c.Devices[0]["id"] != "token-1" || c.Devices[0]["platform"] != "ios" {
		t.Errorf("unexpected devices: %#v", c.Devices)
	}
}

// expectCustomerPost checks the method, path, query, auth, content type and
// JSON body of a customer lookup sent as a POST.
func expectCustomerPost(t *testing.T, req *http.Request, body []byte, path string, query url.Values, want map[string]any) {
	t.Helper()
	if req.Method != "POST" {
		t.Errorf("expected POST, got %s", req.Method)
	}
	if req.URL.EscapedPath() != path {
		t.Errorf("expected %s, got %s", path, req.URL.EscapedPath())
	}
	if query == nil {
		query = url.Values{}
	}
	if got := req.URL.Query(); !reflect.DeepEqual(got, query) {
		t.Errorf("expected query %v, got %v", query, got)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer myKey" {
		t.Errorf("expected Authorization %q, got %q", "Bearer myKey", got)
	}
	if got := req.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", got)
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(payload, want) {
		t.Errorf("body mismatch: want %#v got %#v", want, payload)
	}
}

func TestCustomerCallsRejectInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	_, err := api.GetCustomersByEmail(ctx, "")
	checkParamError(t, err, "email")
	_, err = api.GetCustomerAttributes(ctx, "", customerio.CustomerLookupOptions{})
	checkParamError(t, err, "customerID")
	_, err = api.GetCustomerActivities(ctx, "", customerio.CustomerActivitiesOptions{})
	checkParamError(t, err, "customerID")
	_, err = api.GetCustomerMessages(ctx, "", customerio.CustomerMessagesOptions{})
	checkParamError(t, err, "customerID")
	_, err = api.GetCustomerRelationships(ctx, "", customerio.CustomerRelationshipsOptions{})
	checkParamError(t, err, "customerID")
	_, err = api.GetCustomerSegments(ctx, "", customerio.CustomerLookupOptions{})
	checkParamError(t, err, "customerID")
	_, err = api.GetCustomerSubscriptionPreferences(ctx, "", customerio.CustomerSubscriptionPreferencesOptions{})
	checkParamError(t, err, "customerID")
	_, err = api.GetCustomerOptouts(ctx, "")
	checkParamError(t, err, "customerID")
	_, err = api.SearchCustomers(ctx, nil, customerio.SearchCustomersOptions{})
	checkParamError(t, err, "filter")
	_, err = api.SearchCustomers(ctx, map[string]any{}, customerio.SearchCustomersOptions{})
	checkParamError(t, err, "filter")
	_, err = api.GetCustomersAttributes(ctx, nil, customerio.CustomerLookupOptions{})
	checkParamError(t, err, "customerIDs")
	err = api.UpdateCustomerOptouts(ctx, "", []customerio.CustomerOptoutUpdate{{From: "+15551234567", Optout: true}})
	checkParamError(t, err, "customerID")
	err = api.UpdateCustomerOptouts(ctx, "42", nil)
	checkParamError(t, err, "optouts")
	err = api.UpdateCustomerOptouts(ctx, "42", []customerio.CustomerOptoutUpdate{})
	checkParamError(t, err, "optouts")
}

func TestGetCustomersByEmail(t *testing.T) {
	response := `{"results":[{"email":"jane+news@example.com","id":"42","cio_id":"03000001"},{"email":"jane+news@example.com","id":null,"cio_id":"03000002"},{"email":"jane+news@example.com","id":"","cio_id":"03000003"}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/customers", url.Values{"email": {"jane+news@example.com"}})
		// A "+" must reach the API percent-encoded, or it reads as a space.
		if req.URL.RawQuery != "email=jane%2Bnews%40example.com" {
			t.Errorf("unexpected raw query %q", req.URL.RawQuery)
		}
	})
	defer srv.Close()

	results, err := api.GetCustomersByEmail(context.Background(), "jane+news@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}
	if results[0].ID == nil || *results[0].ID != "42" || results[0].Email == nil || *results[0].Email != "jane+news@example.com" || results[0].CioID != "03000001" {
		t.Errorf("unexpected first result: %#v", results[0])
	}
	if results[1].ID != nil || results[1].CioID != "03000002" {
		t.Errorf("unexpected second result: %#v", results[1])
	}
	// The API returns id as a plain string here, so a person without an ID
	// has an ID that points to "", as CustomerIdentifiers documents.
	if results[2].ID == nil || *results[2].ID != "" || results[2].CioID != "03000003" {
		t.Errorf("unexpected third result: %#v", results[2])
	}
}

func TestGetCustomerAttributes(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"customer":`+testCustomer+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/customers/person@example.com/attributes", url.Values{"id_type": {"email"}})
	})
	defer srv.Close()

	c, err := api.GetCustomerAttributes(context.Background(), "person@example.com", customerio.CustomerLookupOptions{IDType: customerio.IdentifierTypeEmail})
	if err != nil {
		t.Fatal(err)
	}
	checkCustomer(t, c)
}

func TestGetCustomerAttributesByPhone(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"customer":`+testCustomer+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/customers/+14155552671/attributes", url.Values{"id_type": {"phone"}})
	})
	defer srv.Close()

	c, err := api.GetCustomerAttributes(context.Background(), "+14155552671", customerio.CustomerLookupOptions{IDType: customerio.IdentifierTypePhone})
	if err != nil {
		t.Fatal(err)
	}
	checkCustomer(t, c)
}

func TestGetCustomerAttributesDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"customer":`+testCustomer+`}`, func(req *http.Request) {
		// A "/" in an ID is escaped, and no id_type is sent by default.
		expectBroadcastGet(t, req, "/v1/customers/a%2Fb/attributes", nil)
	})
	defer srv.Close()

	if _, err := api.GetCustomerAttributes(context.Background(), "a/b", customerio.CustomerLookupOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestGetCustomerAttributesNotFound(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"not found","status":"404"}]}`, nil)
	defer srv.Close()

	_, err := api.GetCustomerAttributes(context.Background(), "42", customerio.CustomerLookupOptions{})
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, cioErr.StatusCode())
	}
}

func TestGetCustomerActivities(t *testing.T) {
	response := `{"activities":[{"id":"01AK4N8V8G8KVA4HN8Y50CCZ59","customer_id":null,"customer_identifiers":{"id":"42","email":"person@example.com","cio_id":"03000001"},"type":"event","timestamp":1609957805,"data":{"plan":"pro"},"name":"upgraded","deleted_customer_id":"42","original_profile_id":"03000009"},{"id":"01AK4N8V8G8KVA4HN8Y50CCZ60","customer_id":"42","type":"sent_email","timestamp":1609957800,"data":{"delivery_id":"dgOq6QWq6QUDAAF2"},"delivery_id":"dgOq6QWq6QUDAAF2","delivery_type":"email"}],"next":"20"}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/customers/03000001/activities", url.Values{
			"id_type": {"cio_id"},
			"start":   {"10"},
			"limit":   {"2"},
			"type":    {"event"},
			"name":    {"upgraded"},
			"deleted": {"true"},
		})
	})
	defer srv.Close()

	page, err := api.GetCustomerActivities(context.Background(), "03000001", customerio.CustomerActivitiesOptions{
		IDType:  customerio.IdentifierTypeCioID,
		Start:   "10",
		Limit:   2,
		Type:    "event",
		Name:    "upgraded",
		Deleted: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "20" || len(page.Activities) != 2 {
		t.Fatalf("unexpected page: %#v", page)
	}
	a := page.Activities[0]
	if a.ID != "01AK4N8V8G8KVA4HN8Y50CCZ59" || a.Type != "event" || a.Name != "upgraded" || a.Timestamp != 1609957805 {
		t.Errorf("unexpected activity: %#v", a)
	}
	if a.CustomerID != nil || a.DeletedCustomerID != "42" || a.OriginalProfileID != "03000009" || a.CustomerIdentifiers == nil || a.CustomerIdentifiers.CioID != "03000001" {
		t.Errorf("unexpected activity person: %#v", a)
	}
	if !reflect.DeepEqual(a.Data, map[string]any{"plan": "pro"}) {
		t.Errorf("unexpected data: %#v", a.Data)
	}
	d := page.Activities[1]
	if d.DeliveryID != "dgOq6QWq6QUDAAF2" || d.DeliveryType != "email" || d.CustomerIdentifiers != nil || d.DeletedCustomerID != "" || d.OriginalProfileID != "" {
		t.Errorf("unexpected delivery activity: %#v", d)
	}
}

func TestGetCustomerActivitiesDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"activities":[],"next":""}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/customers/42/activities", nil)
	})
	defer srv.Close()

	page, err := api.GetCustomerActivities(context.Background(), "42", customerio.CustomerActivitiesOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "" || len(page.Activities) != 0 {
		t.Errorf("unexpected page: %#v", page)
	}
}

func TestGetCustomerMessages(t *testing.T) {
	response := `{"messages":[{"id":"dgOq6QWq6QUDAAF2","deduplicate_id":"dgOq6QWq6QUDAAF2:1609957872","customer_id":"42","customer_identifiers":{"id":"42","email":"person@example.com","cio_id":"03000001"},"recipient":"person@example.com","subject":"Hello","metrics":{"sent":1609957832},"created":1609957805,"failure_message":null,"campaign_id":7,"action_id":96,"parent_action_id":null,"newsletter_id":null,"content_id":null,"broadcast_id":null,"trigger_event_id":null,"forgotten":false,"type":"email"}],"next":"djJNREF4"}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/customers/42/messages", url.Values{
			"id_type":  {"id"},
			"start":    {"djJNREF3"},
			"limit":    {"1"},
			"start_ts": {"1609900000"},
			"end_ts":   {"1609999999"},
		})
	})
	defer srv.Close()

	page, err := api.GetCustomerMessages(context.Background(), "42", customerio.CustomerMessagesOptions{
		IDType:  customerio.IdentifierTypeID,
		Start:   "djJNREF3",
		Limit:   1,
		StartTS: 1609900000,
		EndTS:   1609999999,
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "djJNREF4" || len(page.Messages) != 1 {
		t.Fatalf("unexpected page: %#v", page)
	}
	m := page.Messages[0]
	if m.ID != "dgOq6QWq6QUDAAF2" || m.Type != "email" || m.CampaignID == nil || *m.CampaignID != 7 || m.BroadcastID != nil {
		t.Errorf("unexpected delivery: %#v", m)
	}
}

func TestGetCustomerMessagesDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"messages":[]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/customers/42/messages", nil)
	})
	defer srv.Close()

	page, err := api.GetCustomerMessages(context.Background(), "42", customerio.CustomerMessagesOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "" || len(page.Messages) != 0 {
		t.Errorf("unexpected page: %#v", page)
	}
}

func TestGetCustomerRelationships(t *testing.T) {
	response := `{"cio_relationships":[{"object_type_id":"1","object_type_disabled":true,"identifiers":{"object_id":"acme","cio_object_id":"a1b2c3"},"attributes":{"role":"admin"},"timestamps":{"role":1609957805}}],"next":"MTox"}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/customers/person@example.com/relationships", url.Values{
			"id_type": {"email"},
			"start":   {"MTow"},
			"limit":   {"1"},
		})
	})
	defer srv.Close()

	page, err := api.GetCustomerRelationships(context.Background(), "person@example.com", customerio.CustomerRelationshipsOptions{
		IDType: customerio.IdentifierTypeEmail,
		Start:  "MTow",
		Limit:  1,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := customerio.CustomerRelationshipPage{
		Relationships: []customerio.CustomerRelationship{{
			ObjectTypeID:       1,
			ObjectTypeDisabled: true,
			Identifiers:        customerio.ObjectIdentifiers{ObjectID: "acme", CioObjectID: "a1b2c3"},
			Attributes:         map[string]string{"role": "admin"},
			Timestamps:         map[string]int64{"role": 1609957805},
		}},
		Next: "MTox",
	}
	if !reflect.DeepEqual(*page, want) {
		t.Errorf("unexpected page: %#v", page)
	}
}

func TestGetCustomerRelationshipsDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"cio_relationships":[],"next":""}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/customers/42/relationships", nil)
	})
	defer srv.Close()

	if _, err := api.GetCustomerRelationships(context.Background(), "42", customerio.CustomerRelationshipsOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestGetCustomerSegments(t *testing.T) {
	response := `{"segments":[{"id":7,"name":"Pro plan","description":"People on the pro plan"},{"id":8,"name":"Trial","description":""}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/customers/03000001/segments", url.Values{"id_type": {"cio_id"}})
	})
	defer srv.Close()

	segs, err := api.GetCustomerSegments(context.Background(), "03000001", customerio.CustomerLookupOptions{IDType: customerio.IdentifierTypeCioID})
	if err != nil {
		t.Fatal(err)
	}
	want := []customerio.CustomerSegment{
		{ID: 7, Name: "Pro plan", Description: "People on the pro plan"},
		{ID: 8, Name: "Trial"},
	}
	if !reflect.DeepEqual(segs, want) {
		t.Errorf("unexpected segments: %#v", segs)
	}
}

func TestGetCustomerSubscriptionPreferences(t *testing.T) {
	response := `{"customer":{"id":"42","identifiers":{"id":"42","email":"person@example.com","cio_id":"03000001"},"topics":[{"id":1,"subscribed":true,"name":"Offres","description":"Nos offres"},{"id":2,"subscribed":false,"name":"Nouvelles","description":""}],"channels":[{"channel":"email","subscribed":true,"name":"E-mail","description":"Nos e-mails"},{"channel":"push","subscribed":false,"name":"Push","description":""}],"unsubscribed":false,"header":{"title":"Vos préférences","subtitle":"Choisissez vos sujets"}}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/customers/42/subscription_preferences", url.Values{
			"id_type":  {"id"},
			"language": {"fr"},
		})
	})
	defer srv.Close()

	prefs, err := api.GetCustomerSubscriptionPreferences(context.Background(), "42", customerio.CustomerSubscriptionPreferencesOptions{
		IDType:   customerio.IdentifierTypeID,
		Language: "fr",
	})
	if err != nil {
		t.Fatal(err)
	}
	if prefs.ID != "42" || prefs.Unsubscribed || prefs.Identifiers == nil || prefs.Identifiers.CioID != "03000001" {
		t.Errorf("unexpected preferences: %#v", prefs)
	}
	wantTopics := []customerio.SubscriptionTopicPreference{
		{ID: 1, Subscribed: true, Name: "Offres", Description: "Nos offres"},
		{ID: 2, Subscribed: false, Name: "Nouvelles"},
	}
	if !reflect.DeepEqual(prefs.Topics, wantTopics) {
		t.Errorf("unexpected topics: %#v", prefs.Topics)
	}
	wantChannels := []customerio.SubscriptionChannelPreference{
		{Channel: "email", Subscribed: true, Name: "E-mail", Description: "Nos e-mails"},
		{Channel: "push", Subscribed: false, Name: "Push"},
	}
	if !reflect.DeepEqual(prefs.Channels, wantChannels) {
		t.Errorf("unexpected channels: %#v", prefs.Channels)
	}
	if prefs.Header != (customerio.SubscriptionPreferencesHeader{Title: "Vos préférences", Subtitle: "Choisissez vos sujets"}) {
		t.Errorf("unexpected header: %#v", prefs.Header)
	}
}

func TestGetCustomerSubscriptionPreferencesDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"customer":{"id":"42","topics":[],"unsubscribed":true,"header":{}}}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/customers/42/subscription_preferences", nil)
	})
	defer srv.Close()

	prefs, err := api.GetCustomerSubscriptionPreferences(context.Background(), "42", customerio.CustomerSubscriptionPreferencesOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !prefs.Unsubscribed {
		t.Errorf("expected unsubscribed, got %#v", prefs)
	}
}

func TestGetCustomerOptouts(t *testing.T) {
	response := `{"optouts":[{"from":"+15551234567","channel":"sms","name":"Acme Alerts"},{"from":"+15559876543","channel":"whatsapp"}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/customers/42/optouts", nil)
	})
	defer srv.Close()

	optouts, err := api.GetCustomerOptouts(context.Background(), "42")
	if err != nil {
		t.Fatal(err)
	}
	want := []customerio.CustomerOptout{
		{From: "+15551234567", Channel: "sms", Name: "Acme Alerts"},
		{From: "+15559876543", Channel: "whatsapp"},
	}
	if !reflect.DeepEqual(optouts, want) {
		t.Errorf("unexpected optouts: %#v", optouts)
	}
}

func TestUpdateCustomerOptouts(t *testing.T) {
	api, srv := importServer(t, http.StatusNoContent, "", func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/customers/a%2Fb/optouts")
		// An empty Channel is left out; Optout false is sent.
		want := `{"optouts":[{"from":"+15551234567","optout":true},{"from":"+15559876543","optout":false,"channel":"whatsapp"}]}`
		if string(body) != want {
			t.Errorf("unexpected body %s", body)
		}
	})
	defer srv.Close()

	err := api.UpdateCustomerOptouts(context.Background(), "a/b", []customerio.CustomerOptoutUpdate{
		{From: "+15551234567", Optout: true},
		{From: "+15559876543", Optout: false, Channel: "whatsapp"},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUpdateCustomerOptoutsError(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"meta":{"error":"invalid optout channel"}}`, nil)
	defer srv.Close()

	err := api.UpdateCustomerOptouts(context.Background(), "42", []customerio.CustomerOptoutUpdate{{From: "+15551234567", Optout: true, Channel: "fax"}})
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, cioErr.StatusCode())
	}
}

func TestSearchCustomers(t *testing.T) {
	filter := map[string]any{"and": []any{
		map[string]any{"segment": map[string]any{"id": float64(4)}},
		map[string]any{"attribute": map[string]any{"field": "plan", "operator": "eq", "value": "pro"}},
	}}
	response := `{"identifiers":[{"id":"42","email":"person@example.com","cio_id":"03000001"},{"id":null,"email":null,"cio_id":"03000002"}],"ids":["42",""],"next":"MDox"}`
	api, srv := importServer(t, http.StatusOK, response, func(req *http.Request, body []byte) {
		expectCustomerPost(t, req, body, "/v1/customers", url.Values{"start": {"MDow"}, "limit": {"2"}}, map[string]any{"filter": filter})
	})
	defer srv.Close()

	page, err := api.SearchCustomers(context.Background(), filter, customerio.SearchCustomersOptions{Start: "MDow", Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "MDox" || !reflect.DeepEqual(page.IDs, []string{"42", ""}) || len(page.Identifiers) != 2 {
		t.Fatalf("unexpected page: %#v", page)
	}
	if page.Identifiers[0].ID == nil || *page.Identifiers[0].ID != "42" || page.Identifiers[0].CioID != "03000001" {
		t.Errorf("unexpected first identifiers: %#v", page.Identifiers[0])
	}
	if page.Identifiers[1].ID != nil || page.Identifiers[1].Email != nil || page.Identifiers[1].CioID != "03000002" {
		t.Errorf("unexpected second identifiers: %#v", page.Identifiers[1])
	}
}

func TestSearchCustomersDefaults(t *testing.T) {
	filter := map[string]any{"segment": map[string]any{"id": float64(4)}}
	api, srv := importServer(t, http.StatusOK, `{"identifiers":[],"ids":[],"next":""}`, func(req *http.Request, body []byte) {
		expectCustomerPost(t, req, body, "/v1/customers", nil, map[string]any{"filter": filter})
	})
	defer srv.Close()

	if _, err := api.SearchCustomers(context.Background(), filter, customerio.SearchCustomersOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestGetCustomersAttributes(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"customers":[`+testCustomer+`]}`, func(req *http.Request, body []byte) {
		expectCustomerPost(t, req, body, "/v1/customers/attributes", url.Values{"id_type": {"email"}}, map[string]any{"ids": []any{"person@example.com", "missing@example.com"}})
	})
	defer srv.Close()

	customers, err := api.GetCustomersAttributes(context.Background(), []string{"person@example.com", "missing@example.com"}, customerio.CustomerLookupOptions{IDType: customerio.IdentifierTypeEmail})
	if err != nil {
		t.Fatal(err)
	}
	if len(customers) != 1 {
		t.Fatalf("expected 1 customer, got %d", len(customers))
	}
	checkCustomer(t, &customers[0])
}

func TestGetCustomersAttributesDefaults(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"customers":[]}`, func(req *http.Request, body []byte) {
		expectCustomerPost(t, req, body, "/v1/customers/attributes", nil, map[string]any{"ids": []any{"42"}})
	})
	defer srv.Close()

	if _, err := api.GetCustomersAttributes(context.Background(), []string{"42"}, customerio.CustomerLookupOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestSearchCustomersError(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"meta":{"error":"no search parameter"}}`, nil)
	defer srv.Close()

	_, err := api.SearchCustomers(context.Background(), map[string]any{"segment": map[string]any{"id": 4}}, customerio.SearchCustomersOptions{})
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, cioErr.StatusCode())
	}
}
