package customerio_test

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testMessage = `{"id":"ag1q6QWq6QUBAAF4_CGoeVX7mFkDbRFu7ek=","deduplicate_id":"ag1q6QWq6QUBAAF4_CGoeVX7mFkDbRFu7ek=:1619137768","customer_id":"42","customer_identifiers":{"id":"42","email":"person@example.com","cio_id":"03000001"},"recipient":"person@example.com","subject":"Did you get that thing I sent you?","metrics":{"sent":1619137768,"delivered":1619137768},"created":1619137767,"failure_message":null,"campaign_id":23,"action_id":215,"parent_action_id":null,"newsletter_id":null,"content_id":null,"broadcast_id":null,"trigger_event_id":null,"forgotten":false,"type":"email","tracked_responses":{"how-satisfied":{"id":1,"ts":1619137800}}}`

func checkTestMessage(t *testing.T, m *customerio.Delivery) {
	t.Helper()
	if m == nil {
		t.Fatal("expected a delivery")
	}
	if m.ID != "ag1q6QWq6QUBAAF4_CGoeVX7mFkDbRFu7ek=" || m.Type != "email" || m.Created != 1619137767 || m.Recipient != "person@example.com" {
		t.Errorf("unexpected delivery: %#v", m)
	}
	if m.CustomerID == nil || *m.CustomerID != "42" || m.CustomerIdentifiers == nil || m.CustomerIdentifiers.CioID != "03000001" {
		t.Errorf("unexpected person: %#v", m)
	}
	if m.CampaignID == nil || *m.CampaignID != 23 || m.ActionID == nil || *m.ActionID != 215 || m.NewsletterID != nil || m.BroadcastID != nil {
		t.Errorf("unexpected source ids: %#v", m)
	}
	if !reflect.DeepEqual(m.Metrics, map[string]int64{"sent": 1619137768, "delivered": 1619137768}) {
		t.Errorf("unexpected metrics: %#v", m.Metrics)
	}
	if !reflect.DeepEqual(m.TrackedResponses, map[string]customerio.TrackedResponse{"how-satisfied": {ID: 1, TS: 1619137800}}) {
		t.Errorf("unexpected tracked responses: %#v", m.TrackedResponses)
	}
}

func TestListMessages(t *testing.T) {
	response := `{"messages":[` + testMessage + `],"next":"djJmb28="}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/messages", url.Values{
			"start":                 {"djJiYXI="},
			"limit":                 {"2"},
			"type":                  {"email"},
			"metric":                {"delivered"},
			"drafts":                {"true"},
			"campaign_id":           {"23"},
			"start_ts":              {"1619000000"},
			"end_ts":                {"1619999999"},
			"get_tracked_responses": {"true"},
		})
	})
	defer srv.Close()

	page, err := api.ListMessages(context.Background(), customerio.ListMessagesOptions{
		Start:               "djJiYXI=",
		Limit:               2,
		Type:                "email",
		Metric:              "delivered",
		Drafts:              true,
		CampaignID:          23,
		StartTS:             1619000000,
		EndTS:               1619999999,
		GetTrackedResponses: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "djJmb28=" || len(page.Messages) != 1 {
		t.Fatalf("unexpected page: %#v", page)
	}
	checkTestMessage(t, &page.Messages[0])
}

func TestListMessagesNewsletterAndAction(t *testing.T) {
	for _, tc := range []struct {
		name  string
		opts  customerio.ListMessagesOptions
		query url.Values
	}{
		{"newsletter", customerio.ListMessagesOptions{NewsletterID: 7}, url.Values{"newsletter_id": {"7"}}},
		{"action", customerio.ListMessagesOptions{ActionID: 215}, url.Values{"action_id": {"215"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api, srv := broadcastReadServer(t, http.StatusOK, `{"messages":[],"next":""}`, func(req *http.Request) {
				expectBroadcastGet(t, req, "/v1/messages", tc.query)
			})
			defer srv.Close()

			if _, err := api.ListMessages(context.Background(), tc.opts); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestListMessagesDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"messages":[],"next":""}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/messages", nil)
		if req.URL.RawQuery != "" {
			t.Errorf("expected no query, got %q", req.URL.RawQuery)
		}
	})
	defer srv.Close()

	page, err := api.ListMessages(context.Background(), customerio.ListMessagesOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "" || len(page.Messages) != 0 {
		t.Errorf("unexpected page: %#v", page)
	}
}

func TestListMessagesError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusBadRequest, `{"meta":{"error":"must only specify one of campaign_id, action_id, or newsletter_id"}}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/messages", url.Values{
			"campaign_id":   {"23"},
			"newsletter_id": {"7"},
		})
	})
	defer srv.Close()

	page, err := api.ListMessages(context.Background(), customerio.ListMessagesOptions{CampaignID: 23, NewsletterID: 7})
	if page != nil {
		t.Errorf("expected no page, got %#v", page)
	}
	checkStatusError(t, err, http.StatusBadRequest)
}

func TestGetMessage(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"message":`+testMessage+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/messages/ag1q6QWq6QUBAAF4_CGoeVX7mFkDbRFu7ek=", url.Values{
			"get_tracked_responses": {"true"},
		})
	})
	defer srv.Close()

	m, err := api.GetMessage(context.Background(), "ag1q6QWq6QUBAAF4_CGoeVX7mFkDbRFu7ek=", customerio.GetMessageOptions{GetTrackedResponses: true})
	if err != nil {
		t.Fatal(err)
	}
	checkTestMessage(t, m)
}

func TestGetMessageDefaultsAndEscapes(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"message":{"id":"a/b c"}}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/messages/a%2Fb%20c", nil)
		if req.URL.RawQuery != "" {
			t.Errorf("expected no query, got %q", req.URL.RawQuery)
		}
	})
	defer srv.Close()

	m, err := api.GetMessage(context.Background(), "a/b c", customerio.GetMessageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if m.ID != "a/b c" || m.TrackedResponses != nil {
		t.Errorf("unexpected delivery: %#v", m)
	}
}

func TestGetMessageError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"meta":{"error":"not found"}}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/messages/missing", nil)
	})
	defer srv.Close()

	m, err := api.GetMessage(context.Background(), "missing", customerio.GetMessageOptions{})
	if m != nil {
		t.Errorf("expected no delivery, got %#v", m)
	}
	checkStatusError(t, err, http.StatusNotFound)
}

func TestGetArchivedMessage(t *testing.T) {
	response := `{"archived_message":{"id":"ag1q6QWq6QUBAAF4_CGoeVX7mFkDbRFu7ek=","from":"sender@example.com","reply_to":"replies@example.com","bcc":"bcc@example.com","cc":"cc@example.com","recipient":"person@example.com","subject":"Hello","body":"<p>Hi</p>","url":"","request_method":"","forgotten":false}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/messages/ag1q6QWq6QUBAAF4_CGoeVX7mFkDbRFu7ek=/archived_message", nil)
	})
	defer srv.Close()

	a, err := api.GetArchivedMessage(context.Background(), "ag1q6QWq6QUBAAF4_CGoeVX7mFkDbRFu7ek=")
	if err != nil {
		t.Fatal(err)
	}
	want := customerio.ArchivedMessage{
		ID:        "ag1q6QWq6QUBAAF4_CGoeVX7mFkDbRFu7ek=",
		Body:      "<p>Hi</p>",
		From:      "sender@example.com",
		ReplyTo:   "replies@example.com",
		Recipient: "person@example.com",
		Subject:   "Hello",
		CC:        "cc@example.com",
		BCC:       "bcc@example.com",
	}
	if !reflect.DeepEqual(*a, want) {
		t.Errorf("unexpected archived message: %#v", *a)
	}
}

func TestGetArchivedMessageWebhookAndEscapes(t *testing.T) {
	response := `{"archived_message":{"id":"a/b","recipient":"","url":"https://example.com/hook","request_method":"POST","forgotten":true}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/messages/a%2Fb/archived_message", nil)
	})
	defer srv.Close()

	a, err := api.GetArchivedMessage(context.Background(), "a/b")
	if err != nil {
		t.Fatal(err)
	}
	if a.URL != "https://example.com/hook" || a.RequestMethod != "POST" || !a.Forgotten {
		t.Errorf("unexpected archived message: %#v", *a)
	}
}

func TestGetArchivedMessageHeaders(t *testing.T) {
	for _, tc := range []struct {
		name    string
		headers string
		want    *[]customerio.ArchivedMessageHeader
	}{
		{"list", `[{"name":"X-Mailgun-Tag","value":"my-cool-tag"},{"name":"X-Custom-Header","value":"custom-value"}]`, &[]customerio.ArchivedMessageHeader{{Name: "X-Mailgun-Tag", Value: "my-cool-tag"}, {Name: "X-Custom-Header", Value: "custom-value"}}},
		{"empty", `[]`, &[]customerio.ArchivedMessageHeader{}},
		{"null", `null`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := `{"archived_message":{"id":"abc","from":"sender@example.com","reply_to":"","bcc":"","cc":"","recipient":"person@example.com","subject":"Hello","body":"<p>Hi</p>","url":"","request_method":"","headers":` + tc.headers + `,"forgotten":false,"hide_body":false}}`
			api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
				expectBroadcastGet(t, req, "/v1/messages/abc/archived_message", nil)
			})
			defer srv.Close()

			a, err := api.GetArchivedMessage(context.Background(), "abc")
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(a.Headers, tc.want) {
				t.Errorf("want %#v got %#v", tc.want, a.Headers)
			}
			if a.Subject != "Hello" || a.Recipient != "person@example.com" {
				t.Errorf("unexpected archived message: %#v", *a)
			}
		})
	}
}

// TestArchivedMessageStaysComparable fails to compile if ArchivedMessage
// gains a field that makes it incomparable, which would break callers that
// compare archived messages with ==.
func TestArchivedMessageStaysComparable(t *testing.T) {
	a := customerio.ArchivedMessage{ID: "abc", Headers: &[]customerio.ArchivedMessageHeader{{Name: "X-Tag", Value: "v"}}}
	b := a
	if a != b {
		t.Error("expected equal archived messages")
	}
}

func TestGetArchivedMessageError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusTooManyRequests, `{"meta":{"error":"rate limited"}}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/messages/abc/archived_message", nil)
	})
	defer srv.Close()

	a, err := api.GetArchivedMessage(context.Background(), "abc")
	if a != nil {
		t.Errorf("expected no archived message, got %#v", a)
	}
	checkStatusError(t, err, http.StatusTooManyRequests)
}

func TestMessagesRejectEmptyID(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()

	m, err := api.GetMessage(context.Background(), "", customerio.GetMessageOptions{})
	if m != nil {
		t.Errorf("expected no delivery, got %#v", m)
	}
	checkParamError(t, err, "messageID")

	a, err := api.GetArchivedMessage(context.Background(), "")
	if a != nil {
		t.Errorf("expected no archived message, got %#v", a)
	}
	checkParamError(t, err, "messageID")
}
