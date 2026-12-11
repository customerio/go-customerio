package customerio_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testReportingWebhook = `{"type":"webhook","id":4,"name":"Deliveries","endpoint":"https://example.com/webhook","events":["email_bounced","email_delivered"],"disabled":false,"full_resolution":true,"with_content":false}`

func checkTestReportingWebhook(t *testing.T, w *customerio.ReportingWebhook) {
	t.Helper()
	if w == nil {
		t.Fatal("expected a reporting webhook")
	}
	want := customerio.ReportingWebhook{
		ID:             4,
		Name:           "Deliveries",
		Type:           "webhook",
		Endpoint:       "https://example.com/webhook",
		Events:         []string{"email_bounced", "email_delivered"},
		Disabled:       false,
		FullResolution: true,
		WithContent:    false,
	}
	if !reflect.DeepEqual(*w, want) {
		t.Errorf("unexpected reporting webhook: %#v", w)
	}
}

func TestReportingWebhooksRejectInvalidParams(t *testing.T) {
	api, srv := importServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	webhook, err := api.CreateReportingWebhook(ctx, nil)
	checkParamError(t, err, "req")
	if webhook != nil {
		t.Errorf("expected no webhook, got %#v", webhook)
	}
	for _, blank := range []string{"", "  \n"} {
		_, err = api.CreateReportingWebhook(ctx, &customerio.CreateReportingWebhookRequest{Endpoint: blank, Events: []string{"email_sent"}})
		checkParamError(t, err, "Endpoint")
	}

	for _, id := range []int{0, -1} {
		webhook, err = api.GetReportingWebhook(ctx, id)
		checkParamError(t, err, "webhookID")
		if webhook != nil {
			t.Errorf("expected no webhook, got %#v", webhook)
		}
		disabled := true
		_, err = api.UpdateReportingWebhook(ctx, id, &customerio.UpdateReportingWebhookRequest{Disabled: &disabled})
		checkParamError(t, err, "webhookID")
		checkParamError(t, api.DeleteReportingWebhook(ctx, id), "webhookID")
	}

	webhook, err = api.UpdateReportingWebhook(ctx, 4, nil)
	checkParamError(t, err, "req")
	if webhook != nil {
		t.Errorf("expected no webhook, got %#v", webhook)
	}
}

func TestListReportingWebhooks(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"reporting_webhooks":[`+testReportingWebhook+`,{"type":"webhook","id":5,"name":"Opens","endpoint":"https://example.com/opens","events":["email_opened"],"disabled":true,"full_resolution":false,"with_content":true}]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/reporting_webhooks", nil)
	})
	defer srv.Close()

	webhooks, err := api.ListReportingWebhooks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(webhooks) != 2 {
		t.Fatalf("expected 2 webhooks, got %d", len(webhooks))
	}
	checkTestReportingWebhook(t, &webhooks[0])
	w := webhooks[1]
	if w.ID != 5 || w.Name != "Opens" || !w.Disabled || w.FullResolution || !w.WithContent || !reflect.DeepEqual(w.Events, []string{"email_opened"}) {
		t.Errorf("unexpected webhook: %#v", w)
	}
}

func TestListReportingWebhooksEmpty(t *testing.T) {
	for _, response := range []string{`{"reporting_webhooks":[]}`, `{"reporting_webhooks":null}`, `{}`} {
		t.Run(response, func(t *testing.T) {
			api, srv := broadcastReadServer(t, http.StatusOK, response, nil)
			defer srv.Close()

			webhooks, err := api.ListReportingWebhooks(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if len(webhooks) != 0 {
				t.Errorf("expected no webhooks, got %#v", webhooks)
			}
		})
	}
}

func TestListReportingWebhooksError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusUnauthorized, `{"meta":{"error":"unauthorized"}}`, nil)
	defer srv.Close()

	webhooks, err := api.ListReportingWebhooks(context.Background())
	if webhooks != nil {
		t.Errorf("expected no webhooks, got %#v", webhooks)
	}
	checkStatusError(t, err, http.StatusUnauthorized)
}

func TestGetReportingWebhook(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, testReportingWebhook, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/reporting_webhooks/4", nil)
	})
	defer srv.Close()

	webhook, err := api.GetReportingWebhook(context.Background(), 4)
	if err != nil {
		t.Fatal(err)
	}
	checkTestReportingWebhook(t, webhook)
}

func TestGetReportingWebhookError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"not found","status":"404"}]}`, nil)
	defer srv.Close()

	webhook, err := api.GetReportingWebhook(context.Background(), 4)
	if webhook != nil {
		t.Errorf("expected no webhook, got %#v", webhook)
	}
	checkStatusError(t, err, http.StatusNotFound)
}

func TestCreateReportingWebhook(t *testing.T) {
	cases := map[string]struct {
		req  *customerio.CreateReportingWebhookRequest
		want string
	}{
		"every field": {
			req: &customerio.CreateReportingWebhookRequest{
				Endpoint:       "https://example.com/webhook",
				Events:         []string{"email_delivered", "email_bounced"},
				Name:           "Deliveries",
				Disabled:       true,
				FullResolution: true,
				WithContent:    true,
			},
			want: `{"endpoint":"https://example.com/webhook","events":["email_delivered","email_bounced"],"name":"Deliveries","disabled":true,"full_resolution":true,"with_content":true}`,
		},
		"zero values not sent": {
			req:  &customerio.CreateReportingWebhookRequest{Endpoint: "https://example.com/webhook", Events: []string{"email_sent"}},
			want: `{"endpoint":"https://example.com/webhook","events":["email_sent"]}`,
		},
		"disabled without events": {
			req:  &customerio.CreateReportingWebhookRequest{Endpoint: "https://example.com/webhook", Disabled: true},
			want: `{"endpoint":"https://example.com/webhook","disabled":true}`,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			api, srv := importServer(t, http.StatusOK, testReportingWebhook, func(req *http.Request, body []byte) {
				expectSegmentWrite(t, req, "POST", "/v1/reporting_webhooks")
				if got := req.Header.Get("Content-Type"); got != "application/json" {
					t.Errorf("expected Content-Type application/json, got %q", got)
				}
				// fields at the top level, no envelope.
				if string(body) != c.want {
					t.Errorf("unexpected body %s", body)
				}
			})
			defer srv.Close()

			webhook, err := api.CreateReportingWebhook(context.Background(), c.req)
			if err != nil {
				t.Fatal(err)
			}
			checkTestReportingWebhook(t, webhook)
		})
	}
}

// TestCreateReportingWebhookRequiresEvents checks that an enabled webhook
// with no events fails with a ParamError before anything is sent: the API
// refuses it with a 400 ("You cannot enable a webhook without selecting any
// events"). A disabled one without events is still sent (see
// TestCreateReportingWebhook).
func TestCreateReportingWebhookRequiresEvents(t *testing.T) {
	api, srv := importServerNeverCalled(t)
	defer srv.Close()

	for _, events := range [][]string{nil, {}} {
		webhook, err := api.CreateReportingWebhook(context.Background(), &customerio.CreateReportingWebhookRequest{
			Endpoint: "https://example.com/webhook", Events: events, Name: "Deliveries",
		})
		checkParamError(t, err, "events")
		if webhook != nil {
			t.Errorf("expected no webhook, got %#v", webhook)
		}
	}
}

func TestCreateReportingWebhookError(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"meta":{"error":"You reached the maximum number of webhooks allowed"}}`, nil)
	defer srv.Close()

	webhook, err := api.CreateReportingWebhook(context.Background(), &customerio.CreateReportingWebhookRequest{Endpoint: "https://example.com/webhook", Events: []string{"email_sent"}})
	if webhook != nil {
		t.Errorf("expected no webhook, got %#v", webhook)
	}
	checkStatusError(t, err, http.StatusBadRequest)
}

func TestUpdateReportingWebhook(t *testing.T) {
	name := "Deliveries"
	endpoint := "https://example.com/webhook"
	yes, no := true, false
	events := []string{"email_delivered"}
	noEvents := []string{}

	cases := map[string]struct {
		req  *customerio.UpdateReportingWebhookRequest
		want string
	}{
		"nothing set": {
			req:  &customerio.UpdateReportingWebhookRequest{},
			want: `{}`,
		},
		"name only": {
			req:  &customerio.UpdateReportingWebhookRequest{Name: &name},
			want: `{"name":"Deliveries"}`,
		},
		"false sent when set": {
			req:  &customerio.UpdateReportingWebhookRequest{Disabled: &no, FullResolution: &no, WithContent: &no},
			want: `{"disabled":false,"full_resolution":false,"with_content":false}`,
		},
		"empty events sent when set": {
			req:  &customerio.UpdateReportingWebhookRequest{Disabled: &yes, Events: &noEvents},
			want: `{"events":[],"disabled":true}`,
		},
		"every field": {
			req: &customerio.UpdateReportingWebhookRequest{
				Endpoint:       &endpoint,
				Events:         &events,
				Name:           &name,
				Disabled:       &yes,
				FullResolution: &yes,
				WithContent:    &yes,
			},
			want: `{"endpoint":"https://example.com/webhook","events":["email_delivered"],"name":"Deliveries","disabled":true,"full_resolution":true,"with_content":true}`,
		},
	}
	for label, c := range cases {
		t.Run(label, func(t *testing.T) {
			api, srv := importServer(t, http.StatusOK, testReportingWebhook, func(req *http.Request, body []byte) {
				expectSegmentWrite(t, req, "PUT", "/v1/reporting_webhooks/4")
				if got := req.Header.Get("Content-Type"); got != "application/json" {
					t.Errorf("expected Content-Type application/json, got %q", got)
				}
				if string(body) != c.want {
					t.Errorf("unexpected body %s", body)
				}
			})
			defer srv.Close()

			webhook, err := api.UpdateReportingWebhook(context.Background(), 4, c.req)
			if err != nil {
				t.Fatal(err)
			}
			checkTestReportingWebhook(t, webhook)
		})
	}
}

func TestUpdateReportingWebhookError(t *testing.T) {
	answers := map[int]string{
		http.StatusBadRequest: `{"meta":{"error":"You cannot enable a webhook without selecting any events"}}`,
		http.StatusNotFound:   `{"errors":[{"detail":"not found","status":"404"}]}`,
	}
	disabled := false
	for status, body := range answers {
		api, srv := importServer(t, status, body, nil)
		webhook, err := api.UpdateReportingWebhook(context.Background(), 4, &customerio.UpdateReportingWebhookRequest{Disabled: &disabled})
		if webhook != nil {
			t.Errorf("expected no webhook, got %#v", webhook)
		}
		checkStatusError(t, err, status)
		srv.Close()
	}
}

func TestDeleteReportingWebhook(t *testing.T) {
	// The API answers 204; the reference documents 200. Both succeed.
	for _, status := range []int{http.StatusNoContent, http.StatusOK} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			api, srv := importServer(t, status, "", func(req *http.Request, body []byte) {
				expectSegmentWrite(t, req, "DELETE", "/v1/reporting_webhooks/4")
				if len(body) != 0 {
					t.Errorf("expected empty body, got %q", string(body))
				}
			})
			defer srv.Close()

			if err := api.DeleteReportingWebhook(context.Background(), 4); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDeleteReportingWebhookError(t *testing.T) {
	api, srv := importServer(t, http.StatusNotFound, `{"errors":[{"detail":"not found","status":"404"}]}`, nil)
	defer srv.Close()

	checkStatusError(t, api.DeleteReportingWebhook(context.Background(), 4), http.StatusNotFound)
}
