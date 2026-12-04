package customerio_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

// broadcastReadServer answers every request with the given status and body,
// after handing the request to verify.
func broadcastReadServer(t *testing.T, status int, response string, verify func(req *http.Request)) (*customerio.APIClient, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		b, err := io.ReadAll(req.Body)
		if err != nil {
			t.Error(err)
		}
		defer func() { _ = req.Body.Close() }()
		if len(b) != 0 {
			t.Errorf("expected empty body, got %q", string(b))
		}
		if verify != nil {
			verify(req)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))

	api := customerio.NewAPIClient("myKey")
	api.URL = srv.URL

	return api, srv
}

// broadcastReadServerNeverCalled fails the test if the client sends any request.
func broadcastReadServerNeverCalled(t *testing.T) (*customerio.APIClient, *httptest.Server) {
	t.Helper()
	return broadcastReadServer(t, http.StatusOK, `{}`, func(req *http.Request) {
		t.Errorf("server must not be called, got %s %s", req.Method, req.URL.Path)
	})
}

// expectBroadcastGet checks the method, path, query and auth header of a
// broadcast read call.
func expectBroadcastGet(t *testing.T, req *http.Request, path string, query url.Values) {
	t.Helper()
	if req.Method != "GET" {
		t.Errorf("expected GET, got %s", req.Method)
	}
	if req.URL.EscapedPath() != path {
		t.Errorf("expected %s, got %s", path, req.URL.EscapedPath())
	}
	if query == nil {
		query = url.Values{}
	}
	if got := req.URL.Query(); !reflect.DeepEqual(got, query) {
		t.Errorf("expected query %v, got %v", query, got)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer myKey" {
		t.Errorf("expected Authorization %q, got %q", "Bearer myKey", got)
	}
}

const testBroadcastAction = `{"id":"96","broadcast_id":2,"deduplicate_id":"96:1552341937","name":"Welcome","layout":"","created":1552341937,"updated":1552341938,"body":"<p>hi</p>","type":"email","language":"","sending_state":"automatic","recipient":"{{customer.email}}","from":"from@example.com","from_id":1,"reply_to":"reply@example.com","reply_to_id":null,"preprocessor":"premailer","subject":"Hello","cc":null,"bcc":"","fake_bcc":false,"preheader_text":"Hi","headers":"{}"}`

func checkBroadcastAction(t *testing.T, a *customerio.BroadcastAction) {
	t.Helper()
	if a == nil {
		t.Fatal("expected action")
	}
	if a.ID != 96 || a.BroadcastID != 2 || a.Type != "email" || a.Name != "Welcome" {
		t.Errorf("unexpected action: %#v", a)
	}
	if a.FromID == nil || *a.FromID != 1 || a.ReplyToID != nil {
		t.Errorf("unexpected sender ids: %v %v", a.FromID, a.ReplyToID)
	}
	if a.SendingState != "automatic" || a.Subject != "Hello" || a.Headers != "{}" {
		t.Errorf("unexpected action fields: %#v", a)
	}
}

func TestListBroadcasts(t *testing.T) {
	response := `{"broadcasts":[{"id":2,"deduplicate_id":"2:1520467200","name":"basic","type":"triggered_broadcast","created":1520467200,"updated":1520467201,"active":true,"state":"running","actions":[{"id":3,"type":"email"},{"id":4,"type":"webhook"}],"first_started":1520467202,"tags":["promo"]}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/broadcasts", nil)
	})
	defer srv.Close()

	broadcasts, err := api.ListBroadcasts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []customerio.Broadcast{{
		ID:            2,
		DeduplicateID: "2:1520467200",
		Name:          "basic",
		Type:          "triggered_broadcast",
		Created:       1520467200,
		Updated:       1520467201,
		Active:        true,
		State:         "running",
		Actions:       []customerio.BroadcastActionSummary{{ID: 3, Type: "email"}, {ID: 4, Type: "webhook"}},
		FirstStarted:  1520467202,
		Tags:          []string{"promo"},
	}}
	if !reflect.DeepEqual(broadcasts, want) {
		t.Errorf("want %#v got %#v", want, broadcasts)
	}
}

func TestGetBroadcast(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"broadcast":{"id":2,"name":"basic","state":"draft"}}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/broadcasts/2", nil)
	})
	defer srv.Close()

	b, err := api.GetBroadcast(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if b.ID != 2 || b.Name != "basic" || b.State != "draft" {
		t.Errorf("unexpected broadcast: %#v", b)
	}
}

func TestGetBroadcastNotFound(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"not found","status":"404"}]}`, nil)
	defer srv.Close()

	_, err := api.GetBroadcast(context.Background(), 2)
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, cioErr.StatusCode())
	}
}

func TestBroadcastCallsRejectInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	_, err := api.GetBroadcast(ctx, 0)
	checkParamError(t, err, "broadcastID")
	_, err = api.GetBroadcastActions(ctx, -1, customerio.BroadcastActionsOptions{})
	checkParamError(t, err, "broadcastID")
	_, err = api.GetBroadcastAction(ctx, 0, 96)
	checkParamError(t, err, "broadcastID")
	_, err = api.GetBroadcastAction(ctx, 2, 0)
	checkParamError(t, err, "actionID")
	_, err = api.GetBroadcastActionLanguage(ctx, 0, 96, "fr")
	checkParamError(t, err, "broadcastID")
	_, err = api.GetBroadcastActionLanguage(ctx, 2, 0, "fr")
	checkParamError(t, err, "actionID")
	_, err = api.GetBroadcastActionLanguage(ctx, 2, 96, "")
	checkParamError(t, err, "language")
	_, err = api.GetBroadcastTriggers(ctx, 0, customerio.BroadcastTriggersOptions{})
	checkParamError(t, err, "broadcastID")
}

func TestGetBroadcastActions(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"actions":[`+testBroadcastAction+`],"next":"OTc="}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/broadcasts/2/actions", url.Values{"start": {"OTY="}, "limit": {"1"}, "sort": {"desc"}})
	})
	defer srv.Close()

	page, err := api.GetBroadcastActions(context.Background(), 2, customerio.BroadcastActionsOptions{Start: "OTY=", Limit: 1, Sort: "desc"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Actions) != 1 || page.Next != "OTc=" {
		t.Fatalf("unexpected page: %#v", page)
	}
	checkBroadcastAction(t, &page.Actions[0])
}

func TestGetBroadcastActionsDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"actions":[]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/broadcasts/2/actions", nil)
	})
	defer srv.Close()

	page, err := api.GetBroadcastActions(context.Background(), 2, customerio.BroadcastActionsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Actions) != 0 || page.Next != "" {
		t.Errorf("expected an empty last page, got %#v", page)
	}
}

func TestBroadcastActionTypeFields(t *testing.T) {
	cases := []struct {
		name string
		json string
		want customerio.BroadcastAction
	}{
		{
			"custom payload push",
			`{"id":"1","type":"push","recipient":"all","custom_payload":true,"payload_ios":"{\"aps\":{}}","payload_android":"{\"message\":{}}"}`,
			customerio.BroadcastAction{ID: 1, Type: "push", Recipient: "all", CustomPayload: true, PayloadIOS: `{"aps":{}}`, PayloadAndroid: `{"message":{}}`},
		},
		{
			"silent push",
			`{"id":"2","type":"push","recipient":"all","push_mode":"background","custom_data":{"k":"v"}}`,
			customerio.BroadcastAction{ID: 2, Type: "push", Recipient: "all", PushMode: "background", CustomData: map[string]string{"k": "v"}},
		},
		{
			"webhook",
			`{"id":"3","type":"webhook","url":"https://example.com/hook","request_method":"PUT","headers":"{}"}`,
			customerio.BroadcastAction{ID: 3, Type: "webhook", URL: "https://example.com/hook", RequestMethod: "PUT", Headers: "{}"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got customerio.BroadcastAction
			if err := json.Unmarshal([]byte(c.json), &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("want %#v got %#v", c.want, got)
			}
		})
	}
}

func TestGetBroadcastAction(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"action":`+testBroadcastAction+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/broadcasts/2/actions/96", nil)
	})
	defer srv.Close()

	action, err := api.GetBroadcastAction(context.Background(), 2, 96)
	if err != nil {
		t.Fatal(err)
	}
	checkBroadcastAction(t, action)
}

func TestGetBroadcastActionLanguage(t *testing.T) {
	response := `{"action":{"id":"97","broadcast_id":2,"multi_language_branch_action_id":23,"type":"twilio","language":"pt/BR","body":"Oi","image_url":"https://example.com/a.png"}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/broadcasts/2/actions/97/language/pt%2FBR", nil)
	})
	defer srv.Close()

	action, err := api.GetBroadcastActionLanguage(context.Background(), 2, 97, "pt/BR")
	if err != nil {
		t.Fatal(err)
	}
	if action.ID != 97 || action.Language != "pt/BR" || action.ImageURL != "https://example.com/a.png" {
		t.Errorf("unexpected action: %#v", action)
	}
	if action.MultiLanguageBranchActionID == nil || *action.MultiLanguageBranchActionID != 23 {
		t.Errorf("expected multi_language_branch_action_id 23, got %v", action.MultiLanguageBranchActionID)
	}
}

func TestGetBroadcastTriggers(t *testing.T) {
	// The API leaves spread out when it is the default, true.
	response := `{"triggers":[{"id":5,"broadcast_id":2,"created_at":1700000000,"processed_at":1700000060,"scheduled_at":0,"cancelled_at":0,"expires_after":3600,"rate_limit":{"rate":100,"period":"minute"},"audience_count":250},{"id":4,"broadcast_id":2,"created_at":1690000000,"processed_at":1690000060,"scheduled_at":0,"cancelled_at":0,"expires_after":0,"rate_limit":{"rate":5,"period":"hour","spread":false},"audience_count":10}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/broadcasts/2/triggers", url.Values{"start": {"6"}, "limit": {"2"}})
	})
	defer srv.Close()

	triggers, err := api.GetBroadcastTriggers(context.Background(), 2, customerio.BroadcastTriggersOptions{Start: 6, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	no := false
	want := []customerio.BroadcastTrigger{{
		ID:            5,
		BroadcastID:   2,
		CreatedAt:     1700000000,
		ProcessedAt:   1700000060,
		ExpiresAfter:  3600,
		RateLimit:     &customerio.BroadcastRateLimit{Rate: 100, Period: "minute"},
		AudienceCount: 250,
	}, {
		ID:            4,
		BroadcastID:   2,
		CreatedAt:     1690000000,
		ProcessedAt:   1690000060,
		RateLimit:     &customerio.BroadcastRateLimit{Rate: 5, Period: "hour", Spread: &no},
		AudienceCount: 10,
	}}
	if !reflect.DeepEqual(triggers, want) {
		t.Errorf("want %#v got %#v", want, triggers)
	}
}

func TestGetBroadcastTriggersStartOneSendsNoRequest(t *testing.T) {
	// The API reads start=1 as start=0, the newest page, so sending it would
	// return the first page again and a paging loop would never end.
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()

	triggers, err := api.GetBroadcastTriggers(context.Background(), 2, customerio.BroadcastTriggersOptions{Start: 1, Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	if triggers == nil || len(triggers) != 0 {
		t.Errorf("want an empty, non-nil slice, got %#v", triggers)
	}
}

func TestGetBroadcastTriggersDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"triggers":[]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/broadcasts/2/triggers", nil)
	})
	defer srv.Close()

	if _, err := api.GetBroadcastTriggers(context.Background(), 2, customerio.BroadcastTriggersOptions{}); err != nil {
		t.Fatal(err)
	}
}
