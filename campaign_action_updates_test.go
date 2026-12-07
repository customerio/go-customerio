package customerio_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestCampaignActionUpdatesRejectInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()
	req := &customerio.UpdateBroadcastActionRequest{}

	_, err := api.UpdateCampaignAction(ctx, 0, 96, req)
	checkParamError(t, err, "campaignID")
	_, err = api.UpdateCampaignAction(ctx, 5, 0, req)
	checkParamError(t, err, "actionID")
	_, err = api.UpdateCampaignAction(ctx, 5, -1, req)
	checkParamError(t, err, "actionID")
	_, err = api.UpdateCampaignAction(ctx, 5, 96, nil)
	checkParamError(t, err, "req")
	_, err = api.UpdateCampaignActionLanguage(ctx, -5, 96, "fr", req)
	checkParamError(t, err, "campaignID")
	_, err = api.UpdateCampaignActionLanguage(ctx, 5, 0, "fr", req)
	checkParamError(t, err, "actionID")
	_, err = api.UpdateCampaignActionLanguage(ctx, 5, 96, "", req)
	checkParamError(t, err, "language")
	_, err = api.UpdateCampaignActionLanguage(ctx, 5, 96, "fr", nil)
	checkParamError(t, err, "req")
}

func TestUpdateCampaignAction(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"action":`+testCampaignAction+`}`, func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/campaigns/5/actions/96")

		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}
		// Fields left nil must be absent; an empty PreheaderText must be sent.
		want := map[string]any{
			"body":           "<p>hi</p>",
			"recipient":      "{{customer.email}}",
			"sending_state":  "automatic",
			"subject":        "Hello",
			"from_id":        float64(1),
			"reply_to_id":    float64(3),
			"preheader_text": "",
			"body_amp":       "<amp>",
			"body_plain":     "hi",
			"headers":        []any{map[string]any{"name": "X-Tag", "value": "welcome"}},
		}
		if !reflect.DeepEqual(payload, want) {
			t.Errorf("body mismatch: want %#v got %#v", want, payload)
		}
	})
	defer srv.Close()

	body, recipient, state, subject, preheader, amp, plain := "<p>hi</p>", "{{customer.email}}", "automatic", "Hello", "", "<amp>", "hi"
	fromID, replyToID := 1, 3
	action, err := api.UpdateCampaignAction(context.Background(), 5, 96, &customerio.UpdateBroadcastActionRequest{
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
	checkCampaignAction(t, action)
}

func TestUpdateCampaignActionWebhook(t *testing.T) {
	response := `{"action":{"id":"98","campaign_id":5,"type":"webhook","url":"https://example.com/hook","request_method":"put","headers":"[]"}}`
	api, srv := importServer(t, http.StatusOK, response, func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/campaigns/5/actions/98")
		if string(body) != `{"url":"https://example.com/hook","method":"put"}` {
			t.Errorf("unexpected body %s", body)
		}
	})
	defer srv.Close()

	hook, method := "https://example.com/hook", "put"
	action, err := api.UpdateCampaignAction(context.Background(), 5, 98, &customerio.UpdateBroadcastActionRequest{URL: &hook, Method: &method})
	if err != nil {
		t.Fatal(err)
	}
	want := customerio.CampaignAction{ID: 98, CampaignID: 5, Type: "webhook", URL: "https://example.com/hook", RequestMethod: "put", Headers: "[]"}
	if !reflect.DeepEqual(*action, want) {
		t.Errorf("want %#v got %#v", want, *action)
	}
}

func TestUpdateCampaignActionEmptyRequest(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"action":`+testCampaignAction+`}`, func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/campaigns/5/actions/96")
		if string(body) != `{}` {
			t.Errorf("expected an empty object, got %s", body)
		}
	})
	defer srv.Close()

	if _, err := api.UpdateCampaignAction(context.Background(), 5, 96, &customerio.UpdateBroadcastActionRequest{}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateCampaignActionError(t *testing.T) {
	cases := []struct {
		status   int
		response string
	}{
		{http.StatusBadRequest, `{"errors":[{"detail":"campaign 5 does not have action 96","status":"400"}]}`},
		{http.StatusNotFound, `{"errors":[{"detail":"action id=96 not found","status":"404"}]}`},
		{http.StatusConflict, `{"meta":{"error":"unpublished changes"}}`},
	}
	for _, c := range cases {
		t.Run(http.StatusText(c.status), func(t *testing.T) {
			api, srv := importServer(t, c.status, c.response, nil)
			defer srv.Close()

			body := "hi"
			action, err := api.UpdateCampaignAction(context.Background(), 5, 96, &customerio.UpdateBroadcastActionRequest{Body: &body})
			checkStatusError(t, err, c.status)
			if action != nil {
				t.Errorf("expected nil action, got %#v", action)
			}
		})
	}
}

func TestUpdateCampaignActionLanguage(t *testing.T) {
	response := `{"action":{"id":"97","campaign_id":5,"multi_language_branch_action_id":23,"type":"twilio","language":"pt/BR","body":"Oi","image_url":""}}`
	api, srv := importServer(t, http.StatusOK, response, func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/campaigns/5/actions/97/language/pt%2FBR")
		if string(body) != `{"body":"Oi","image_url":""}` {
			t.Errorf("unexpected body %s", body)
		}
	})
	defer srv.Close()

	body, imageURL := "Oi", ""
	action, err := api.UpdateCampaignActionLanguage(context.Background(), 5, 97, "pt/BR", &customerio.UpdateBroadcastActionRequest{Body: &body, ImageURL: &imageURL})
	if err != nil {
		t.Fatal(err)
	}
	want := customerio.CampaignAction{ID: 97, CampaignID: 5, MultiLanguageBranchActionID: intPtr(23), Type: "twilio", Language: "pt/BR", Body: "Oi"}
	if !reflect.DeepEqual(*action, want) {
		t.Errorf("want %#v got %#v", want, *action)
	}
}

func TestUpdateCampaignActionLanguageError(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"errors":[{"detail":"language fr not found","status":"400"}]}`, func(req *http.Request, _ []byte) {
		expectBroadcastPut(t, req, "/v1/campaigns/5/actions/97/language/fr")
	})
	defer srv.Close()

	subject := "Bonjour"
	action, err := api.UpdateCampaignActionLanguage(context.Background(), 5, 97, "fr", &customerio.UpdateBroadcastActionRequest{Subject: &subject})
	checkStatusError(t, err, http.StatusBadRequest)
	if action != nil {
		t.Errorf("expected nil action, got %#v", action)
	}
}
