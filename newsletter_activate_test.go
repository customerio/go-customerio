package customerio_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testActivatedNewsletter = `{"newsletter":{"id":128275,"name":"Weekly digest","type":"email","content_ids":[45],"send_state":"drafted","sent_at":null,"scheduled_at":null,"created":1796040000,"updated":1796041200,"tags":[],"trigger_mode":"api","trigger_activated_at":1796041200}}`

func TestActivateNewsletter(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, testActivatedNewsletter, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters/128275/activate")
		expectNoBody(t, req, body)
	})
	defer srv.Close()

	n, err := api.ActivateNewsletter(context.Background(), 128275)
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.Newsletter{
		ID:                 128275,
		Name:               "Weekly digest",
		Type:               "email",
		ContentIDs:         []int{45},
		SendState:          "drafted",
		Created:            1796040000,
		Updated:            1796041200,
		Tags:               []string{},
		TriggerMode:        "api",
		TriggerActivatedAt: int64Ptr(1796041200),
	}
	if !reflect.DeepEqual(n, want) {
		t.Errorf("want %#v got %#v", want, n)
	}
}

func TestActivateNewsletterRejectsInvalidID(t *testing.T) {
	api, srv := importServerNeverCalled(t)
	defer srv.Close()

	for _, bad := range []int{0, -1} {
		n, err := api.ActivateNewsletter(context.Background(), bad)
		checkParamError(t, err, "newsletterID")
		if n != nil {
			t.Errorf("expected nil newsletter, got %#v", n)
		}
	}
}

func TestActivateNewsletterErrors(t *testing.T) {
	statuses := map[int]string{
		http.StatusBadRequest:      `{"errors":[{"detail":"This newsletter is already activated","status":"400"}]}`,
		http.StatusPaymentRequired: `{"errors":[{"detail":"The Flex wallet cannot pay for this send. Buy credits and try again.","code":"insufficient_funds","status":"402"}]}`,
		http.StatusForbidden:       `{"errors":[{"detail":"forbidden","status":"403"}]}`,
		http.StatusNotFound:        `{"errors":[{"detail":"not found","status":"404"}]}`,
		http.StatusTooManyRequests: `{"errors":[{"detail":"rate limited","status":"429"}]}`,
	}
	for status, response := range statuses {
		t.Run(http.StatusText(status), func(t *testing.T) {
			api, srv := importServer(t, status, response, nil)
			defer srv.Close()

			n, err := api.ActivateNewsletter(context.Background(), 128275)
			checkStatusError(t, err, status)
			if cioErr, ok := err.(*customerio.CustomerIOError); ok && string(cioErr.Body()) != response {
				t.Errorf("expected the response body, got %q", cioErr.Body())
			}
			if n != nil {
				t.Errorf("expected nil newsletter, got %#v", n)
			}
		})
	}
}

func TestCreateNewsletterTriggerMode(t *testing.T) {
	want := `{"name":"Weekly digest","type":"email","recipients":{"segment":{"id":42}},"trigger_mode":"api","subject":"This week","body":"\u003cp\u003eHi\u003c/p\u003e","from_id":7}`
	response := `{"newsletter":{"id":128275,"name":"Weekly digest","type":"email","send_state":"drafted","sent_at":null,"trigger_mode":"api","trigger_activated_at":null}}`
	api, srv := importServer(t, http.StatusOK, response, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters")
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	n, err := api.CreateNewsletter(context.Background(), &customerio.CreateNewsletterRequest{
		Name:        "Weekly digest",
		Type:        "email",
		Recipients:  map[string]any{"segment": map[string]any{"id": 42}},
		TriggerMode: "api",
		Subject:     "This week",
		Body:        "<p>Hi</p>",
		FromID:      7,
	})
	if err != nil {
		t.Fatal(err)
	}
	if n.TriggerMode != "api" {
		t.Errorf("expected trigger mode api, got %q", n.TriggerMode)
	}
	if n.TriggerActivatedAt != nil {
		t.Errorf("expected no activation time, got %d", *n.TriggerActivatedAt)
	}
}

func TestCreateNewsletterWithoutTriggerModeSendsNoKey(t *testing.T) {
	// An empty TriggerMode is not sent, so the body is the same as before the
	// field existed.
	want := `{"name":"Weekly digest","type":"email","subject":"This week","body":"Hi"}`
	api, srv := importServer(t, http.StatusOK, testNewsletterWithVariants, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters")
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	if _, err := api.CreateNewsletter(context.Background(), &customerio.CreateNewsletterRequest{
		Name:    "Weekly digest",
		Type:    "email",
		Subject: "This week",
		Body:    "Hi",
	}); err != nil {
		t.Fatal(err)
	}
}

func TestGetNewsletterTriggerFields(t *testing.T) {
	cases := map[string]struct {
		response    string
		mode        string
		activatedAt *int64
	}{
		"one-time send": {
			response: `{"newsletter":{"id":1,"trigger_mode":"none","trigger_activated_at":null}}`,
			mode:     "none",
		},
		"repeatable send, not active": {
			response: `{"newsletter":{"id":1,"trigger_mode":"api","trigger_activated_at":null}}`,
			mode:     "api",
		},
		"repeatable send, active": {
			response:    `{"newsletter":{"id":1,"trigger_mode":"api","trigger_activated_at":1796041200}}`,
			mode:        "api",
			activatedAt: int64Ptr(1796041200),
		},
		"fields missing": {
			response: `{"newsletter":{"id":1}}`,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api, srv := importServer(t, http.StatusOK, tc.response, nil)
			defer srv.Close()

			n, err := api.GetNewsletter(context.Background(), 1)
			if err != nil {
				t.Fatal(err)
			}
			if n.TriggerMode != tc.mode {
				t.Errorf("expected trigger mode %q, got %q", tc.mode, n.TriggerMode)
			}
			if !reflect.DeepEqual(n.TriggerActivatedAt, tc.activatedAt) {
				t.Errorf("expected activation time %v, got %v", tc.activatedAt, n.TriggerActivatedAt)
			}
		})
	}
}
