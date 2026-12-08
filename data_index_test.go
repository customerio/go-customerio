package customerio_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

// expectDataIndexPost checks the method, path, headers and JSON body of a data
// index call.
func expectDataIndexPost(t *testing.T, req *http.Request, body []byte, path, want string) {
	t.Helper()
	expectSegmentWrite(t, req, "POST", path)
	if got := req.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", got)
	}
	if string(body) != want {
		t.Errorf("expected body %s, got %s", want, body)
	}
}

func TestDataIndexRejectsInvalidParams(t *testing.T) {
	api, srv := importServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	checkParamError(t, api.BatchUpdateAttributes(ctx, nil), "attributes")
	checkParamError(t, api.BatchUpdateAttributes(ctx, []customerio.DataIndexAttribute{}), "attributes")
	checkParamError(t, api.BatchUpdateAttributes(ctx, []customerio.DataIndexAttribute{
		{Name: "plan"},
		{Description: "no name"},
	}), "attributes[1].Name")

	checkParamError(t, api.BatchUpdateEvents(ctx, nil), "events")
	checkParamError(t, api.BatchUpdateEvents(ctx, []customerio.DataIndexEvent{}), "events")
	checkParamError(t, api.BatchUpdateEvents(ctx, []customerio.DataIndexEvent{
		{Description: "no name"},
	}), "events[0].Name")
}

func TestBatchUpdateAttributes(t *testing.T) {
	want := `{"attributes":[{"name":"last_active","description":"The last time the person used the app."},{"name":"ssn","privacy_level":1}]}`
	api, srv := importServer(t, http.StatusNoContent, ``, func(req *http.Request, body []byte) {
		expectDataIndexPost(t, req, body, "/v1/data_index/attributes", want)
	})
	defer srv.Close()

	sensitive := 1
	err := api.BatchUpdateAttributes(context.Background(), []customerio.DataIndexAttribute{
		{Name: "last_active", Description: "The last time the person used the app."},
		{Name: "ssn", PrivacyLevel: &sensitive},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestBatchUpdateAttributesSendsPrivacyLevelZero(t *testing.T) {
	want := `{"attributes":[{"name":"plan","privacy_level":0}]}`
	api, srv := importServer(t, http.StatusNoContent, ``, func(req *http.Request, body []byte) {
		expectDataIndexPost(t, req, body, "/v1/data_index/attributes", want)
	})
	defer srv.Close()

	notSensitive := 0
	err := api.BatchUpdateAttributes(context.Background(), []customerio.DataIndexAttribute{
		{Name: "plan", PrivacyLevel: &notSensitive},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestBatchUpdateAttributesError(t *testing.T) {
	response := `{"errors":[{"detail":"Can not update more than 100 attributes at once","source":{"pointer":"/data/attributes/attributes"},"status":"422"}]}`
	api, srv := importServer(t, http.StatusUnprocessableEntity, response, nil)
	defer srv.Close()

	attributes := make([]customerio.DataIndexAttribute, 101)
	for i := range attributes {
		attributes[i].Name = "plan"
	}
	checkStatusError(t, api.BatchUpdateAttributes(context.Background(), attributes), http.StatusUnprocessableEntity)
}

func TestBatchUpdateEvents(t *testing.T) {
	want := `{"events":[{"name":"purchase_completed","description":"The person completed a purchase."},{"name":"signed_up"}]}`
	api, srv := importServer(t, http.StatusNoContent, ``, func(req *http.Request, body []byte) {
		expectDataIndexPost(t, req, body, "/v1/data_index/events", want)
	})
	defer srv.Close()

	err := api.BatchUpdateEvents(context.Background(), []customerio.DataIndexEvent{
		{Name: "purchase_completed", Description: "The person completed a purchase."},
		{Name: "signed_up"},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestBatchUpdateEventsAcceptsOK(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{}`, nil)
	defer srv.Close()

	if err := api.BatchUpdateEvents(context.Background(), []customerio.DataIndexEvent{{Name: "signed_up"}}); err != nil {
		t.Fatal(err)
	}
}

func TestBatchUpdateEventsError(t *testing.T) {
	api, srv := importServer(t, http.StatusUnauthorized, `{"meta":{"error":"unauthorized"}}`, nil)
	defer srv.Close()

	checkStatusError(t, api.BatchUpdateEvents(context.Background(), []customerio.DataIndexEvent{{Name: "signed_up"}}), http.StatusUnauthorized)
}
