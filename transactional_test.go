package customerio_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/customerio/go-customerio/v3"
)

var (
	testDeliveryID = "ABCDEFG"
	testQueuedAt   = 1500111111
)

func transactionalServer(t *testing.T, verify func(request []byte)) (*customerio.APIClient, *httptest.Server) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		b, err := io.ReadAll(req.Body)
		if err != nil {
			t.Error(err)
		}
		defer func() {
			_ = req.Body.Close()
		}()

		verify(b)

		if _, err := w.Write([]byte(`{
				"delivery_id": "` + testDeliveryID + `",
				"queued_at": ` + strconv.Itoa(testQueuedAt) + `
			  }`)); err != nil {
			t.Error(err)
		}
	}))

	api := customerio.NewAPIClient("myKey")
	api.URL = srv.URL

	return api, srv
}

// transactionalAPIServer answers every request with the given status and body,
// after handing the request and its body to verify.
func transactionalAPIServer(t *testing.T, status int, response string, verify func(req *http.Request, body []byte)) (*customerio.APIClient, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		b, err := io.ReadAll(req.Body)
		if err != nil {
			t.Error(err)
		}
		defer func() { _ = req.Body.Close() }()
		if verify != nil {
			verify(req, b)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))

	api := customerio.NewAPIClient("myKey")
	api.URL = srv.URL

	return api, srv
}

// transactionalAPIServerNeverCalled fails the test if the client sends any request.
func transactionalAPIServerNeverCalled(t *testing.T) (*customerio.APIClient, *httptest.Server) {
	t.Helper()
	return transactionalAPIServer(t, http.StatusOK, `{}`, func(req *http.Request, _ []byte) {
		t.Errorf("server must not be called, got %s %s", req.Method, req.URL.Path)
	})
}

// expectTransactionalGet checks the method, path, auth header and empty body of a read call.
func expectTransactionalGet(t *testing.T, req *http.Request, body []byte, path string) {
	t.Helper()
	if req.Method != "GET" {
		t.Errorf("expected GET, got %s", req.Method)
	}
	if req.URL.EscapedPath() != path {
		t.Errorf("expected %s, got %s", path, req.URL.EscapedPath())
	}
	if got := req.Header.Get("Authorization"); got != "Bearer myKey" {
		t.Errorf("expected Authorization %q, got %q", "Bearer myKey", got)
	}
	if len(body) != 0 {
		t.Errorf("expected empty body, got %q", string(body))
	}
}

const testTransactionalContent = `{"id":139,"name":"Receipt","created":1552341937,"updated":1552341938,"body":"<p>hi</p>","language":"fr","type":"email","from":"from@example.com","from_id":1,"reply_to":"reply@example.com","reply_to_id":null,"preprocessor":"premailer","recipient":"{{customer.email}}","subject":"Your receipt","cc":"","bcc":"","fake_bcc":false,"preheader_text":"Thanks","body_plain":"hi","body_amp":"","headers":"{\"X-Tag\":\"receipt\"}"}`

func checkTransactionalContent(t *testing.T, c *customerio.TransactionalContent) {
	t.Helper()
	if c == nil {
		t.Fatal("expected content")
	}
	if c.ID != 139 || c.Name != "Receipt" || c.Language != "fr" || c.Type != "email" {
		t.Errorf("unexpected content: %#v", c)
	}
	if c.Created != 1552341937 || c.Updated != 1552341938 {
		t.Errorf("unexpected timestamps: %d %d", c.Created, c.Updated)
	}
	if c.FromID == nil || *c.FromID != 1 {
		t.Errorf("expected from_id 1, got %v", c.FromID)
	}
	if c.ReplyToID != nil {
		t.Errorf("expected nil reply_to_id, got %v", *c.ReplyToID)
	}
	if c.Subject != "Your receipt" || c.Recipient != "{{customer.email}}" {
		t.Errorf("unexpected subject or recipient: %q %q", c.Subject, c.Recipient)
	}
	if c.Headers != `{"X-Tag":"receipt"}` {
		t.Errorf("unexpected headers: %q", c.Headers)
	}
	if c.BodyPlain == nil || *c.BodyPlain != "hi" {
		t.Errorf("expected body_plain hi, got %v", c.BodyPlain)
	}
}

func TestTransactionalContentPushFields(t *testing.T) {
	cases := []struct {
		name string
		json string
		want customerio.TransactionalContent
	}{
		{
			"custom payload",
			`{"id":1,"type":"push","recipient":"all","custom_payload":true,"payload_ios":"{\"aps\":{}}","payload_android":"{\"message\":{}}"}`,
			customerio.TransactionalContent{ID: 1, Type: "push", Recipient: "all", CustomPayload: true, PayloadIOS: `{"aps":{}}`, PayloadAndroid: `{"message":{}}`},
		},
		{
			"silent push",
			`{"id":2,"type":"push","recipient":"all","push_mode":"background","custom_data":{"k":"v"}}`,
			customerio.TransactionalContent{ID: 2, Type: "push", Recipient: "all", PushMode: "background", CustomData: map[string]string{"k": "v"}},
		},
		{
			"email has no push fields or body_plain",
			`{"id":3,"type":"email"}`,
			customerio.TransactionalContent{ID: 3, Type: "email"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got customerio.TransactionalContent
			if err := json.Unmarshal([]byte(c.json), &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("want %#v got %#v", c.want, got)
			}
		})
	}
}

func TestListTransactionalMessages(t *testing.T) {
	response := `{"messages":[{"id":2,"name":"password reset","description":"resets a password","send_to_unsubscribed":true,"link_tracking":true,"open_tracking":false,"hide_message_body":false,"queue_drafts":false,"trigger_name":"password_reset","created_at":1552341937,"updated_at":1552341938},{"id":3,"name":"receipt","trigger_name":""}]}`
	api, srv := transactionalAPIServer(t, http.StatusOK, response, func(req *http.Request, body []byte) {
		expectTransactionalGet(t, req, body, "/v1/transactional")
	})
	defer srv.Close()

	msgs, err := api.ListTransactionalMessages(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []customerio.TransactionalMessage{
		{ID: 2, Name: "password reset", Description: "resets a password", SendToUnsubscribed: true, LinkTracking: true, TriggerName: "password_reset", CreatedAt: 1552341937, UpdatedAt: 1552341938},
		{ID: 3, Name: "receipt"},
	}
	if !reflect.DeepEqual(msgs, want) {
		t.Errorf("want %#v got %#v", want, msgs)
	}
}

func TestListTransactionalMessagesError(t *testing.T) {
	api, srv := transactionalAPIServer(t, http.StatusUnauthorized, `{"meta":{"error":"unauthorized"}}`, nil)
	defer srv.Close()

	_, err := api.ListTransactionalMessages(context.Background())
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, cioErr.StatusCode())
	}
}

func TestGetTransactionalMessage(t *testing.T) {
	api, srv := transactionalAPIServer(t, http.StatusOK, `{"message":{"id":2,"name":"password reset","queue_drafts":true,"trigger_name":"password_reset"}}`, func(req *http.Request, body []byte) {
		expectTransactionalGet(t, req, body, "/v1/transactional/2")
	})
	defer srv.Close()

	msg, err := api.GetTransactionalMessage(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if msg.ID != 2 || msg.Name != "password reset" || !msg.QueueDrafts || msg.TriggerName != "password_reset" {
		t.Errorf("unexpected message: %#v", msg)
	}
}

func TestGetTransactionalMessageInvalidID(t *testing.T) {
	api, srv := transactionalAPIServerNeverCalled(t)
	defer srv.Close()

	_, err := api.GetTransactionalMessage(context.Background(), 0)
	checkParamError(t, err, "transactionalID")
}

func TestGetTransactionalMessageNotFound(t *testing.T) {
	api, srv := transactionalAPIServer(t, http.StatusNotFound, `{"errors":[{"detail":"not found","status":"404"}]}`, nil)
	defer srv.Close()

	_, err := api.GetTransactionalMessage(context.Background(), 2)
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, cioErr.StatusCode())
	}
}

func TestGetTransactionalMessageContents(t *testing.T) {
	api, srv := transactionalAPIServer(t, http.StatusOK, `{"contents":[`+testTransactionalContent+`]}`, func(req *http.Request, body []byte) {
		expectTransactionalGet(t, req, body, "/v1/transactional/2/contents")
	})
	defer srv.Close()

	contents, err := api.GetTransactionalMessageContents(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(contents) != 1 {
		t.Fatalf("expected 1 content, got %d", len(contents))
	}
	checkTransactionalContent(t, &contents[0])
}

func TestGetTransactionalMessageContentsInvalidID(t *testing.T) {
	api, srv := transactionalAPIServerNeverCalled(t)
	defer srv.Close()

	_, err := api.GetTransactionalMessageContents(context.Background(), -1)
	checkParamError(t, err, "transactionalID")
}

func TestGetTransactionalMessageContent(t *testing.T) {
	api, srv := transactionalAPIServer(t, http.StatusOK, `{"content":`+testTransactionalContent+`}`, func(req *http.Request, body []byte) {
		expectTransactionalGet(t, req, body, "/v1/transactional/2/contents/139")
	})
	defer srv.Close()

	content, err := api.GetTransactionalMessageContent(context.Background(), 2, 139)
	if err != nil {
		t.Fatal(err)
	}
	checkTransactionalContent(t, content)
}

func TestGetTransactionalMessageContentInvalidIDs(t *testing.T) {
	api, srv := transactionalAPIServerNeverCalled(t)
	defer srv.Close()

	_, err := api.GetTransactionalMessageContent(context.Background(), 0, 139)
	checkParamError(t, err, "transactionalID")
	_, err = api.GetTransactionalMessageContent(context.Background(), 2, 0)
	checkParamError(t, err, "contentID")
}

func TestGetTransactionalMessageLanguage(t *testing.T) {
	// The API reference shows this answer as a one-item array; an object
	// must decode the same way.
	for name, response := range map[string]string{
		"array":  `{"content":[` + testTransactionalContent + `]}`,
		"object": `{"content":` + testTransactionalContent + `}`,
	} {
		t.Run(name, func(t *testing.T) {
			api, srv := transactionalAPIServer(t, http.StatusOK, response, func(req *http.Request, body []byte) {
				expectTransactionalGet(t, req, body, "/v1/transactional/2/language/fr%2FCA")
			})
			defer srv.Close()

			content, err := api.GetTransactionalMessageLanguage(context.Background(), 2, "fr/CA")
			if err != nil {
				t.Fatal(err)
			}
			checkTransactionalContent(t, content)
		})
	}
}

func TestGetTransactionalMessageLanguageInvalidParams(t *testing.T) {
	api, srv := transactionalAPIServerNeverCalled(t)
	defer srv.Close()

	_, err := api.GetTransactionalMessageLanguage(context.Background(), 0, "fr")
	checkParamError(t, err, "transactionalID")
	_, err = api.GetTransactionalMessageLanguage(context.Background(), 2, "")
	checkParamError(t, err, "language")
}

func TestUpdateTransactionalMessageContent(t *testing.T) {
	api, srv := transactionalAPIServer(t, http.StatusOK, `{"content":[`+testTransactionalContent+`]}`, func(req *http.Request, body []byte) {
		if req.Method != "PUT" {
			t.Errorf("expected PUT, got %s", req.Method)
		}
		if req.URL.Path != "/v1/transactional/2/content/139" {
			t.Errorf("expected /v1/transactional/2/content/139, got %s", req.URL.Path)
		}
		if got := req.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("expected Content-Type application/json, got %q", got)
		}

		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}
		// Fields left nil must be absent; an empty ImageURL must be sent.
		want := map[string]any{
			"body":       "<p>hi</p>",
			"subject":    "Your receipt",
			"image_url":  "",
			"from_id":    float64(1),
			"body_plain": "hi",
			"headers":    []any{map[string]any{"name": "X-Tag", "value": "receipt"}},
		}
		if !reflect.DeepEqual(payload, want) {
			t.Errorf("body mismatch: want %#v got %#v", want, payload)
		}
	})
	defer srv.Close()

	body, subject, imageURL, fromID, bodyPlain := "<p>hi</p>", "Your receipt", "", 1, "hi"
	content, err := api.UpdateTransactionalMessageContent(context.Background(), 2, 139, &customerio.UpdateTransactionalContentRequest{
		Body:      &body,
		Subject:   &subject,
		ImageURL:  &imageURL,
		FromID:    &fromID,
		BodyPlain: &bodyPlain,
		Headers:   &[]customerio.TransactionalHeader{{Name: "X-Tag", Value: "receipt"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	checkTransactionalContent(t, content)
}

func TestUpdateTransactionalContentRequestHeaders(t *testing.T) {
	tests := []struct {
		name    string
		headers *[]customerio.TransactionalHeader
		want    string
	}{
		{"nil keeps the current headers", nil, `{}`},
		{"empty slice clears them", &[]customerio.TransactionalHeader{}, `{"headers":[]}`},
		{"headers are sent", &[]customerio.TransactionalHeader{{Name: "X-Tag", Value: "receipt"}}, `{"headers":[{"name":"X-Tag","value":"receipt"}]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(customerio.UpdateTransactionalContentRequest{Headers: tt.headers})
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != tt.want {
				t.Errorf("want %s got %s", tt.want, b)
			}
		})
	}
}

func TestUpdateTransactionalMessageContentInvalidParams(t *testing.T) {
	api, srv := transactionalAPIServerNeverCalled(t)
	defer srv.Close()

	req := &customerio.UpdateTransactionalContentRequest{}
	_, err := api.UpdateTransactionalMessageContent(context.Background(), 0, 139, req)
	checkParamError(t, err, "transactionalID")
	_, err = api.UpdateTransactionalMessageContent(context.Background(), 2, 0, req)
	checkParamError(t, err, "contentID")
	_, err = api.UpdateTransactionalMessageContent(context.Background(), 2, 139, nil)
	checkParamError(t, err, "req")
}

func TestUpdateTransactionalMessageContentError(t *testing.T) {
	api, srv := transactionalAPIServer(t, http.StatusConflict, `{"meta":{"error":"unpublished changes"}}`, nil)
	defer srv.Close()

	body := "hi"
	_, err := api.UpdateTransactionalMessageContent(context.Background(), 2, 139, &customerio.UpdateTransactionalContentRequest{Body: &body})
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusConflict {
		t.Errorf("expected status %d, got %d", http.StatusConflict, cioErr.StatusCode())
	}
}

func TestUpdateTransactionalMessageLanguage(t *testing.T) {
	api, srv := transactionalAPIServer(t, http.StatusOK, `{"content":`+testTransactionalContent+`}`, func(req *http.Request, body []byte) {
		if req.Method != "PUT" {
			t.Errorf("expected PUT, got %s", req.Method)
		}
		if req.URL.Path != "/v1/transactional/2/language/fr" {
			t.Errorf("expected /v1/transactional/2/language/fr, got %s", req.URL.Path)
		}
		if string(body) != `{"preheader_text":"Merci"}` {
			t.Errorf("unexpected body %s", body)
		}
	})
	defer srv.Close()

	preheader := "Merci"
	content, err := api.UpdateTransactionalMessageLanguage(context.Background(), 2, "fr", &customerio.UpdateTransactionalContentRequest{PreheaderText: &preheader})
	if err != nil {
		t.Fatal(err)
	}
	checkTransactionalContent(t, content)
}

func TestUpdateTransactionalMessageLanguageInvalidParams(t *testing.T) {
	api, srv := transactionalAPIServerNeverCalled(t)
	defer srv.Close()

	req := &customerio.UpdateTransactionalContentRequest{}
	_, err := api.UpdateTransactionalMessageLanguage(context.Background(), 0, "fr", req)
	checkParamError(t, err, "transactionalID")
	_, err = api.UpdateTransactionalMessageLanguage(context.Background(), 2, "", req)
	checkParamError(t, err, "language")
	_, err = api.UpdateTransactionalMessageLanguage(context.Background(), 2, "fr", nil)
	checkParamError(t, err, "req")
}

func TestTransactionalResponseSendAt(t *testing.T) {
	var scheduled customerio.TransactionalResponse
	if err := json.Unmarshal([]byte(`{"delivery_id":"ABC","queued_at":1500111111,"send_at":1500200000}`), &scheduled); err != nil {
		t.Fatal(err)
	}
	if scheduled.SendAt == nil || !scheduled.SendAt.Equal(time.Unix(1500200000, 0)) {
		t.Errorf("expected send_at 1500200000, got %v", scheduled.SendAt)
	}

	var immediate customerio.TransactionalResponse
	if err := json.Unmarshal([]byte(`{"delivery_id":"ABC","queued_at":1500111111}`), &immediate); err != nil {
		t.Fatal(err)
	}
	if immediate.SendAt != nil {
		t.Errorf("expected nil send_at, got %v", *immediate.SendAt)
	}
}

func TestSendRequestOptionalFields(t *testing.T) {
	yes := true
	cases := []struct {
		name string
		req  any
		want map[string]any
	}{
		{"email", customerio.SendEmailRequest{AutoCreate: &yes}, map[string]any{"auto_create": true}},
		{"push", customerio.SendPushRequest{AutoCreate: &yes}, map[string]any{"auto_create": true}},
		{"sms", customerio.SendSMSRequest{AutoCreate: &yes, Tracked: &yes}, map[string]any{"auto_create": true, "tracked": true}},
		{"inbox", customerio.SendInboxMessageRequest{AutoCreate: &yes, To: "someone"}, map[string]any{"auto_create": true, "to": "someone"}},
		{"in_app", customerio.SendInAppRequest{AutoCreate: &yes}, map[string]any{"auto_create": true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, err := json.Marshal(c.req)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			// identifiers has no omitempty, so it is always present.
			delete(got, "identifiers")
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("want %#v got %#v", c.want, got)
			}
		})
	}
}
