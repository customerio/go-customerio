package customerio_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/customerio/go-customerio/v3"
)

// pipelinesRecord is one request seen by pipelinesServer.
type pipelinesRecord struct {
	method string
	path   string
	auth   string
	strict string
	ua     string
	body   map[string]any
}

// pipelinesServer starts a test server that answers every request with the
// given status and body, recording each request. It returns the server and a
// function that reports the requests so far.
func pipelinesServer(t *testing.T, tls bool, status int, respBody string) (*httptest.Server, func() []pipelinesRecord) {
	t.Helper()
	var (
		mu   sync.Mutex
		seen []pipelinesRecord
	)
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		b, err := io.ReadAll(req.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var body map[string]any
		if len(b) > 0 {
			if err := json.Unmarshal(b, &body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		mu.Lock()
		seen = append(seen, pipelinesRecord{
			method: req.Method,
			path:   req.URL.Path,
			auth:   req.Header.Get("Authorization"),
			strict: req.Header.Get("X-Strict-Mode"),
			ua:     req.Header.Get("User-Agent"),
			body:   body,
		})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(respBody))
	})
	var srv *httptest.Server
	if tls {
		srv = httptest.NewTLSServer(handler)
	} else {
		srv = httptest.NewServer(handler)
	}
	t.Cleanup(srv.Close)
	return srv, func() []pipelinesRecord {
		mu.Lock()
		defer mu.Unlock()
		return append([]pipelinesRecord(nil), seen...)
	}
}

// newTestPipelinesClient returns a client with a secret key that talks to an
// https test server answering 200 {"success":true}.
func newTestPipelinesClient(t *testing.T, opts ...customerio.Option) (*customerio.PipelinesClient, func() []pipelinesRecord) {
	t.Helper()
	srv, seen := pipelinesServer(t, true, http.StatusOK, `{"success":true}`)
	opts = append([]customerio.Option{customerio.WithURL(srv.URL), customerio.WithHTTPClient(srv.Client())}, opts...)
	client, err := customerio.NewPipelinesClient("sk_us_abc", opts...)
	if err != nil {
		t.Fatal(err)
	}
	return client, seen
}

// onlyRequest returns the one request seen, failing the test otherwise.
func onlyRequest(t *testing.T, seen func() []pipelinesRecord) pipelinesRecord {
	t.Helper()
	got := seen()
	if len(got) != 1 {
		t.Fatalf("expected 1 request, got %d", len(got))
	}
	return got[0]
}

func TestNewPipelinesClientErrors(t *testing.T) {
	cases := []struct {
		name string
		key  string
		opts []customerio.Option
		want string
	}{
		{"empty key", "", nil, "key is required"},
		{"whitespace key", " \n\t", nil, "key is required"},
		{"us key with eu region", "sk_us_abc", []customerio.Option{customerio.WithRegion(customerio.RegionEU)}, "region eu does not match the us region"},
		{"eu key with us region", "sk_eu_abc", []customerio.Option{customerio.WithRegion(customerio.RegionUS)}, "region us does not match the eu region"},
		{"public eu key with us region", "pk_eu_abc", []customerio.Option{customerio.WithRegion(customerio.RegionUS)}, "region us does not match the eu region"},
		{"http url with api key", "sk_us_abc", []customerio.Option{customerio.WithURL("http://example.com")}, "must start with https://"},
		{"url without scheme with api key", "sk_us_abc", []customerio.Option{customerio.WithURL("example.com")}, "not a valid URL"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client, err := customerio.NewPipelinesClient(c.key, c.opts...)
			if err == nil {
				t.Fatalf("expected an error containing %q, got none", c.want)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("expected an error containing %q, got %q", c.want, err)
			}
			if client != nil {
				t.Errorf("expected a nil client with the error, got %#v", client)
			}
		})
	}
}

func TestRegionPipelinesURL(t *testing.T) {
	if got, want := customerio.RegionUS.PipelinesURL(), "https://cdp.customer.io"; got != want {
		t.Errorf("wrong us url. got: %s, want: %s", got, want)
	}
	if got, want := customerio.RegionEU.PipelinesURL(), "https://cdp-eu.customer.io"; got != want {
		t.Errorf("wrong eu url. got: %s, want: %s", got, want)
	}
}

func TestNewPipelinesClientHostAndAuth(t *testing.T) {
	writeKeyAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("write-key:"))
	cases := []struct {
		name     string
		key      string
		opts     []customerio.Option
		wantURL  string
		wantAuth string
	}{
		{"secret us key", "sk_us_abc", nil, "https://cdp.customer.io/v1/identify", "Bearer sk_us_abc"},
		{"secret eu key", "sk_eu_abc", nil, "https://cdp-eu.customer.io/v1/identify", "Bearer sk_eu_abc"},
		{"public eu key", "pk_eu_abc", nil, "https://cdp-eu.customer.io/v1/identify", "Bearer pk_eu_abc"},
		{"eu key with matching region", "sk_eu_abc", []customerio.Option{customerio.WithRegion(customerio.RegionEU)}, "https://cdp-eu.customer.io/v1/identify", "Bearer sk_eu_abc"},
		{"key with whitespace", "  sk_eu_abc\n", nil, "https://cdp-eu.customer.io/v1/identify", "Bearer sk_eu_abc"},
		{"write key defaults to us", "write-key", nil, "https://cdp.customer.io/v1/identify", writeKeyAuth},
		{"write key with eu region", "write-key", []customerio.Option{customerio.WithRegion(customerio.RegionEU)}, "https://cdp-eu.customer.io/v1/identify", writeKeyAuth},
		{"write key with whitespace", "write-key\n", nil, "https://cdp.customer.io/v1/identify", writeKeyAuth},
		{"url override", "sk_eu_abc", []customerio.Option{customerio.WithURL("https://proxy.example.com/")}, "https://proxy.example.com/v1/identify", "Bearer sk_eu_abc"},
		{"http url with write key", "write-key", []customerio.Option{customerio.WithURL("http://localhost:8080")}, "http://localhost:8080/v1/identify", writeKeyAuth},
		{"nil option is ignored", "sk_eu_abc", []customerio.Option{nil}, "https://cdp-eu.customer.io/v1/identify", "Bearer sk_eu_abc"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var gotURL, gotAuth string
			stub := httpClientFunc(func(req *http.Request) (*http.Response, error) {
				gotURL = req.URL.String()
				gotAuth = req.Header.Get("Authorization")
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"success":true}`)),
					Header:     make(http.Header),
				}, nil
			})
			opts := append([]customerio.Option{customerio.WithHTTPClient(stub)}, c.opts...)
			client, err := customerio.NewPipelinesClient(c.key, opts...)
			if err != nil {
				t.Fatal(err)
			}
			if err := client.Identify(context.Background(), &customerio.IdentifyPayload{UserID: "1"}); err != nil {
				t.Fatal(err)
			}
			if gotURL != c.wantURL {
				t.Errorf("wrong url. got: %s, want: %s", gotURL, c.wantURL)
			}
			if gotAuth != c.wantAuth {
				t.Errorf("wrong auth. got: %q, want: %q", gotAuth, c.wantAuth)
			}
		})
	}
}

func TestPipelinesClientHeaders(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		client, seen := newTestPipelinesClient(t)
		if err := client.Track(context.Background(), &customerio.TrackPayload{UserID: "1", Event: "Signed Up"}); err != nil {
			t.Fatal(err)
		}
		got := onlyRequest(t, seen)
		if got.method != http.MethodPost {
			t.Errorf("wrong method. got: %s, want: POST", got.method)
		}
		if got.strict != "" {
			t.Errorf("expected no X-Strict-Mode header, got %q", got.strict)
		}
		if got.ua != customerio.DefaultUserAgent {
			t.Errorf("wrong user agent. got: %q, want: %q", got.ua, customerio.DefaultUserAgent)
		}
	})

	t.Run("strict mode and user agent", func(t *testing.T) {
		client, seen := newTestPipelinesClient(t, customerio.WithPipelinesStrictMode(), customerio.WithUserAgent("test-agent"))
		if err := client.Track(context.Background(), &customerio.TrackPayload{UserID: "1", Event: "Signed Up"}); err != nil {
			t.Fatal(err)
		}
		got := onlyRequest(t, seen)
		if got.strict != "1" {
			t.Errorf("wrong X-Strict-Mode header. got: %q, want: %q", got.strict, "1")
		}
		if got.ua != "test-agent" {
			t.Errorf("wrong user agent. got: %q, want: %q", got.ua, "test-agent")
		}
	})
}

func TestPipelinesClientEnvelope(t *testing.T) {
	uuidPattern := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

	t.Run("auto-fills messageId, timestamp and context.library", func(t *testing.T) {
		client, seen := newTestPipelinesClient(t)
		before := time.Now().Add(-time.Second)
		if err := client.Identify(context.Background(), &customerio.IdentifyPayload{UserID: "1"}); err != nil {
			t.Fatal(err)
		}
		body := onlyRequest(t, seen).body
		if id, _ := body["messageId"].(string); !uuidPattern.MatchString(id) {
			t.Errorf("expected a UUID v4 messageId, got %q", id)
		}
		ts, _ := body["timestamp"].(string)
		parsed, err := time.Parse(time.RFC3339Nano, ts)
		if err != nil {
			t.Fatalf("expected an ISO-8601 timestamp, got %q: %v", ts, err)
		}
		if parsed.Before(before) || parsed.After(time.Now().Add(time.Second)) {
			t.Errorf("expected a timestamp of about now, got %s", ts)
		}
		library, _ := body["context"].(map[string]any)["library"].(map[string]any)
		if library["name"] != "go-customerio" || library["version"] != customerio.Version {
			t.Errorf("wrong context.library. got: %v", library)
		}
	})

	t.Run("keeps caller values", func(t *testing.T) {
		client, seen := newTestPipelinesClient(t)
		ts := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
		payload := &customerio.IdentifyPayload{
			UserID: "1",
			PipelinesCommon: customerio.PipelinesCommon{
				MessageID: "msg-1",
				Timestamp: ts,
				Context: &customerio.PipelinesContext{
					Library: &customerio.PipelinesLibrary{Name: "custom", Version: "9"},
				},
				Integrations: map[string]bool{"All": false},
			},
		}
		if err := client.Identify(context.Background(), payload); err != nil {
			t.Fatal(err)
		}
		body := onlyRequest(t, seen).body
		if body["messageId"] != "msg-1" {
			t.Errorf("wrong messageId. got: %v", body["messageId"])
		}
		if body["timestamp"] != "2024-01-02T03:04:05Z" {
			t.Errorf("wrong timestamp. got: %v", body["timestamp"])
		}
		library, _ := body["context"].(map[string]any)["library"].(map[string]any)
		if library["name"] != "custom" || library["version"] != "9" {
			t.Errorf("wrong context.library. got: %v", library)
		}
		if got, _ := body["integrations"].(map[string]any); got["All"] != false {
			t.Errorf("wrong integrations. got: %v", body["integrations"])
		}
		if payload.Context.IP != "" || payload.Timestamp != ts {
			t.Errorf("expected the caller's payload to be unchanged, got %+v", payload)
		}
	})

	t.Run("merges the default context under the call's", func(t *testing.T) {
		client, seen := newTestPipelinesClient(t, customerio.WithPipelinesDefaultContext(&customerio.PipelinesContext{
			IP:      "1.1.1.1",
			Locale:  "en-US",
			Library: &customerio.PipelinesLibrary{Name: "ignored", Version: "0"},
		}))
		callContext := &customerio.PipelinesContext{IP: "2.2.2.2"}
		if err := client.Page(context.Background(), &customerio.PagePayload{
			UserID:          "1",
			PipelinesCommon: customerio.PipelinesCommon{Context: callContext},
		}); err != nil {
			t.Fatal(err)
		}
		ctx, _ := onlyRequest(t, seen).body["context"].(map[string]any)
		if ctx["ip"] != "2.2.2.2" {
			t.Errorf("expected the call's ip to win, got %v", ctx["ip"])
		}
		if ctx["locale"] != "en-US" {
			t.Errorf("expected the default locale, got %v", ctx["locale"])
		}
		if library, _ := ctx["library"].(map[string]any); library["name"] != "go-customerio" {
			t.Errorf("expected the client's library, got %v", ctx["library"])
		}
		if callContext.Locale != "" || callContext.Library != nil {
			t.Errorf("expected the call's context to be unchanged, got %+v", callContext)
		}
	})
}

func TestPipelinesClientSentAtAndOriginalTimestamp(t *testing.T) {
	ctx := context.Background()
	sentAt := time.Date(2024, 1, 2, 4, 0, 0, 0, time.UTC)
	original := time.Date(2024, 1, 2, 3, 0, 0, 0, time.UTC)
	ts := time.Date(2024, 1, 2, 3, 30, 0, 0, time.UTC)

	t.Run("originalTimestamp skips the timestamp auto-fill on every call", func(t *testing.T) {
		common := customerio.PipelinesCommon{SentAt: &sentAt, OriginalTimestamp: &original}
		calls := map[string]func(c *customerio.PipelinesClient) error{
			"identify": func(c *customerio.PipelinesClient) error {
				return c.Identify(ctx, &customerio.IdentifyPayload{UserID: "1", PipelinesCommon: common})
			},
			"track": func(c *customerio.PipelinesClient) error {
				return c.Track(ctx, &customerio.TrackPayload{UserID: "1", Event: "Signed Up", PipelinesCommon: common})
			},
			"page": func(c *customerio.PipelinesClient) error {
				return c.Page(ctx, &customerio.PagePayload{UserID: "1", PipelinesCommon: common})
			},
			"screen": func(c *customerio.PipelinesClient) error {
				return c.Screen(ctx, &customerio.ScreenPayload{UserID: "1", PipelinesCommon: common})
			},
			"group": func(c *customerio.PipelinesClient) error {
				return c.Group(ctx, &customerio.GroupPayload{GroupID: "acme-co", PipelinesCommon: common})
			},
			"alias": func(c *customerio.PipelinesClient) error {
				return c.Alias(ctx, &customerio.AliasPayload{UserID: "1", PreviousID: "anon-1", PipelinesCommon: common})
			},
		}
		for name, call := range calls {
			t.Run(name, func(t *testing.T) {
				client, seen := newTestPipelinesClient(t)
				if err := call(client); err != nil {
					t.Fatal(err)
				}
				got := onlyRequest(t, seen)
				if got.path != "/v1/"+name {
					t.Errorf("wrong path. got: %s", got.path)
				}
				if got.body["sentAt"] != "2024-01-02T04:00:00Z" {
					t.Errorf("wrong sentAt. got: %v", got.body["sentAt"])
				}
				if got.body["originalTimestamp"] != "2024-01-02T03:00:00Z" {
					t.Errorf("wrong originalTimestamp. got: %v", got.body["originalTimestamp"])
				}
				if v, ok := got.body["timestamp"]; ok {
					t.Errorf("expected no timestamp, got %v", v)
				}
				if _, ok := got.body["type"]; ok {
					t.Errorf("expected no type on a single call, got %v", got.body["type"])
				}
				if id, _ := got.body["messageId"].(string); id == "" {
					t.Error("expected a messageId")
				}
			})
		}
	})

	t.Run("a caller's timestamp is still sent next to originalTimestamp", func(t *testing.T) {
		client, seen := newTestPipelinesClient(t)
		if err := client.Track(ctx, &customerio.TrackPayload{
			UserID:          "1",
			Event:           "Signed Up",
			PipelinesCommon: customerio.PipelinesCommon{Timestamp: ts, OriginalTimestamp: &original},
		}); err != nil {
			t.Fatal(err)
		}
		body := onlyRequest(t, seen).body
		if body["timestamp"] != "2024-01-02T03:30:00Z" {
			t.Errorf("wrong timestamp. got: %v", body["timestamp"])
		}
		if body["originalTimestamp"] != "2024-01-02T03:00:00Z" {
			t.Errorf("wrong originalTimestamp. got: %v", body["originalTimestamp"])
		}
		if _, ok := body["sentAt"]; ok {
			t.Errorf("expected no sentAt, got %v", body["sentAt"])
		}
	})

	t.Run("sentAt alone keeps the timestamp auto-fill", func(t *testing.T) {
		client, seen := newTestPipelinesClient(t)
		payload := &customerio.IdentifyPayload{UserID: "1", PipelinesCommon: customerio.PipelinesCommon{SentAt: &sentAt}}
		if err := client.Identify(ctx, payload); err != nil {
			t.Fatal(err)
		}
		body := onlyRequest(t, seen).body
		if body["sentAt"] != "2024-01-02T04:00:00Z" {
			t.Errorf("wrong sentAt. got: %v", body["sentAt"])
		}
		if s, _ := body["timestamp"].(string); s == "" {
			t.Errorf("expected an auto-filled timestamp, got %v", body["timestamp"])
		}
		if _, ok := body["originalTimestamp"]; ok {
			t.Errorf("expected no originalTimestamp, got %v", body["originalTimestamp"])
		}
		if !payload.Timestamp.IsZero() || payload.SentAt != &sentAt {
			t.Errorf("expected the caller's payload to be unchanged, got %+v", payload)
		}
	})

	t.Run("batch items follow the same rule", func(t *testing.T) {
		client, seen := newTestPipelinesClient(t)
		if err := client.Batch(ctx,
			&customerio.IdentifyPayload{UserID: "1", PipelinesCommon: customerio.PipelinesCommon{OriginalTimestamp: &original}},
			&customerio.TrackPayload{UserID: "1", Event: "Signed Up", PipelinesCommon: customerio.PipelinesCommon{SentAt: &sentAt}},
		); err != nil {
			t.Fatal(err)
		}
		batch, _ := onlyRequest(t, seen).body["batch"].([]any)
		if len(batch) != 2 {
			t.Fatalf("expected 2 items, got %d", len(batch))
		}
		first, _ := batch[0].(map[string]any)
		if first["type"] != "identify" || first["originalTimestamp"] != "2024-01-02T03:00:00Z" {
			t.Errorf("wrong first item. got: %v", first)
		}
		if v, ok := first["timestamp"]; ok {
			t.Errorf("expected no timestamp on the first item, got %v", v)
		}
		second, _ := batch[1].(map[string]any)
		if second["type"] != "track" || second["sentAt"] != "2024-01-02T04:00:00Z" {
			t.Errorf("wrong second item. got: %v", second)
		}
		if s, _ := second["timestamp"].(string); s == "" {
			t.Errorf("expected a timestamp on the second item, got %v", second["timestamp"])
		}
	})
}

func TestPipelinesClientCalls(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name string
		path string
		call func(*customerio.PipelinesClient) error
		want map[string]any
		// absent lists fields that must not be sent.
		absent []string
	}{
		{
			name: "identify",
			path: "/v1/identify",
			call: func(c *customerio.PipelinesClient) error {
				return c.Identify(ctx, &customerio.IdentifyPayload{UserID: "1", Traits: map[string]any{"plan": "pro"}})
			},
			want:   map[string]any{"userId": "1", "traits": map[string]any{"plan": "pro"}},
			absent: []string{"anonymousId", "type"},
		},
		{
			name: "identify with anonymousId only",
			path: "/v1/identify",
			call: func(c *customerio.PipelinesClient) error {
				return c.Identify(ctx, &customerio.IdentifyPayload{AnonymousID: "anon-1"})
			},
			want:   map[string]any{"anonymousId": "anon-1"},
			absent: []string{"userId", "traits"},
		},
		{
			name: "track",
			path: "/v1/track",
			call: func(c *customerio.PipelinesClient) error {
				return c.Track(ctx, &customerio.TrackPayload{UserID: "1", Event: "Order Completed", Properties: map[string]any{"price": 23.45}})
			},
			want:   map[string]any{"userId": "1", "event": "Order Completed", "properties": map[string]any{"price": 23.45}},
			absent: []string{"groupId", "originalTimestamp", "sentAt"},
		},
		{
			name: "track with groupId only",
			path: "/v1/track",
			call: func(c *customerio.PipelinesClient) error {
				return c.Track(ctx, &customerio.TrackPayload{GroupID: "acme-co", Event: "Plan Upgraded"})
			},
			want:   map[string]any{"groupId": "acme-co", "event": "Plan Upgraded"},
			absent: []string{"userId", "anonymousId"},
		},
		{
			name: "page",
			path: "/v1/page",
			call: func(c *customerio.PipelinesClient) error {
				return c.Page(ctx, &customerio.PagePayload{UserID: "1", Name: "Pricing", Category: "Docs", Properties: map[string]any{"path": "/pricing"}})
			},
			want: map[string]any{"userId": "1", "name": "Pricing", "category": "Docs", "properties": map[string]any{"path": "/pricing"}},
		},
		{
			name: "screen",
			path: "/v1/screen",
			call: func(c *customerio.PipelinesClient) error {
				return c.Screen(ctx, &customerio.ScreenPayload{AnonymousID: "anon-1", Name: "Settings"})
			},
			want:   map[string]any{"anonymousId": "anon-1", "name": "Settings"},
			absent: []string{"category", "properties"},
		},
		{
			name: "group",
			path: "/v1/group",
			call: func(c *customerio.PipelinesClient) error {
				return c.Group(ctx, &customerio.GroupPayload{UserID: "1", GroupID: "acme-co", Traits: map[string]any{"plan": "enterprise"}})
			},
			want: map[string]any{"userId": "1", "groupId": "acme-co", "traits": map[string]any{"plan": "enterprise"}},
		},
		{
			name: "group with groupId only",
			path: "/v1/group",
			call: func(c *customerio.PipelinesClient) error {
				return c.Group(ctx, &customerio.GroupPayload{GroupID: "acme-co", Traits: map[string]any{"plan": "enterprise"}})
			},
			want:   map[string]any{"groupId": "acme-co", "traits": map[string]any{"plan": "enterprise"}},
			absent: []string{"userId", "anonymousId"},
		},
		{
			name: "alias",
			path: "/v1/alias",
			call: func(c *customerio.PipelinesClient) error {
				return c.Alias(ctx, &customerio.AliasPayload{UserID: "1", PreviousID: "anon-abc-123"})
			},
			want:   map[string]any{"userId": "1", "previousId": "anon-abc-123"},
			absent: []string{"anonymousId"},
		},
		{
			name: "alias with anonymousId",
			path: "/v1/alias",
			call: func(c *customerio.PipelinesClient) error {
				return c.Alias(ctx, &customerio.AliasPayload{AnonymousID: "anon-1", PreviousID: "anon-abc-123"})
			},
			want:   map[string]any{"anonymousId": "anon-1", "previousId": "anon-abc-123"},
			absent: []string{"userId"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client, seen := newTestPipelinesClient(t)
			if err := c.call(client); err != nil {
				t.Fatal(err)
			}
			got := onlyRequest(t, seen)
			if got.path != c.path {
				t.Errorf("wrong path. got: %s, want: %s", got.path, c.path)
			}
			for k, v := range c.want {
				gotJSON, _ := json.Marshal(got.body[k])
				wantJSON, _ := json.Marshal(v)
				if string(gotJSON) != string(wantJSON) {
					t.Errorf("wrong %s. got: %s, want: %s", k, gotJSON, wantJSON)
				}
			}
			for _, k := range c.absent {
				if _, ok := got.body[k]; ok {
					t.Errorf("expected no %s, got %v", k, got.body[k])
				}
			}
			for _, k := range []string{"messageId", "timestamp", "context"} {
				if _, ok := got.body[k]; !ok {
					t.Errorf("expected %s to be filled in", k)
				}
			}
		})
	}
}

func TestPipelinesClientValidation(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name  string
		call  func(*customerio.PipelinesClient) error
		param string
	}{
		{"identify nil", func(c *customerio.PipelinesClient) error { return c.Identify(ctx, nil) }, "payload"},
		{"identify no ids", func(c *customerio.PipelinesClient) error {
			return c.Identify(ctx, &customerio.IdentifyPayload{UserID: " "})
		}, "UserID or AnonymousID"},
		{"track nil", func(c *customerio.PipelinesClient) error { return c.Track(ctx, nil) }, "payload"},
		{"track no ids", func(c *customerio.PipelinesClient) error {
			return c.Track(ctx, &customerio.TrackPayload{Event: "x"})
		}, "UserID, AnonymousID or GroupID"},
		{"track blank ids", func(c *customerio.PipelinesClient) error {
			return c.Track(ctx, &customerio.TrackPayload{UserID: " ", AnonymousID: " ", GroupID: " ", Event: "x"})
		}, "UserID, AnonymousID or GroupID"},
		{"track group id, no event", func(c *customerio.PipelinesClient) error {
			return c.Track(ctx, &customerio.TrackPayload{GroupID: "g"})
		}, "Event"},
		{"track no event", func(c *customerio.PipelinesClient) error {
			return c.Track(ctx, &customerio.TrackPayload{UserID: "1"})
		}, "Event"},
		{"page nil", func(c *customerio.PipelinesClient) error { return c.Page(ctx, nil) }, "payload"},
		{"page no ids", func(c *customerio.PipelinesClient) error {
			return c.Page(ctx, &customerio.PagePayload{Name: "x"})
		}, "UserID or AnonymousID"},
		{"screen nil", func(c *customerio.PipelinesClient) error { return c.Screen(ctx, nil) }, "payload"},
		{"screen no ids", func(c *customerio.PipelinesClient) error {
			return c.Screen(ctx, &customerio.ScreenPayload{Name: "x"})
		}, "UserID or AnonymousID"},
		{"group nil", func(c *customerio.PipelinesClient) error { return c.Group(ctx, nil) }, "payload"},
		{"group no group id", func(c *customerio.PipelinesClient) error {
			return c.Group(ctx, &customerio.GroupPayload{UserID: "1"})
		}, "GroupID"},
		{"alias nil", func(c *customerio.PipelinesClient) error { return c.Alias(ctx, nil) }, "payload"},
		{"alias no ids", func(c *customerio.PipelinesClient) error {
			return c.Alias(ctx, &customerio.AliasPayload{PreviousID: "p"})
		}, "UserID or AnonymousID"},
		{"alias anonymous id, no previous id", func(c *customerio.PipelinesClient) error {
			return c.Alias(ctx, &customerio.AliasPayload{AnonymousID: "a"})
		}, "PreviousID"},
		{"alias no previous id", func(c *customerio.PipelinesClient) error {
			return c.Alias(ctx, &customerio.AliasPayload{UserID: "1"})
		}, "PreviousID"},
		{"batch empty", func(c *customerio.PipelinesClient) error { return c.Batch(ctx) }, "items"},
		{"batch nil item", func(c *customerio.PipelinesClient) error {
			return c.Batch(ctx, &customerio.IdentifyPayload{UserID: "1"}, nil)
		}, "items"},
		{"batch typed nil item", func(c *customerio.PipelinesClient) error {
			var p *customerio.TrackPayload
			return c.Batch(ctx, p)
		}, "items"},
		{"batch identify item no ids", func(c *customerio.PipelinesClient) error {
			return c.Batch(ctx, &customerio.TrackPayload{UserID: "1", Event: "x"}, &customerio.IdentifyPayload{Traits: map[string]any{"plan": "pro"}})
		}, "items[1].UserID or AnonymousID"},
		{"batch track item no ids", func(c *customerio.PipelinesClient) error {
			return c.Batch(ctx, &customerio.IdentifyPayload{UserID: "1"}, &customerio.GroupPayload{GroupID: "g"}, &customerio.TrackPayload{Event: "x"})
		}, "items[2].UserID, AnonymousID or GroupID"},
		{"batch track item no event", func(c *customerio.PipelinesClient) error {
			return c.Batch(ctx, &customerio.TrackPayload{GroupID: "g"})
		}, "items[0].Event"},
		{"batch page item no ids", func(c *customerio.PipelinesClient) error {
			return c.Batch(ctx, &customerio.PagePayload{Name: "x"})
		}, "items[0].UserID or AnonymousID"},
		{"batch screen item no ids", func(c *customerio.PipelinesClient) error {
			return c.Batch(ctx, &customerio.IdentifyPayload{UserID: "1"}, &customerio.ScreenPayload{Name: "x"})
		}, "items[1].UserID or AnonymousID"},
		{"batch group item no group id", func(c *customerio.PipelinesClient) error {
			return c.Batch(ctx, &customerio.IdentifyPayload{UserID: "1"}, &customerio.TrackPayload{UserID: "1", Event: "x"}, &customerio.GroupPayload{UserID: "1"})
		}, "items[2].GroupID"},
		{"batch alias item no ids", func(c *customerio.PipelinesClient) error {
			return c.Batch(ctx, &customerio.AliasPayload{PreviousID: "p"})
		}, "items[0].UserID or AnonymousID"},
		{"batch alias item no previous id", func(c *customerio.PipelinesClient) error {
			return c.Batch(ctx, &customerio.IdentifyPayload{UserID: "1"}, &customerio.AliasPayload{AnonymousID: "a"})
		}, "items[1].PreviousID"},
		{"batch first bad item wins", func(c *customerio.PipelinesClient) error {
			return c.Batch(ctx, &customerio.IdentifyPayload{UserID: "1"}, &customerio.GroupPayload{}, &customerio.AliasPayload{})
		}, "items[1].GroupID"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client, seen := newTestPipelinesClient(t)
			err := c.call(client)
			var perr customerio.ParamError
			if !errors.As(err, &perr) {
				t.Fatalf("expected a ParamError, got %v", err)
			}
			if perr.Param != c.param {
				t.Errorf("wrong param. got: %q, want: %q", perr.Param, c.param)
			}
			if n := len(seen()); n != 0 {
				t.Errorf("expected no request, got %d", n)
			}
		})
	}
}

func TestPipelinesClientBatch(t *testing.T) {
	client, seen := newTestPipelinesClient(t)
	items := []customerio.PipelinesBatchItem{
		&customerio.IdentifyPayload{UserID: "1", Traits: map[string]any{"plan": "pro"}},
		&customerio.TrackPayload{UserID: "1", Event: "Subscribed"},
		&customerio.PagePayload{UserID: "1", Name: "Pricing"},
		&customerio.ScreenPayload{UserID: "1", Name: "Settings"},
		&customerio.GroupPayload{UserID: "1", GroupID: "acme-co"},
		&customerio.AliasPayload{UserID: "1", PreviousID: "anon-1", PipelinesCommon: customerio.PipelinesCommon{MessageID: "msg-1"}},
	}
	if err := client.Batch(context.Background(), items...); err != nil {
		t.Fatal(err)
	}
	got := onlyRequest(t, seen)
	if got.path != "/v1/batch" {
		t.Errorf("wrong path. got: %s, want: /v1/batch", got.path)
	}
	if len(got.body) != 1 {
		t.Errorf("expected only a batch field, got %v", got.body)
	}
	batch, _ := got.body["batch"].([]any)
	if len(batch) != len(items) {
		t.Fatalf("expected %d items, got %d", len(items), len(batch))
	}
	wantTypes := []string{"identify", "track", "page", "screen", "group", "alias"}
	ids := map[string]bool{}
	for i, raw := range batch {
		item, _ := raw.(map[string]any)
		if item["type"] != wantTypes[i] {
			t.Errorf("item %d: wrong type. got: %v, want: %s", i, item["type"], wantTypes[i])
		}
		if item["userId"] != "1" {
			t.Errorf("item %d: wrong userId. got: %v", i, item["userId"])
		}
		id, _ := item["messageId"].(string)
		if id == "" || ids[id] {
			t.Errorf("item %d: expected its own messageId, got %q", i, id)
		}
		ids[id] = true
		if _, ok := item["timestamp"]; !ok {
			t.Errorf("item %d: expected a timestamp", i)
		}
		if _, ok := item["context"].(map[string]any)["library"]; !ok {
			t.Errorf("item %d: expected context.library", i)
		}
	}
	if batch[1].(map[string]any)["event"] != "Subscribed" {
		t.Errorf("wrong track event. got: %v", batch[1])
	}
	if batch[4].(map[string]any)["groupId"] != "acme-co" {
		t.Errorf("wrong group groupId. got: %v", batch[4])
	}
	if batch[5].(map[string]any)["messageId"] != "msg-1" {
		t.Errorf("expected the caller's messageId, got %v", batch[5])
	}
}

func TestPipelinesClientBatchIdentityShapes(t *testing.T) {
	client, seen := newTestPipelinesClient(t)
	err := client.Batch(context.Background(),
		&customerio.AliasPayload{AnonymousID: "anon-1", PreviousID: "anon-0"},
		&customerio.GroupPayload{GroupID: "acme-co"},
		&customerio.TrackPayload{GroupID: "acme-co", Event: "Plan Upgraded"},
	)
	if err != nil {
		t.Fatal(err)
	}
	batch, _ := onlyRequest(t, seen).body["batch"].([]any)
	if len(batch) != 3 {
		t.Fatalf("expected 3 items, got %d", len(batch))
	}
	want := []map[string]any{
		{"type": "alias", "anonymousId": "anon-1", "previousId": "anon-0"},
		{"type": "group", "groupId": "acme-co"},
		{"type": "track", "groupId": "acme-co", "event": "Plan Upgraded"},
	}
	for i, raw := range batch {
		item, _ := raw.(map[string]any)
		for k, v := range want[i] {
			if item[k] != v {
				t.Errorf("item %d: wrong %s. got: %v, want: %v", i, k, item[k], v)
			}
		}
		for _, k := range []string{"userId", "anonymousId"} {
			if _, ok := want[i][k]; ok {
				continue
			}
			if _, ok := item[k]; ok {
				t.Errorf("item %d: expected no %s, got %v", i, k, item[k])
			}
		}
	}
}

func TestPipelinesClientErrorStatus(t *testing.T) {
	srv, _ := pipelinesServer(t, false, http.StatusUnauthorized, `{"errors":[{"reason":"invalid","field":"authorization"}]}`)
	client, err := customerio.NewPipelinesClient("write-key", customerio.WithURL(srv.URL), customerio.WithPipelinesStrictMode())
	if err != nil {
		t.Fatal(err)
	}
	err = client.Track(context.Background(), &customerio.TrackPayload{UserID: "1", Event: "x"})
	var cioErr *customerio.CustomerIOError
	if !errors.As(err, &cioErr) {
		t.Fatalf("expected a *CustomerIOError, got %v", err)
	}
	if cioErr.StatusCode() != http.StatusUnauthorized {
		t.Errorf("wrong status. got: %d, want: %d", cioErr.StatusCode(), http.StatusUnauthorized)
	}
	if cioErr.URL() != srv.URL+"/v1/track" {
		t.Errorf("wrong url. got: %s, want: %s", cioErr.URL(), srv.URL+"/v1/track")
	}
}

func TestPipelinesOptionsIgnoredByOtherClients(t *testing.T) {
	opts := []customerio.Option{customerio.WithPipelinesStrictMode(), customerio.WithPipelinesDefaultContext(&customerio.PipelinesContext{IP: "1.1.1.1"})}
	api := customerio.NewAPIClient("key", opts...)
	if api.URL != "https://api.customer.io" {
		t.Errorf("wrong api url. got: %s", api.URL)
	}
	track := customerio.NewTrackClient("site", "key", opts...)
	if track.URL != "https://track.customer.io" {
		t.Errorf("wrong track url. got: %s", track.URL)
	}
	if _, err := customerio.NewClient("sk_eu_abc", opts...); err != nil {
		t.Errorf("expected NewClient to accept pipelines options, got %v", err)
	}
}
