package customerio_test

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestListActivities(t *testing.T) {
	response := `{"activities":[{"id":"01AK4N8V8G8KVA4HN8Y50CCZ59","customer_id":"jane@example.com","customer_identifiers":{"id":"jane@example.com","email":"jane@example.com","cio_id":"03000001"},"type":"event","timestamp":1609957805,"data":{"plan":"pro"},"name":"purchase"},{"id":"01AK4N8V8G8KVA4HN8Y50CCZ60","customer_id":null,"type":"sent_email","timestamp":1609957800,"data":{"delivery_id":"dgOq6QWq6QUDAAF2"},"delivery_id":"dgOq6QWq6QUDAAF2","delivery_type":"email","deleted_customer_id":"43"}],"next":"20"}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/activities", url.Values{
			"start":       {"10"},
			"limit":       {"2"},
			"type":        {"event"},
			"name":        {"purchase"},
			"deleted":     {"true"},
			"customer_id": {"jane+1@example.com"},
			"id_type":     {"email"},
		})
		if got := req.URL.RawQuery; got != "customer_id=jane%2B1%40example.com&deleted=true&id_type=email&limit=2&name=purchase&start=10&type=event" {
			t.Errorf("unexpected raw query %q", got)
		}
	})
	defer srv.Close()

	page, err := api.ListActivities(context.Background(), customerio.ListActivitiesOptions{
		Start:      "10",
		Limit:      2,
		Type:       "event",
		Name:       "purchase",
		Deleted:    true,
		CustomerID: "jane+1@example.com",
		IDType:     customerio.IdentifierTypeEmail,
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "20" || len(page.Activities) != 2 {
		t.Fatalf("unexpected page: %#v", page)
	}
	a := page.Activities[0]
	if a.ID != "01AK4N8V8G8KVA4HN8Y50CCZ59" || a.Type != "event" || a.Name != "purchase" || a.Timestamp != 1609957805 {
		t.Errorf("unexpected activity: %#v", a)
	}
	if a.CustomerID == nil || *a.CustomerID != "jane@example.com" || a.CustomerIdentifiers == nil || a.CustomerIdentifiers.CioID != "03000001" {
		t.Errorf("unexpected activity person: %#v", a)
	}
	if !reflect.DeepEqual(a.Data, map[string]any{"plan": "pro"}) {
		t.Errorf("unexpected data: %#v", a.Data)
	}
	d := page.Activities[1]
	if d.CustomerID != nil || d.DeletedCustomerID != "43" || d.DeliveryID != "dgOq6QWq6QUDAAF2" || d.DeliveryType != "email" || d.CustomerIdentifiers != nil {
		t.Errorf("unexpected delivery activity: %#v", d)
	}
}

func TestListActivitiesDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"activities":[],"next":""}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/activities", nil)
		if req.URL.RawQuery != "" {
			t.Errorf("expected no query, got %q", req.URL.RawQuery)
		}
	})
	defer srv.Close()

	page, err := api.ListActivities(context.Background(), customerio.ListActivitiesOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "" || len(page.Activities) != 0 {
		t.Errorf("unexpected page: %#v", page)
	}
}

func TestListActivitiesSendsOnlySetFilters(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"activities":[],"next":""}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/activities", url.Values{
			"customer_id": {"42"},
		})
	})
	defer srv.Close()

	if _, err := api.ListActivities(context.Background(), customerio.ListActivitiesOptions{
		CustomerID: "42",
		Deleted:    false,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestListActivitiesError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusBadRequest, `{"meta":{"error":"invalid name"}}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/activities", url.Values{
			"name": {"purchase"},
		})
	})
	defer srv.Close()

	page, err := api.ListActivities(context.Background(), customerio.ListActivitiesOptions{Name: "purchase"})
	if page != nil {
		t.Errorf("expected no page, got %#v", page)
	}
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, cioErr.StatusCode())
	}
}
