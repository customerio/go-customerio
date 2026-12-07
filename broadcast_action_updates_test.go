package customerio_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestBroadcastActionUpdatesRejectInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()
	req := &customerio.UpdateBroadcastActionRequest{}

	_, err := api.UpdateBroadcastAction(ctx, 0, 96, req)
	checkParamError(t, err, "broadcastID")
	_, err = api.UpdateBroadcastAction(ctx, 2, 0, req)
	checkParamError(t, err, "actionID")
	_, err = api.UpdateBroadcastAction(ctx, 2, 96, nil)
	checkParamError(t, err, "req")
	_, err = api.UpdateBroadcastActionLanguage(ctx, 0, 96, "fr", req)
	checkParamError(t, err, "broadcastID")
	_, err = api.UpdateBroadcastActionLanguage(ctx, 2, 0, "fr", req)
	checkParamError(t, err, "actionID")
	_, err = api.UpdateBroadcastActionLanguage(ctx, 2, 96, "", req)
	checkParamError(t, err, "language")
	_, err = api.UpdateBroadcastActionLanguage(ctx, 2, 96, "fr", nil)
	checkParamError(t, err, "req")
}

// expectBroadcastPut checks the method, path, auth and content type of a
// broadcast action update.
func expectBroadcastPut(t *testing.T, req *http.Request, path string) {
	t.Helper()
	if req.Method != "PUT" {
		t.Errorf("expected PUT, got %s", req.Method)
	}
	if req.URL.EscapedPath() != path {
		t.Errorf("expected %s, got %s", path, req.URL.EscapedPath())
	}
	if got := req.Header.Get("Authorization"); got != "Bearer myKey" {
		t.Errorf("expected Authorization %q, got %q", "Bearer myKey", got)
	}
	if got := req.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", got)
	}
}

func TestUpdateBroadcastAction(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"action":`+testBroadcastAction+`}`, func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/broadcasts/2/actions/96")

		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}
		// Fields left nil must be absent; an empty PreheaderText must be sent.
		want := map[string]any{
			"body":           "<p>hi</p>",
			"recipient":      "{{customer.email}}",
			"sending_state":  "draft",
			"subject":        "Hello",
			"from_id":        float64(1),
			"reply_to_id":    float64(3),
			"preheader_text": "",
			"body_amp":       "<p>amp</p>",
			"body_plain":     "hi",
			"headers":        []any{map[string]any{"name": "X-Tag", "value": "welcome"}},
		}
		if !reflect.DeepEqual(payload, want) {
			t.Errorf("body mismatch: want %#v got %#v", want, payload)
		}
	})
	defer srv.Close()

	body, recipient, state, subject, preheader, amp, plain := "<p>hi</p>", "{{customer.email}}", "draft", "Hello", "", "<p>amp</p>", "hi"
	fromID, replyToID := 1, 3
	action, err := api.UpdateBroadcastAction(context.Background(), 2, 96, &customerio.UpdateBroadcastActionRequest{
		Body:          &body,
		Recipient:     &recipient,
		SendingState:  &state,
		Subject:       &subject,
		FromID:        &fromID,
		ReplyToID:     &replyToID,
		PreheaderText: &preheader,
		BodyAMP:       &amp,
		BodyPlain:     &plain,
		Headers:       []customerio.BroadcastActionHeader{{Name: "X-Tag", Value: "welcome"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	checkBroadcastAction(t, action)
}

func TestUpdateBroadcastActionWebhook(t *testing.T) {
	response := `{"action":{"id":"98","broadcast_id":2,"type":"webhook","url":"https://example.com/hook","request_method":"PUT"}}`
	api, srv := importServer(t, http.StatusOK, response, func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/broadcasts/2/actions/98")
		if string(body) != `{"url":"https://example.com/hook","method":"put"}` {
			t.Errorf("unexpected body %s", body)
		}
	})
	defer srv.Close()

	hook, method := "https://example.com/hook", "put"
	action, err := api.UpdateBroadcastAction(context.Background(), 2, 98, &customerio.UpdateBroadcastActionRequest{URL: &hook, Method: &method})
	if err != nil {
		t.Fatal(err)
	}
	if action.ID != 98 || action.URL != "https://example.com/hook" || action.RequestMethod != "PUT" {
		t.Errorf("unexpected action: %#v", action)
	}
}

func TestUpdateBroadcastActionEmptyRequest(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"action":`+testBroadcastAction+`}`, func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/broadcasts/2/actions/96")
		if string(body) != `{}` {
			t.Errorf("expected an empty object, got %s", body)
		}
	})
	defer srv.Close()

	if _, err := api.UpdateBroadcastAction(context.Background(), 2, 96, &customerio.UpdateBroadcastActionRequest{}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateBroadcastActionError(t *testing.T) {
	api, srv := importServer(t, http.StatusConflict, `{"meta":{"error":"unpublished changes"}}`, nil)
	defer srv.Close()

	body := "hi"
	_, err := api.UpdateBroadcastAction(context.Background(), 2, 96, &customerio.UpdateBroadcastActionRequest{Body: &body})
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusConflict {
		t.Errorf("expected status %d, got %d", http.StatusConflict, cioErr.StatusCode())
	}
}

func TestUpdateBroadcastActionLanguage(t *testing.T) {
	response := `{"action":{"id":"97","broadcast_id":2,"multi_language_branch_action_id":23,"type":"twilio","language":"pt/BR","body":"Oi","image_url":""}}`
	api, srv := importServer(t, http.StatusOK, response, func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/broadcasts/2/actions/97/language/pt%2FBR")
		if string(body) != `{"body":"Oi","image_url":""}` {
			t.Errorf("unexpected body %s", body)
		}
	})
	defer srv.Close()

	body, imageURL := "Oi", ""
	action, err := api.UpdateBroadcastActionLanguage(context.Background(), 2, 97, "pt/BR", &customerio.UpdateBroadcastActionRequest{Body: &body, ImageURL: &imageURL})
	if err != nil {
		t.Fatal(err)
	}
	if action.ID != 97 || action.Language != "pt/BR" || action.Body != "Oi" {
		t.Errorf("unexpected action: %#v", action)
	}
}
