package customerio_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/customerio/go-customerio/v3"
)

func TestSendEmail(t *testing.T) {
	emailRequest := &customerio.SendEmailRequest{
		Identifiers: map[string]string{
			"id": "customer_1",
		},
		To:      "customer@example.com",
		From:    "business@example.com",
		Subject: "hello, {{ trigger.name }}",
		Body:    "hello from the Customer.io {{ trigger.client }} client",
		MessageData: map[string]any{
			"client": "Go",
			"name":   "gopher",
		},
	}

	var verify = func(request []byte) {
		var body customerio.SendEmailRequest
		if err := json.Unmarshal(request, &body); err != nil {
			t.Error(err)
		}

		if !reflect.DeepEqual(&body, emailRequest) {
			t.Errorf("Request differed, want: %#v, got: %#v", request, body)
		}
	}

	api, srv := transactionalServer(t, verify)
	defer srv.Close()

	resp, err := api.SendEmail(context.Background(), emailRequest)
	if err != nil {
		t.Error(err)
	}

	expect := &customerio.SendEmailResponse{
		TransactionalResponse: customerio.TransactionalResponse{
			DeliveryID: testDeliveryID,
			QueuedAt:   time.Unix(int64(testQueuedAt), 0),
		},
	}

	if !reflect.DeepEqual(resp, expect) {
		t.Errorf("Expect: %#v, Got: %#v", expect, resp)
	}
}

func TestSendEmailError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(502)
	}))
	defer srv.Close()

	api := customerio.NewAPIClient("myKey")
	api.URL = srv.URL

	resp, err := api.SendEmail(context.Background(), &customerio.SendEmailRequest{
		Identifiers: map[string]string{
			"id": "customer_1",
		},
		To:      "customer@example.com",
		From:    "business@example.com",
		Subject: "hello, {{ trigger.name }}",
		Body:    "hello from the Customer.io {{ trigger.client }} client",
		MessageData: map[string]any{
			"client": "Go",
			"name":   "gopher",
		},
	})
	if err == nil {
		t.Errorf("Expected error, got: %#v", resp)
	}

	if _, ok := err.(*customerio.TransactionalError); !ok {
		t.Errorf("Expected TransactionalError, got: %#v", err)
	}
}

func TestSendEmailWithoutIdentifiers(t *testing.T) {
	for name, identifiers := range map[string]map[string]string{
		"nil":   nil,
		"empty": {},
	} {
		t.Run(name, func(t *testing.T) {
			api, srv := transactionalAPIServer(t, http.StatusOK, `{"delivery_id":"`+testDeliveryID+`","queued_at":`+strconv.Itoa(testQueuedAt)+`}`, func(req *http.Request, body []byte) {
				if req.Method != "POST" || req.URL.Path != "/v1/send/email" {
					t.Errorf("expected POST /v1/send/email, got %s %s", req.Method, req.URL.Path)
				}

				var payload map[string]any
				if err := json.Unmarshal(body, &payload); err != nil {
					t.Fatal(err)
				}
				// No identifiers key at all: the API uses the single To address.
				want := map[string]any{
					"transactional_message_id": "3",
					"to":                       "customer@example.com",
				}
				if !reflect.DeepEqual(payload, want) {
					t.Errorf("body mismatch: want %#v got %#v", want, payload)
				}
			})
			defer srv.Close()

			resp, err := api.SendEmail(context.Background(), &customerio.SendEmailRequest{
				TransactionalMessageID: "3",
				To:                     "customer@example.com",
				Identifiers:            identifiers,
			})
			if err != nil {
				t.Fatal(err)
			}
			if resp.DeliveryID != testDeliveryID {
				t.Errorf("expected delivery id %q, got %q", testDeliveryID, resp.DeliveryID)
			}
		})
	}
}
