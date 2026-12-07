package customerio_test

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testScheduledTrigger = `{"id":12,"broadcast_id":3,"created_at":1796040000,"processed_at":0,"scheduled_at":1796128200,"cancelled_at":0,"expires_after":3600,"rate_limit":{"rate":1000,"period":"hour"},"audience_count":0}`

func TestGetBroadcastTriggerStatus(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"trigger":`+testScheduledTrigger+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/3/triggers/12", nil)
	})
	defer srv.Close()

	trigger, err := api.GetBroadcastTriggerStatus(context.Background(), 3, 12)
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.BroadcastTrigger{
		ID:           12,
		BroadcastID:  3,
		CreatedAt:    1796040000,
		ScheduledAt:  1796128200,
		ExpiresAfter: 3600,
		RateLimit:    &customerio.BroadcastRateLimit{Rate: 1000, Period: "hour"},
	}
	if !reflect.DeepEqual(trigger, want) {
		t.Errorf("want %#v got %#v", want, trigger)
	}
}

func TestGetBroadcastTriggerErrors(t *testing.T) {
	response := `{"errors":["line 1: person not found","line 4: data is not valid json"],"next":4}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/3/triggers/12/errors", url.Values{"start": {"2"}, "limit": {"2"}})
	})
	defer srv.Close()

	page, err := api.GetBroadcastTriggerErrors(context.Background(), 3, 12, customerio.BroadcastTriggerErrorsOptions{Start: 2, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.BroadcastTriggerErrorPage{
		Errors: []string{"line 1: person not found", "line 4: data is not valid json"},
		Next:   4,
	}
	if !reflect.DeepEqual(page, want) {
		t.Errorf("want %#v got %#v", want, page)
	}
}

func TestGetBroadcastTriggerErrorsDefaults(t *testing.T) {
	// A trigger without errors answers with no errors and next 0.
	for _, response := range []string{`{"errors":null,"next":0}`, `{"errors":[],"next":0}`, `{}`} {
		t.Run(response, func(t *testing.T) {
			api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
				expectBroadcastGet(t, req, "/v1/campaigns/3/triggers/12/errors", nil)
			})
			defer srv.Close()

			page, err := api.GetBroadcastTriggerErrors(context.Background(), 3, 12, customerio.BroadcastTriggerErrorsOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if len(page.Errors) != 0 || page.Next != 0 {
				t.Errorf("expected an empty last page, got %#v", page)
			}
		})
	}
}

func TestCancelBroadcastTrigger(t *testing.T) {
	cancelled := strings.Replace(testScheduledTrigger, `"cancelled_at":0`, `"cancelled_at":1796041200`, 1)
	api, srv := importServer(t, http.StatusOK, `{"trigger":`+cancelled+`}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/campaigns/3/triggers/12/cancel")
		if len(body) != 0 {
			t.Errorf("expected no body, got %q", body)
		}
		if got := req.Header.Get("Content-Type"); got != "" {
			t.Errorf("expected no Content-Type, got %q", got)
		}
	})
	defer srv.Close()

	trigger, err := api.CancelBroadcastTrigger(context.Background(), 3, 12)
	if err != nil {
		t.Fatal(err)
	}
	if trigger.ID != 12 || trigger.BroadcastID != 3 || trigger.CancelledAt != 1796041200 || trigger.ScheduledAt != 1796128200 {
		t.Errorf("unexpected trigger: %#v", trigger)
	}
}

func TestBroadcastTriggerCallsRejectInvalidIDs(t *testing.T) {
	api, srv := importServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	calls := map[string]func(broadcastID, triggerID int) (any, error){
		"GetBroadcastTriggerStatus": func(b, tr int) (any, error) { return api.GetBroadcastTriggerStatus(ctx, b, tr) },
		"GetBroadcastTriggerErrors": func(b, tr int) (any, error) {
			return api.GetBroadcastTriggerErrors(ctx, b, tr, customerio.BroadcastTriggerErrorsOptions{})
		},
		"CancelBroadcastTrigger": func(b, tr int) (any, error) { return api.CancelBroadcastTrigger(ctx, b, tr) },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			for _, bad := range []int{0, -1} {
				_, err := call(bad, 12)
				checkParamError(t, err, "broadcastID")
				_, err = call(3, bad)
				checkParamError(t, err, "triggerID")
			}
		})
	}
}

func TestBroadcastTriggerCallsErrors(t *testing.T) {
	ctx := context.Background()
	calls := map[string]func(api *customerio.APIClient) (any, error){
		"GetBroadcastTriggerStatus": func(api *customerio.APIClient) (any, error) { return api.GetBroadcastTriggerStatus(ctx, 3, 12) },
		"GetBroadcastTriggerErrors": func(api *customerio.APIClient) (any, error) {
			return api.GetBroadcastTriggerErrors(ctx, 3, 12, customerio.BroadcastTriggerErrorsOptions{})
		},
		"CancelBroadcastTrigger": func(api *customerio.APIClient) (any, error) { return api.CancelBroadcastTrigger(ctx, 3, 12) },
	}
	statuses := map[int]string{
		http.StatusNotFound: `{"errors":[{"detail":"not found","status":"404"}]}`,
		http.StatusConflict: `{"errors":[{"detail":"trigger cannot be cancelled","status":"409"}]}`,
	}
	for name, call := range calls {
		for status, response := range statuses {
			t.Run(name+"/"+http.StatusText(status), func(t *testing.T) {
				api, srv := importServer(t, status, response, nil)
				defer srv.Close()

				_, err := call(api)
				checkStatusError(t, err, status)
				if cioErr, ok := err.(*customerio.CustomerIOError); ok && string(cioErr.Body()) != response {
					t.Errorf("expected the response body, got %q", cioErr.Body())
				}
			})
		}
	}
}
