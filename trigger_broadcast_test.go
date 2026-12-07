package customerio_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const expectedBroadcastResponseID = 999

func boolPtr(b bool) *bool { return &b }

func broadcastServer(t *testing.T, verify func(method, path string, body []byte)) (*customerio.APIClient, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		b, err := io.ReadAll(req.Body)
		if err != nil {
			t.Error(err)
		}
		defer func() { _ = req.Body.Close() }()
		verify(req.Method, req.URL.Path, b)
		// errcheck (golangci-lint): explicitly discard return values
		_, _ = fmt.Fprintf(w, `{"id":%d}`, expectedBroadcastResponseID)
	}))

	api := customerio.NewAPIClient("myKey")
	api.URL = srv.URL

	return api, srv
}

func TestTriggerBroadcastSegment(t *testing.T) {
	broadcastID := 123
	data := map[string]any{"name": "Joe"}
	recipients := customerio.BroadcastRecipients{
		Segment: map[string]any{"id": float64(1)},
	}

	api, srv := broadcastServer(t, func(method, path string, body []byte) {
		if method != "POST" {
			t.Errorf("expected POST, got %s", method)
		}
		if path != "/v1/campaigns/123/triggers" {
			t.Errorf("expected /v1/campaigns/123/triggers, got %s", path)
		}

		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}

		if _, ok := payload["recipients"]; !ok {
			t.Error("expected top-level recipients key for segment-based broadcast")
		}
		if _, ok := payload["data"]; !ok {
			t.Error("expected top-level data key")
		}
		if _, ok := payload["ids"]; ok {
			t.Error("ids should not be present in segment-based payload")
		}

		wantRecipients := map[string]any{
			"segment": map[string]any{"id": float64(1)},
		}
		if !reflect.DeepEqual(payload["recipients"], wantRecipients) {
			t.Errorf("recipients mismatch: want %#v got %#v", wantRecipients, payload["recipients"])
		}
	})
	defer srv.Close()

	resp, err := api.TriggerBroadcast(context.Background(), broadcastID, data, recipients, customerio.BroadcastOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if resp.ID != expectedBroadcastResponseID {
		t.Errorf("unexpected response ID: %d", resp.ID)
	}
}

func TestTriggerBroadcastIDs(t *testing.T) {
	data := map[string]any{"promo": "SAVE10"}
	recipients := customerio.BroadcastRecipients{
		Ids: []string{"c1", "c2"},
	}
	opts := customerio.BroadcastOptions{
		IDIgnoreMissing: boolPtr(true),
		// These should NOT appear in the output for the ids path.
		EmailIgnoreMissing: boolPtr(true),
		EmailAddDuplicates: boolPtr(false),
	}

	api, srv := broadcastServer(t, func(_, _ string, body []byte) {
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}

		if _, ok := payload["recipients"]; ok {
			t.Error("recipients key must not appear in direct ids payload")
		}
		ids, ok := payload["ids"]
		if !ok {
			t.Fatal("expected ids key")
		}
		wantIDs := []any{"c1", "c2"}
		if !reflect.DeepEqual(ids, wantIDs) {
			t.Errorf("ids mismatch: want %v got %v", wantIDs, ids)
		}
		if payload["id_ignore_missing"] != true {
			t.Errorf("expected id_ignore_missing=true, got %v", payload["id_ignore_missing"])
		}
		if _, ok := payload["email_ignore_missing"]; ok {
			t.Error("email_ignore_missing must not appear in ids payload")
		}
		if _, ok := payload["email_add_duplicates"]; ok {
			t.Error("email_add_duplicates must not appear in ids payload")
		}
	})
	defer srv.Close()

	if _, err := api.TriggerBroadcast(context.Background(), 42, data, recipients, opts); err != nil {
		t.Fatal(err)
	}
}

func TestTriggerBroadcastEmails(t *testing.T) {
	data := map[string]any{}
	recipients := customerio.BroadcastRecipients{
		Emails: []string{"a@example.com", "b@example.com"},
	}
	opts := customerio.BroadcastOptions{
		EmailIgnoreMissing: boolPtr(true),
		EmailAddDuplicates: boolPtr(false),
	}

	api, srv := broadcastServer(t, func(_, _ string, body []byte) {
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}

		if _, ok := payload["recipients"]; ok {
			t.Error("recipients key must not appear in direct emails payload")
		}
		emails, ok := payload["emails"]
		if !ok {
			t.Fatal("expected emails key")
		}
		wantEmails := []any{"a@example.com", "b@example.com"}
		if !reflect.DeepEqual(emails, wantEmails) {
			t.Errorf("emails mismatch: want %v got %v", wantEmails, emails)
		}
		if payload["email_ignore_missing"] != true {
			t.Errorf("expected email_ignore_missing=true, got %v", payload["email_ignore_missing"])
		}
		if payload["email_add_duplicates"] != false {
			t.Errorf("expected email_add_duplicates=false, got %v", payload["email_add_duplicates"])
		}
		if _, ok := payload["id_ignore_missing"]; ok {
			t.Error("id_ignore_missing must not appear in emails payload")
		}
	})
	defer srv.Close()

	if _, err := api.TriggerBroadcast(context.Background(), 7, data, recipients, opts); err != nil {
		t.Fatal(err)
	}
}

func TestTriggerBroadcastPerUserData(t *testing.T) {
	data := map[string]any{"campaign": "spring"}
	recipients := customerio.BroadcastRecipients{
		PerUserData: []map[string]any{
			{"id": "u1", "data": map[string]any{"first_name": "Alice"}},
		},
	}
	opts := customerio.BroadcastOptions{
		IDIgnoreMissing:    boolPtr(false),
		EmailIgnoreMissing: boolPtr(true),
		EmailAddDuplicates: boolPtr(true),
	}

	api, srv := broadcastServer(t, func(_, _ string, body []byte) {
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}

		if _, ok := payload["per_user_data"]; !ok {
			t.Fatal("expected per_user_data key")
		}
		if _, ok := payload["recipients"]; ok {
			t.Error("recipients key must not appear in per_user_data payload")
		}
		if payload["id_ignore_missing"] != false {
			t.Errorf("expected id_ignore_missing=false, got %v", payload["id_ignore_missing"])
		}
		if payload["email_ignore_missing"] != true {
			t.Errorf("expected email_ignore_missing=true, got %v", payload["email_ignore_missing"])
		}
		if payload["email_add_duplicates"] != true {
			t.Errorf("expected email_add_duplicates=true, got %v", payload["email_add_duplicates"])
		}
	})
	defer srv.Close()

	if _, err := api.TriggerBroadcast(context.Background(), 99, data, recipients, opts); err != nil {
		t.Fatal(err)
	}
}

func TestTriggerBroadcastDataFileURL(t *testing.T) {
	data := map[string]any{}
	recipients := customerio.BroadcastRecipients{
		DataFileURL: "s3://mybucket/users.csv",
	}
	opts := customerio.BroadcastOptions{
		IDIgnoreMissing:    boolPtr(true),
		EmailIgnoreMissing: boolPtr(false),
	}

	api, srv := broadcastServer(t, func(_, path string, body []byte) {
		if path != "/v1/campaigns/5/triggers" {
			t.Errorf("unexpected path: %s", path)
		}
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}

		if payload["data_file_url"] != "s3://mybucket/users.csv" {
			t.Errorf("unexpected data_file_url: %v", payload["data_file_url"])
		}
		if _, ok := payload["recipients"]; ok {
			t.Error("recipients key must not appear in data_file_url payload")
		}
		if payload["id_ignore_missing"] != true {
			t.Errorf("expected id_ignore_missing=true, got %v", payload["id_ignore_missing"])
		}
		if payload["email_ignore_missing"] != false {
			t.Errorf("expected email_ignore_missing=false, got %v", payload["email_ignore_missing"])
		}
		if _, ok := payload["email_add_duplicates"]; ok {
			t.Error("email_add_duplicates should be absent when not set")
		}
	})
	defer srv.Close()

	if _, err := api.TriggerBroadcast(context.Background(), 5, data, recipients, opts); err != nil {
		t.Fatal(err)
	}
}

func TestTriggerBroadcastIDZero(t *testing.T) {
	api := customerio.NewAPIClient("myKey")

	_, err := api.TriggerBroadcast(context.Background(), 0, nil, customerio.BroadcastRecipients{}, customerio.BroadcastOptions{})
	checkParamError(t, err, "broadcastID")
}

func TestTriggerBroadcastIDNegative(t *testing.T) {
	api := customerio.NewAPIClient("myKey")

	_, err := api.TriggerBroadcast(context.Background(), -1, nil, customerio.BroadcastRecipients{}, customerio.BroadcastOptions{})
	checkParamError(t, err, "broadcastID")
}

func TestTriggerBroadcastError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		// errcheck (golangci-lint): explicitly discard return values
		_, _ = w.Write([]byte(`{"errors":[{"detail":"broadcast with id 1 does not exist","status":"404"}]}`))
	}))
	defer srv.Close()

	api := customerio.NewAPIClient("myKey")
	api.URL = srv.URL

	_, err := api.TriggerBroadcast(context.Background(), 1, nil, customerio.BroadcastRecipients{}, customerio.BroadcastOptions{})
	if err == nil {
		t.Fatal("expected error")
	}
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, cioErr.StatusCode())
	}
	if !strings.Contains(string(cioErr.Body()), "broadcast with id 1 does not exist") {
		t.Errorf("expected detail in Body, got %q", string(cioErr.Body()))
	}
}

func TestTriggerBroadcastErrorUnparseableBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		// errcheck (golangci-lint): explicitly discard return values
		_, _ = w.Write([]byte(`upstream issue`))
	}))
	defer srv.Close()

	api := customerio.NewAPIClient("myKey")
	api.URL = srv.URL

	_, err := api.TriggerBroadcast(context.Background(), 1, nil, customerio.BroadcastRecipients{}, customerio.BroadcastOptions{})
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusBadGateway {
		t.Errorf("expected status %d, got %d", http.StatusBadGateway, cioErr.StatusCode())
	}
	if string(cioErr.Body()) != "upstream issue" {
		t.Errorf("expected raw body in Body, got %q", string(cioErr.Body()))
	}
}

func TestTriggerBroadcastCompanionOptionsIsolation(t *testing.T) {
	// When ids is the direct field, email_* options must be excluded even if set.
	recipients := customerio.BroadcastRecipients{
		Ids: []string{"u1"},
	}
	opts := customerio.BroadcastOptions{
		IDIgnoreMissing:    boolPtr(true),
		EmailIgnoreMissing: boolPtr(true),
		EmailAddDuplicates: boolPtr(true),
	}

	api, srv := broadcastServer(t, func(_, _ string, body []byte) {
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}
		if _, ok := payload["email_ignore_missing"]; ok {
			t.Error("email_ignore_missing must not be included in ids payload")
		}
		if _, ok := payload["email_add_duplicates"]; ok {
			t.Error("email_add_duplicates must not be included in ids payload")
		}
		if payload["id_ignore_missing"] != true {
			t.Errorf("id_ignore_missing should be true, got %v", payload["id_ignore_missing"])
		}
	})
	defer srv.Close()

	if _, err := api.TriggerBroadcast(context.Background(), 1, nil, recipients, opts); err != nil {
		t.Fatal(err)
	}
}

// triggerBroadcastBody triggers broadcast 1 against a fake server and returns
// the request body it sent.
func triggerBroadcastBody(t *testing.T, data map[string]any, recipients customerio.BroadcastRecipients, opts customerio.BroadcastOptions) string {
	t.Helper()
	var got []byte
	api, srv := broadcastServer(t, func(method, path string, body []byte) {
		if method != "POST" || path != "/v1/campaigns/1/triggers" {
			t.Errorf("unexpected request %s %s", method, path)
		}
		got = body
	})
	defer srv.Close()

	if _, err := api.TriggerBroadcast(context.Background(), 1, data, recipients, opts); err != nil {
		t.Fatal(err)
	}
	return string(got)
}

// TestTriggerBroadcastExistingShapesUnchanged pins the bytes sent for the
// recipient and option shapes that worked before Phones, Filter and the
// schedule options existed. The same cases pass against the previous code.
func TestTriggerBroadcastExistingShapesUnchanged(t *testing.T) {
	allFlags := customerio.BroadcastOptions{
		IDIgnoreMissing:    boolPtr(true),
		EmailIgnoreMissing: boolPtr(false),
		EmailAddDuplicates: boolPtr(true),
	}
	cases := []struct {
		name       string
		data       map[string]any
		recipients customerio.BroadcastRecipients
		opts       customerio.BroadcastOptions
		want       string
	}{
		{"none", nil, customerio.BroadcastRecipients{}, customerio.BroadcastOptions{}, `{"data":null,"recipients":{}}`},
		{"none with flags", map[string]any{"a": 1}, customerio.BroadcastRecipients{}, allFlags, `{"data":{"a":1},"recipients":{}}`},
		{"segment", map[string]any{"a": 1}, customerio.BroadcastRecipients{Segment: map[string]any{"id": 7}}, customerio.BroadcastOptions{}, `{"data":{"a":1},"recipients":{"segment":{"id":7}}}`},
		{"segment with flags", nil, customerio.BroadcastRecipients{Segment: map[string]any{"id": 7}}, allFlags, `{"data":null,"recipients":{"segment":{"id":7}}}`},
		{"ids", nil, customerio.BroadcastRecipients{Ids: []string{"u1", "u2"}}, customerio.BroadcastOptions{}, `{"data":null,"ids":["u1","u2"]}`},
		{"ids with flags", nil, customerio.BroadcastRecipients{Ids: []string{"u1"}}, allFlags, `{"data":null,"ids":["u1"],"id_ignore_missing":true}`},
		{"ids beat segment", nil, customerio.BroadcastRecipients{Ids: []string{"u1"}, Segment: map[string]any{"id": 7}}, customerio.BroadcastOptions{}, `{"data":null,"ids":["u1"]}`},
		{"emails", nil, customerio.BroadcastRecipients{Emails: []string{"a@example.com"}}, customerio.BroadcastOptions{}, `{"data":null,"emails":["a@example.com"]}`},
		{"emails with flags", nil, customerio.BroadcastRecipients{Emails: []string{"a@example.com"}}, allFlags, `{"data":null,"emails":["a@example.com"],"email_ignore_missing":false,"email_add_duplicates":true}`},
		{"per_user_data", nil, customerio.BroadcastRecipients{PerUserData: []map[string]any{{"id": "u1", "data": map[string]any{"x": "y"}}}}, customerio.BroadcastOptions{}, `{"data":null,"per_user_data":[{"data":{"x":"y"},"id":"u1"}]}`},
		{"per_user_data with flags", nil, customerio.BroadcastRecipients{PerUserData: []map[string]any{{"email": "a@example.com"}}}, allFlags, `{"data":null,"per_user_data":[{"email":"a@example.com"}],"id_ignore_missing":true,"email_ignore_missing":false,"email_add_duplicates":true}`},
		{"data_file_url", nil, customerio.BroadcastRecipients{DataFileURL: "https://example.com/people.json"}, customerio.BroadcastOptions{}, `{"data":null,"data_file_url":"https://example.com/people.json"}`},
		{"data_file_url with flags", nil, customerio.BroadcastRecipients{DataFileURL: "https://example.com/people.json"}, allFlags, `{"data":null,"data_file_url":"https://example.com/people.json","id_ignore_missing":true,"email_ignore_missing":false,"email_add_duplicates":true}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := triggerBroadcastBody(t, c.data, c.recipients, c.opts); got != c.want {
				t.Errorf("body changed:\nwant %s\ngot  %s", c.want, got)
			}
		})
	}
}

func TestTriggerBroadcastPhones(t *testing.T) {
	phones := []string{"+12065550101", "+14155550102"}
	cases := []struct {
		name string
		opts customerio.BroadcastOptions
		want string
	}{
		{"no flags", customerio.BroadcastOptions{}, `{"data":null,"phones":["+12065550101","+14155550102"]}`},
		{"phone_ignore_missing", customerio.BroadcastOptions{PhoneIgnoreMissing: boolPtr(true)}, `{"data":null,"phones":["+12065550101","+14155550102"],"phone_ignore_missing":true}`},
		{"phone_add_duplicates", customerio.BroadcastOptions{PhoneAddDuplicates: boolPtr(false)}, `{"data":null,"phones":["+12065550101","+14155550102"],"phone_add_duplicates":false}`},
		{
			"both phone flags, id and email flags dropped",
			customerio.BroadcastOptions{
				IDIgnoreMissing:    boolPtr(true),
				EmailIgnoreMissing: boolPtr(true),
				EmailAddDuplicates: boolPtr(true),
				PhoneIgnoreMissing: boolPtr(true),
				PhoneAddDuplicates: boolPtr(true),
			},
			`{"data":null,"phones":["+12065550101","+14155550102"],"phone_ignore_missing":true,"phone_add_duplicates":true}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := triggerBroadcastBody(t, nil, customerio.BroadcastRecipients{Phones: phones}, c.opts)
			if got != c.want {
				t.Errorf("want %s\ngot  %s", c.want, got)
			}
		})
	}
}

func TestTriggerBroadcastPhonesPrecedence(t *testing.T) {
	phoneFlags := customerio.BroadcastOptions{PhoneIgnoreMissing: boolPtr(true), PhoneAddDuplicates: boolPtr(true)}
	cases := []struct {
		name       string
		recipients customerio.BroadcastRecipients
		want       string
	}{
		// Phones goes at the top level, never inside the segment filter.
		{"phones beat segment", customerio.BroadcastRecipients{Phones: []string{"+12065550101"}, Segment: map[string]any{"id": 7}}, `{"data":null,"phones":["+12065550101"],"phone_ignore_missing":true,"phone_add_duplicates":true}`},
		// The other direct fields win over Phones, and ids and emails don't carry the phone flags.
		{"ids beat phones", customerio.BroadcastRecipients{Ids: []string{"u1"}, Phones: []string{"+12065550101"}}, `{"data":null,"ids":["u1"]}`},
		{"emails beat phones", customerio.BroadcastRecipients{Emails: []string{"a@example.com"}, Phones: []string{"+12065550101"}}, `{"data":null,"emails":["a@example.com"]}`},
		{"per_user_data beats phones", customerio.BroadcastRecipients{PerUserData: []map[string]any{{"phone": "+12065550101"}}, Phones: []string{"+14155550102"}}, `{"data":null,"per_user_data":[{"phone":"+12065550101"}],"phone_ignore_missing":true,"phone_add_duplicates":true}`},
		{"data_file_url beats phones", customerio.BroadcastRecipients{DataFileURL: "https://example.com/people.json", Phones: []string{"+14155550102"}}, `{"data":null,"data_file_url":"https://example.com/people.json","phone_ignore_missing":true,"phone_add_duplicates":true}`},
		// Without a direct field the phone flags are dropped, as the other flags are.
		{"segment drops phone flags", customerio.BroadcastRecipients{Segment: map[string]any{"id": 7}}, `{"data":null,"recipients":{"segment":{"id":7}}}`},
		{"empty phones", customerio.BroadcastRecipients{Phones: []string{}}, `{"data":null,"recipients":{}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := triggerBroadcastBody(t, nil, c.recipients, phoneFlags); got != c.want {
				t.Errorf("want %s\ngot  %s", c.want, got)
			}
		})
	}
}

func TestTriggerBroadcastScheduleAndFilter(t *testing.T) {
	filter := map[string]any{"and": []any{
		map[string]any{"segment": map[string]any{"id": 7}},
		map[string]any{"device_attribute": map[string]any{"field": "id", "operator": "exists"}},
	}}
	opts := customerio.BroadcastOptions{
		ScheduledAt:  1796128200,
		ExpiresAfter: 3600,
		RateLimit:    &customerio.BroadcastRateLimit{Rate: 1000, Period: "hour"},
	}
	const extra = `"scheduled_at":1796128200,"expires_after":3600,"rate_limit":{"rate":1000,"period":"hour"},"filter":{"and":[{"segment":{"id":7}},{"device_attribute":{"field":"id","operator":"exists"}}]}}`
	cases := []struct {
		name       string
		recipients customerio.BroadcastRecipients
		want       string
	}{
		// The filter goes at the top level, next to the segment filter, not inside it.
		{"segment", customerio.BroadcastRecipients{Segment: map[string]any{"id": 3}}, `{"data":null,"recipients":{"segment":{"id":3}},` + extra},
		{"ids", customerio.BroadcastRecipients{Ids: []string{"u1"}}, `{"data":null,"ids":["u1"],` + extra},
		{"emails", customerio.BroadcastRecipients{Emails: []string{"a@example.com"}}, `{"data":null,"emails":["a@example.com"],` + extra},
		{"phones", customerio.BroadcastRecipients{Phones: []string{"+12065550101"}}, `{"data":null,"phones":["+12065550101"],` + extra},
		{"per_user_data", customerio.BroadcastRecipients{PerUserData: []map[string]any{{"id": "u1"}}}, `{"data":null,"per_user_data":[{"id":"u1"}],` + extra},
		{"data_file_url", customerio.BroadcastRecipients{DataFileURL: "https://example.com/people.json"}, `{"data":null,"data_file_url":"https://example.com/people.json",` + extra},
		{"none", customerio.BroadcastRecipients{}, `{"data":null,"recipients":{},` + extra},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := c.recipients
			r.Filter = filter
			if got := triggerBroadcastBody(t, nil, r, opts); got != c.want {
				t.Errorf("want %s\ngot  %s", c.want, got)
			}
		})
	}
}

func TestTriggerBroadcastScheduleOptionsEachAlone(t *testing.T) {
	no := false
	ids := customerio.BroadcastRecipients{Ids: []string{"u1"}}
	cases := []struct {
		name       string
		recipients customerio.BroadcastRecipients
		opts       customerio.BroadcastOptions
		want       string
	}{
		{"scheduled_at", ids, customerio.BroadcastOptions{ScheduledAt: 1796128200}, `{"data":null,"ids":["u1"],"scheduled_at":1796128200}`},
		{"expires_after", ids, customerio.BroadcastOptions{ExpiresAfter: 600}, `{"data":null,"ids":["u1"],"expires_after":600}`},
		{"rate_limit with spread", ids, customerio.BroadcastOptions{RateLimit: &customerio.BroadcastRateLimit{Rate: 5, Period: "minute", Spread: &no}}, `{"data":null,"ids":["u1"],"rate_limit":{"rate":5,"period":"minute","spread":false}}`},
		{"filter", customerio.BroadcastRecipients{Ids: []string{"u1"}, Filter: map[string]any{"segment": map[string]any{"id": 7}}}, customerio.BroadcastOptions{}, `{"data":null,"ids":["u1"],"filter":{"segment":{"id":7}}}`},
		{"zero values are not sent", ids, customerio.BroadcastOptions{ScheduledAt: 0, ExpiresAfter: 0, RateLimit: nil}, `{"data":null,"ids":["u1"]}`},
		{"empty filter is not sent", customerio.BroadcastRecipients{Ids: []string{"u1"}, Filter: map[string]any{}}, customerio.BroadcastOptions{}, `{"data":null,"ids":["u1"]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := triggerBroadcastBody(t, nil, c.recipients, c.opts); got != c.want {
				t.Errorf("want %s\ngot  %s", c.want, got)
			}
		})
	}
}

// TestBroadcastOptionsStaysComparable fails to compile if BroadcastOptions
// gains a field that makes it incomparable, which would break callers that
// compare options with ==.
func TestBroadcastOptionsStaysComparable(t *testing.T) {
	a := customerio.BroadcastOptions{ScheduledAt: 1, RateLimit: &customerio.BroadcastRateLimit{Rate: 1, Period: "hour"}}
	b := a
	if a != b {
		t.Error("expected equal options")
	}
}
