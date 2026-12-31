package customerio_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testCampaignAction = `{"id":"96","campaign_id":5,"parent_action_id":90,"deduplicate_id":"96:1552341937","name":"Welcome","layout":"basic","created":1552341937,"updated":1552341938,"body":"<p>hi</p>","type":"email","language":"","sending_state":"automatic","recipient":"{{customer.email}}","from":"from@example.com","from_id":1,"reply_to":"reply@example.com","reply_to_id":null,"preprocessor":"premailer","subject":"Hello","cc":"cc@example.com","bcc":"","fake_bcc":true,"preheader_text":"Hi","body_amp":"<amp>","headers":"{}"}`

func checkCampaignAction(t *testing.T, a *customerio.CampaignAction) {
	t.Helper()
	if a == nil {
		t.Fatal("expected action")
	}
	want := customerio.CampaignAction{
		ID:             96,
		CampaignID:     5,
		ParentActionID: intPtr(90),
		DeduplicateID:  "96:1552341937",
		Name:           "Welcome",
		Layout:         "basic",
		Created:        1552341937,
		Updated:        1552341938,
		Body:           "<p>hi</p>",
		Type:           "email",
		SendingState:   "automatic",
		Recipient:      "{{customer.email}}",
		From:           "from@example.com",
		FromID:         intPtr(1),
		ReplyTo:        "reply@example.com",
		Preprocessor:   "premailer",
		Subject:        "Hello",
		CC:             "cc@example.com",
		FakeBCC:        true,
		PreheaderText:  "Hi",
		BodyAMP:        "<amp>",
		Headers:        "{}",
	}
	if !reflect.DeepEqual(*a, want) {
		t.Errorf("want %#v got %#v", want, *a)
	}
}

func TestCampaignCallsRejectInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	_, err := api.GetCampaign(ctx, 0)
	checkParamError(t, err, "campaignID")
	_, err = api.GetCampaignActions(ctx, -1, customerio.BroadcastActionsOptions{})
	checkParamError(t, err, "campaignID")
	_, err = api.GetCampaignAction(ctx, 0, 96)
	checkParamError(t, err, "campaignID")
	_, err = api.GetCampaignAction(ctx, 5, 0)
	checkParamError(t, err, "actionID")
	_, err = api.GetCampaignActionLanguage(ctx, 0, 96, "fr")
	checkParamError(t, err, "campaignID")
	_, err = api.GetCampaignActionLanguage(ctx, 5, -2, "fr")
	checkParamError(t, err, "actionID")
	_, err = api.GetCampaignActionLanguage(ctx, 5, 96, "")
	checkParamError(t, err, "language")
	_, err = api.GetCampaignMessages(ctx, 0, customerio.CampaignMessagesOptions{})
	checkParamError(t, err, "campaignID")
}

func TestListCampaigns(t *testing.T) {
	response := `{"campaigns":[` +
		`{"id":5,"deduplicate_id":"5:1520467200","name":"Onboarding","description":"New signups","type":"segment","created":1520467200,"updated":1520467201,"active":true,"state":"running","actions":[{"id":96,"type":"email"}],"first_started":1520467202,"tags":["welcome"],"trigger_segment_ids":[90],"filter_segment_ids":[21,42]},` +
		`{"id":6,"name":"Birthday","state":"draft","actions":[],"tags":null,"frequency":"yearly","date_attribute":"birthday","timezone":"America/Chicago","use_customer_timezone":true,"start_hour":9,"start_minutes":30},` +
		`{"id":7,"name":"Signed up","state":"stopped","event_name":"signed_up"},` +
		`{"id":8,"name":"Accounts","state":"running","object_type_id":1,"filter_object_attributes":"{\"and\":[]}","filter_relationship_attributes":"{\"or\":[]}"}` +
		`]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns", nil)
	})
	defer srv.Close()

	campaigns, err := api.ListCampaigns(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []customerio.Campaign{{
		ID:                5,
		DeduplicateID:     "5:1520467200",
		Name:              "Onboarding",
		Description:       "New signups",
		Created:           1520467200,
		Updated:           1520467201,
		Active:            true,
		State:             "running",
		Actions:           []customerio.BroadcastActionSummary{{ID: 96, Type: "email"}},
		FirstStarted:      1520467202,
		Tags:              []string{"welcome"},
		TriggerSegmentIDs: []int{90},
		FilterSegmentIDs:  []int{21, 42},
	}, {
		ID:                  6,
		Name:                "Birthday",
		State:               "draft",
		Actions:             []customerio.BroadcastActionSummary{},
		Frequency:           "yearly",
		DateAttribute:       "birthday",
		Timezone:            "America/Chicago",
		UseCustomerTimezone: true,
		StartHour:           9,
		StartMinutes:        30,
	}, {
		ID:        7,
		Name:      "Signed up",
		State:     "stopped",
		EventName: "signed_up",
	}, {
		ID:                           8,
		Name:                         "Accounts",
		State:                        "running",
		ObjectTypeID:                 1,
		FilterObjectAttributes:       `{"and":[]}`,
		FilterRelationshipAttributes: `{"or":[]}`,
	}}
	if !reflect.DeepEqual(campaigns, want) {
		t.Errorf("want %#v got %#v", want, campaigns)
	}
}

func TestListCampaignsTriggerFields(t *testing.T) {
	// The API's shapes: webhook_id is a string, audience an object whose
	// filters are JSON strings, and the attribute triggers JSON strings. A
	// campaign of another kind leaves them out.
	base := `"deduplicate_id":"9:1700000000","description":"","type":"%s","created":1700000000,"updated":1700000001,"active":true,"state":"running","actions":[],"first_started":1700000002,"tags":[],"scheduled_start":0,"scheduled_start_should_backfill":false,"scheduled_stop":0,"scheduled_stop_should_sunset":false`
	response := `{"campaigns":[` +
		`{"id":9,"name":"Hook",` + fmt.Sprintf(base, "webhook") + `,"webhook_id":"c0ffee12"},` +
		`{"id":10,"name":"Members",` + fmt.Sprintf(base, "relationship") + `,"object_type_id":1,"filter_relationship_attributes":"{\"and\":[]}","audience":{"type":1,"person_filters":"{\"and\":[{\"attribute\":{\"field\":\"title\",\"operator\":\"eq\",\"value\":\"cto\"}}]}","relationship_filters":"{\"and\":[{\"relationship_attribute\":{\"type_id\":1,\"field\":\"role\",\"operator\":\"eq\",\"value\":\"admin\"}}]}"},"relationship_attribute_triggers":"{\"and\":[{\"relationship_attribute\":{\"type_id\":1,\"field\":\"trig\",\"operator\":\"eq\",\"value\":\"true\"}}]}"},` +
		`{"id":11,"name":"Accounts",` + fmt.Sprintf(base, "object") + `,"object_type_id":2,"audience":{"type":1},"object_attribute_triggers":"{\"and\":[{\"object_attribute\":{\"type_id\":2,\"field\":\"plan\",\"operator\":\"eq\",\"value\":\"pro\"}}]}"},` +
		`{"id":12,"name":"Onboarding",` + fmt.Sprintf(base, "segment") + `,"trigger_segment_ids":[90]}` +
		`]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns", nil)
	})
	defer srv.Close()

	campaigns, err := api.ListCampaigns(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(campaigns) != 4 {
		t.Fatalf("expected 4 campaigns, got %d", len(campaigns))
	}
	type fields struct {
		WebhookID                     string
		Audience                      *customerio.CampaignAudience
		ObjectAttributeTriggers       string
		RelationshipAttributeTriggers string
	}
	want := []fields{{
		WebhookID: "c0ffee12",
	}, {
		Audience: &customerio.CampaignAudience{
			Type:                1,
			PersonFilters:       `{"and":[{"attribute":{"field":"title","operator":"eq","value":"cto"}}]}`,
			RelationshipFilters: `{"and":[{"relationship_attribute":{"type_id":1,"field":"role","operator":"eq","value":"admin"}}]}`,
		},
		RelationshipAttributeTriggers: `{"and":[{"relationship_attribute":{"type_id":1,"field":"trig","operator":"eq","value":"true"}}]}`,
	}, {
		Audience:                &customerio.CampaignAudience{Type: 1},
		ObjectAttributeTriggers: `{"and":[{"object_attribute":{"type_id":2,"field":"plan","operator":"eq","value":"pro"}}]}`,
	}, {
		// Absent fields decode to their zero values.
	}}
	for i, c := range campaigns {
		got := fields{c.WebhookID, c.Audience, c.ObjectAttributeTriggers, c.RelationshipAttributeTriggers}
		if !reflect.DeepEqual(got, want[i]) {
			t.Errorf("campaign %d: want %#v got %#v", c.ID, want[i], got)
		}
	}
}

func TestGetCampaignAudienceTypeZero(t *testing.T) {
	// A relationship-triggered campaign whose audience is the person in the
	// relationship: type 0 and no filters, still a non-nil Audience.
	response := `{"campaign":{"id":10,"name":"Members","type":"relationship","state":"draft","active":false,"actions":[],"tags":[],"object_type_id":1,"audience":{"type":0}}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/10", nil)
	})
	defer srv.Close()

	c, err := api.GetCampaign(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if c.Audience == nil || *c.Audience != (customerio.CampaignAudience{Type: 0}) {
		t.Errorf("unexpected audience: %#v", c.Audience)
	}
	if c.WebhookID != "" || c.ObjectAttributeTriggers != "" || c.RelationshipAttributeTriggers != "" {
		t.Errorf("expected empty trigger fields: %#v", c)
	}
}

func TestListCampaignsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusUnauthorized, `{"meta":{"error":"unauthorized"}}`, nil)
	defer srv.Close()

	campaigns, err := api.ListCampaigns(context.Background())
	checkStatusError(t, err, http.StatusUnauthorized)
	if campaigns != nil {
		t.Errorf("expected nil campaigns, got %#v", campaigns)
	}
}

func TestGetCampaign(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"campaign":{"id":5,"name":"Onboarding","state":"running","active":true}}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5", nil)
	})
	defer srv.Close()

	c, err := api.GetCampaign(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != 5 || c.Name != "Onboarding" || c.State != "running" || !c.Active {
		t.Errorf("unexpected campaign: %#v", c)
	}
}

func TestGetCampaignNotFound(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"not found","status":"404"}]}`, nil)
	defer srv.Close()

	c, err := api.GetCampaign(context.Background(), 5)
	checkStatusError(t, err, http.StatusNotFound)
	if c != nil {
		t.Errorf("expected nil campaign, got %#v", c)
	}
}

func TestGetCampaignActions(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"actions":[`+testCampaignAction+`],"next":"OTc="}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5/actions", url.Values{"start": {"OTY="}, "limit": {"1"}, "sort": {"desc"}})
	})
	defer srv.Close()

	page, err := api.GetCampaignActions(context.Background(), 5, customerio.BroadcastActionsOptions{Start: "OTY=", Limit: 1, Sort: "desc"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Actions) != 1 || page.Next != "OTc=" {
		t.Fatalf("unexpected page: %#v", page)
	}
	checkCampaignAction(t, &page.Actions[0])
}

func TestGetCampaignActionsDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"actions":[]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5/actions", nil)
	})
	defer srv.Close()

	page, err := api.GetCampaignActions(context.Background(), 5, customerio.BroadcastActionsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Actions) != 0 || page.Next != "" {
		t.Errorf("expected an empty last page, got %#v", page)
	}
}

func TestGetCampaignActionsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"campaign does not exist","status":"404"}]}`, nil)
	defer srv.Close()

	page, err := api.GetCampaignActions(context.Background(), 5, customerio.BroadcastActionsOptions{})
	checkStatusError(t, err, http.StatusNotFound)
	if page != nil {
		t.Errorf("expected nil page, got %#v", page)
	}
}

func TestCampaignActionTypeFields(t *testing.T) {
	cases := []struct {
		name string
		json string
		want customerio.CampaignAction
	}{
		{
			"sms",
			`{"id":"1","campaign_id":5,"type":"twilio","recipient":"{{customer.phone}}","from":"+15555550100","from_id":3,"image_url":"https://example.com/a.png"}`,
			customerio.CampaignAction{ID: 1, CampaignID: 5, Type: "twilio", Recipient: "{{customer.phone}}", From: "+15555550100", FromID: intPtr(3), ImageURL: "https://example.com/a.png"},
		},
		{
			"webhook",
			`{"id":"3","campaign_id":5,"type":"webhook","url":"https://example.com/hook","request_method":"POST","headers":"{}"}`,
			customerio.CampaignAction{ID: 3, CampaignID: 5, Type: "webhook", URL: "https://example.com/hook", RequestMethod: "POST", Headers: "{}"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got customerio.CampaignAction
			if err := json.Unmarshal([]byte(c.json), &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("want %#v got %#v", c.want, got)
			}
		})
	}
}

func intPtr(i int) *int { return &i }

func TestGetCampaignAction(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"action":`+testCampaignAction+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5/actions/96", nil)
	})
	defer srv.Close()

	action, err := api.GetCampaignAction(context.Background(), 5, 96)
	if err != nil {
		t.Fatal(err)
	}
	checkCampaignAction(t, action)
}

func TestGetCampaignActionError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusBadRequest, `{"errors":[{"detail":"campaign 5 does not have action 96","status":"400"}]}`, nil)
	defer srv.Close()

	action, err := api.GetCampaignAction(context.Background(), 5, 96)
	checkStatusError(t, err, http.StatusBadRequest)
	if action != nil {
		t.Errorf("expected nil action, got %#v", action)
	}
}

func TestGetCampaignActionLanguage(t *testing.T) {
	response := `{"action":{"id":"97","campaign_id":5,"multi_language_branch_action_id":23,"type":"email","language":"pt/BR","subject":"Oi"}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5/actions/97/language/pt%2FBR", nil)
	})
	defer srv.Close()

	action, err := api.GetCampaignActionLanguage(context.Background(), 5, 97, "pt/BR")
	if err != nil {
		t.Fatal(err)
	}
	if action.ID != 97 || action.CampaignID != 5 || action.Language != "pt/BR" || action.Subject != "Oi" {
		t.Errorf("unexpected action: %#v", action)
	}
	if action.MultiLanguageBranchActionID == nil || *action.MultiLanguageBranchActionID != 23 {
		t.Errorf("expected multi_language_branch_action_id 23, got %v", action.MultiLanguageBranchActionID)
	}
}

func TestGetCampaignActionLanguageError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusBadRequest, `{"errors":[{"detail":"no variant","status":"400"}]}`, nil)
	defer srv.Close()

	_, err := api.GetCampaignActionLanguage(context.Background(), 5, 97, "fr")
	checkStatusError(t, err, http.StatusBadRequest)
}

func TestGetCampaignMessages(t *testing.T) {
	response := `{"messages":[{"id":"dgOq6QWq6QUDAAF2","customer_id":"42","recipient":"person@example.com","metrics":{"sent":1609957832},"created":1609957805,"campaign_id":5,"action_id":96,"type":"email"}],"next":"MDox"}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5/messages", url.Values{
			"start":                 {"MDow"},
			"limit":                 {"10"},
			"type":                  {"email"},
			"metric":                {"sent"},
			"drafts":                {"true"},
			"start_ts":              {"1609900000"},
			"end_ts":                {"1609999999"},
			"get_tracked_responses": {"true"},
		})
	})
	defer srv.Close()

	page, err := api.GetCampaignMessages(context.Background(), 5, customerio.CampaignMessagesOptions{
		Start:               "MDow",
		Limit:               10,
		Type:                "email",
		Metric:              "sent",
		Drafts:              true,
		StartTS:             1609900000,
		EndTS:               1609999999,
		GetTrackedResponses: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "MDox" || len(page.Messages) != 1 {
		t.Fatalf("unexpected page: %#v", page)
	}
	m := page.Messages[0]
	if m.ID != "dgOq6QWq6QUDAAF2" || m.CampaignID == nil || *m.CampaignID != 5 || m.ActionID == nil || *m.ActionID != 96 {
		t.Errorf("unexpected delivery: %#v", m)
	}
}

func TestGetCampaignMessagesDefaults(t *testing.T) {
	// Unset options, false booleans included, are not sent.
	api, srv := broadcastReadServer(t, http.StatusOK, `{"messages":[],"next":""}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/campaigns/5/messages", nil)
	})
	defer srv.Close()

	page, err := api.GetCampaignMessages(context.Background(), 5, customerio.CampaignMessagesOptions{Drafts: false, GetTrackedResponses: false})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Messages) != 0 || page.Next != "" {
		t.Errorf("expected an empty last page, got %#v", page)
	}
}

func TestGetCampaignMessagesError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusTooManyRequests, `{"meta":{"error":"rate limited"}}`, nil)
	defer srv.Close()

	page, err := api.GetCampaignMessages(context.Background(), 5, customerio.CampaignMessagesOptions{})
	checkStatusError(t, err, http.StatusTooManyRequests)
	if page != nil {
		t.Errorf("expected nil page, got %#v", page)
	}
}
