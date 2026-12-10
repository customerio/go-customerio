package customerio_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestTriggerNewsletterAllFields(t *testing.T) {
	// Not a valid combination for the API (one audience at most); this checks
	// every field's key.
	want := `{"recipients":{"segment":{"id":3}},"ids":["id1"],"emails":["person@example.com"],"phones":["+12065550101"],` +
		`"per_user_data":[{"data":{"code":"A1"},"id":"id2"}],"data_file_url":"https://files.example.com/people.jsonl",` +
		`"filter":{"attribute":{"field":"plan","operator":"eq","value":"premium"}},"data":{"headline":"Hello"},` +
		`"id_ignore_missing":true,"email_ignore_missing":false,"email_add_duplicates":true,"phone_ignore_missing":true,"phone_add_duplicates":false,` +
		`"scheduled_at":1796128200,"expires_after":3600,"rate_limit":{"rate":1000,"period":"hour","spread":false}}`
	api, srv := importServer(t, http.StatusOK, `{"id":12}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters/3/triggers")
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	resp, err := api.TriggerNewsletter(context.Background(), 3, &customerio.TriggerNewsletterRequest{
		Recipients:         map[string]any{"segment": map[string]any{"id": 3}},
		IDs:                []string{"id1"},
		Emails:             []string{"person@example.com"},
		Phones:             []string{"+12065550101"},
		PerUserData:        []map[string]any{{"id": "id2", "data": map[string]any{"code": "A1"}}},
		DataFileURL:        "https://files.example.com/people.jsonl",
		Filter:             map[string]any{"attribute": map[string]any{"field": "plan", "operator": "eq", "value": "premium"}},
		Data:               map[string]any{"headline": "Hello"},
		IDIgnoreMissing:    boolPtr(true),
		EmailIgnoreMissing: boolPtr(false),
		EmailAddDuplicates: boolPtr(true),
		PhoneIgnoreMissing: boolPtr(true),
		PhoneAddDuplicates: boolPtr(false),
		ScheduledAt:        1796128200,
		ExpiresAfter:       3600,
		RateLimit:          &customerio.BroadcastRateLimit{Rate: 1000, Period: "hour", Spread: boolPtr(false)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := (&customerio.TriggerNewsletterResponse{ID: 12}); !reflect.DeepEqual(resp, want) {
		t.Errorf("want %#v got %#v", want, resp)
	}
}

func TestTriggerNewsletterShapes(t *testing.T) {
	cases := map[string]struct {
		req  *customerio.TriggerNewsletterRequest
		want string
	}{
		// No audience: the repeatable send's own conditions.
		"default audience": {&customerio.TriggerNewsletterRequest{}, `{}`},
		"default audience with data": {
			&customerio.TriggerNewsletterRequest{Data: map[string]any{"headline": "Hello"}, ScheduledAt: 1796128200},
			`{"data":{"headline":"Hello"},"scheduled_at":1796128200}`,
		},
		"ids": {
			&customerio.TriggerNewsletterRequest{IDs: []string{"id1", "id4"}, IDIgnoreMissing: boolPtr(true)},
			`{"ids":["id1","id4"],"id_ignore_missing":true}`,
		},
		"emails": {
			&customerio.TriggerNewsletterRequest{Emails: []string{"person@example.com"}, EmailAddDuplicates: boolPtr(true)},
			`{"emails":["person@example.com"],"email_add_duplicates":true}`,
		},
		"phones with filter": {
			&customerio.TriggerNewsletterRequest{
				Phones: []string{"+12065550101"},
				Filter: map[string]any{"device_attribute": map[string]any{"field": "id", "operator": "exists"}},
			},
			`{"phones":["+12065550101"],"filter":{"device_attribute":{"field":"id","operator":"exists"}}}`,
		},
		"data file": {
			&customerio.TriggerNewsletterRequest{DataFileURL: "https://files.example.com/people.jsonl.gz", RateLimit: &customerio.BroadcastRateLimit{Rate: 10, Period: "minute"}},
			`{"data_file_url":"https://files.example.com/people.jsonl.gz","rate_limit":{"rate":10,"period":"minute"}}`,
		},
		// Empty lists and maps that are not nil are sent, so the API refuses
		// them instead of sending to the repeatable send's conditions.
		"empty ids":         {&customerio.TriggerNewsletterRequest{IDs: []string{}}, `{"ids":[]}`},
		"empty emails":      {&customerio.TriggerNewsletterRequest{Emails: []string{}}, `{"emails":[]}`},
		"empty phones":      {&customerio.TriggerNewsletterRequest{Phones: []string{}}, `{"phones":[]}`},
		"empty per user":    {&customerio.TriggerNewsletterRequest{PerUserData: []map[string]any{}}, `{"per_user_data":[]}`},
		"empty recipients":  {&customerio.TriggerNewsletterRequest{Recipients: map[string]any{}}, `{"recipients":{}}`},
		"empty filter":      {&customerio.TriggerNewsletterRequest{IDs: []string{"id1"}, Filter: map[string]any{}}, `{"ids":["id1"],"filter":{}}`},
		"empty data unsent": {&customerio.TriggerNewsletterRequest{Data: map[string]any{}}, `{}`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api, srv := importServer(t, http.StatusOK, `{"id":12}`, func(req *http.Request, body []byte) {
				expectSegmentWrite(t, req, "POST", "/v1/newsletters/3/triggers")
				expectJSONBody(t, req, body, tc.want)
			})
			defer srv.Close()

			resp, err := api.TriggerNewsletter(context.Background(), 3, tc.req)
			if err != nil {
				t.Fatal(err)
			}
			if resp.ID != 12 {
				t.Errorf("expected trigger 12, got %d", resp.ID)
			}
		})
	}
}

func TestCancelNewsletterTrigger(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"id":12,"cancelled_at":1796041200}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters/3/triggers/12/cancel")
		expectNoBody(t, req, body)
	})
	defer srv.Close()

	resp, err := api.CancelNewsletterTrigger(context.Background(), 3, 12)
	if err != nil {
		t.Fatal(err)
	}
	if want := (&customerio.CancelNewsletterTriggerResponse{ID: 12, CancelledAt: 1796041200}); !reflect.DeepEqual(resp, want) {
		t.Errorf("want %#v got %#v", want, resp)
	}
}

func TestNewsletterTriggerCallsRejectInvalidParams(t *testing.T) {
	api, srv := importServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	for _, bad := range []int{0, -1} {
		_, err := api.TriggerNewsletter(ctx, bad, &customerio.TriggerNewsletterRequest{})
		checkParamError(t, err, "newsletterID")
		_, err = api.CancelNewsletterTrigger(ctx, bad, 12)
		checkParamError(t, err, "newsletterID")
		_, err = api.CancelNewsletterTrigger(ctx, 3, bad)
		checkParamError(t, err, "triggerID")
	}
	_, err := api.TriggerNewsletter(ctx, 3, nil)
	checkParamError(t, err, "req")
}

func TestNewsletterTriggerCallsErrors(t *testing.T) {
	ctx := context.Background()
	calls := map[string]func(api *customerio.APIClient) (any, error){
		"TriggerNewsletter": func(api *customerio.APIClient) (any, error) {
			return api.TriggerNewsletter(ctx, 3, &customerio.TriggerNewsletterRequest{IDs: []string{"id1"}})
		},
		"CancelNewsletterTrigger": func(api *customerio.APIClient) (any, error) { return api.CancelNewsletterTrigger(ctx, 3, 12) },
	}
	statuses := map[int]string{
		http.StatusBadRequest:          `{"errors":[{"detail":"this newsletter is paused; resume it to send triggers","status":"400"}]}`,
		http.StatusNotFound:            `{"errors":[{"detail":"not found","status":"404"}]}`,
		http.StatusConflict:            `{"errors":[{"detail":"trigger cannot be cancelled","status":"409"}]}`,
		http.StatusUnprocessableEntity: `{"errors":[{"detail":"at most one audience may be provided","status":"422"}]}`,
		http.StatusTooManyRequests:     `{"errors":[{"detail":"rate limited","status":"429"}]}`,
	}
	for name, call := range calls {
		for status, response := range statuses {
			t.Run(name+"/"+http.StatusText(status), func(t *testing.T) {
				api, srv := importServer(t, status, response, nil)
				defer srv.Close()

				resp, err := call(api)
				checkStatusError(t, err, status)
				if cioErr, ok := err.(*customerio.CustomerIOError); ok && string(cioErr.Body()) != response {
					t.Errorf("expected the response body, got %q", cioErr.Body())
				}
				if !reflect.ValueOf(resp).IsNil() {
					t.Errorf("expected a nil response, got %#v", resp)
				}
			})
		}
	}
}
