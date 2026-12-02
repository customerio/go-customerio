package customerio_test

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

// authRecord is one request seen by bearerServer.
type authRecord struct {
	method string
	path   string
	auth   string
	ua     string
}

// bearerServer starts an https test server that answers every request with
// 200 and "{}", recording its method, path, Authorization and User-Agent.
// It returns the server and a function that reports the requests so far.
func bearerServer(t *testing.T) (*httptest.Server, func() []authRecord) {
	t.Helper()
	var (
		mu   sync.Mutex
		seen []authRecord
	)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		seen = append(seen, authRecord{
			method: req.Method,
			path:   req.URL.Path,
			auth:   req.Header.Get("Authorization"),
			ua:     req.Header.Get("User-Agent"),
		})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{}"))
	}))
	t.Cleanup(srv.Close)
	return srv, func() []authRecord {
		mu.Lock()
		defer mu.Unlock()
		return append([]authRecord(nil), seen...)
	}
}

func TestNewClientErrors(t *testing.T) {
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
		{"http url", "sk_us_abc", []customerio.Option{customerio.WithURL("http://example.com")}, "must start with https://"},
		{"http url on legacy key", "legacy", []customerio.Option{customerio.WithURL("http://localhost:8080")}, "must start with https://"},
		{"url without scheme", "sk_us_abc", []customerio.Option{customerio.WithURL("example.com")}, "not a valid URL"},
		{"unparseable url", "sk_us_abc", []customerio.Option{customerio.WithURL("https://exa mple.com")}, "not a valid URL"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client, err := customerio.NewClient(c.key, c.opts...)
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

func TestNewClientRegion(t *testing.T) {
	cases := []struct {
		name string
		key  string
		opts []customerio.Option
		want customerio.Region
	}{
		{"secret us key", "sk_us_abc", nil, customerio.RegionUS},
		{"secret eu key", "sk_eu_abc", nil, customerio.RegionEU},
		{"public us key", "pk_us_abc", nil, customerio.RegionUS},
		{"public eu key", "pk_eu_abc", nil, customerio.RegionEU},
		{"eu key with matching region", "sk_eu_abc", []customerio.Option{customerio.WithRegion(customerio.RegionEU)}, customerio.RegionEU},
		{"eu key with whitespace", "  sk_eu_abc\n", nil, customerio.RegionEU},
		{"legacy key", "abc123", nil, customerio.RegionUS},
		{"legacy key with eu region", "abc123", []customerio.Option{customerio.WithRegion(customerio.RegionEU)}, customerio.RegionEU},
		{"unknown region in prefix is legacy", "sk_ap_abc", nil, customerio.RegionUS},
		{"prefix without separator is legacy", "sk_eu", nil, customerio.RegionUS},
		{"uppercase prefix is legacy", "SK_EU_abc", nil, customerio.RegionUS},
		{"nil option is ignored", "sk_eu_abc", []customerio.Option{nil}, customerio.RegionEU},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client, err := customerio.NewClient(c.key, c.opts...)
			if err != nil {
				t.Fatal(err)
			}
			if got := client.Region(); got != c.want {
				t.Errorf("wrong region. got: %s, want: %s", got, c.want)
			}
			if got := client.Track().URL; got != c.want.TrackURL() {
				t.Errorf("wrong track url. got: %s, want: %s", got, c.want.TrackURL())
			}
			if strings.HasPrefix(strings.TrimSpace(c.key), "pk_") {
				return
			}
			api, err := client.API()
			if err != nil {
				t.Fatal(err)
			}
			if api.URL != c.want.APIURL() {
				t.Errorf("wrong api url. got: %s, want: %s", api.URL, c.want.APIURL())
			}
		})
	}
}

func TestNewClientSendsBearerOnTrackAPI(t *testing.T) {
	srv, seen := bearerServer(t)
	client, err := customerio.NewClient(" sk_us_secret\n", customerio.WithURL(srv.URL), customerio.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}
	track := client.Track()
	ctx := context.Background()
	primary := customerio.Identifier{Type: customerio.IdentifierTypeID, Value: "1"}
	secondary := customerio.Identifier{Type: customerio.IdentifierTypeEmail, Value: "a@example.com"}

	calls := []struct {
		name   string
		method string
		path   string
		call   func() error
	}{
		{"Identify", "PUT", "/api/v1/customers/1", func() error { return track.Identify("1", map[string]any{"a": "1"}) }},
		{"Track", "POST", "/api/v1/customers/1/events", func() error { return track.Track("1", "test", nil) }},
		{"TrackAnonymous", "POST", "/api/v1/events", func() error { return track.TrackAnonymous("anon", "test", nil) }},
		{"Delete", "DELETE", "/api/v1/customers/1", func() error { return track.Delete("1") }},
		{"AddDevice", "PUT", "/api/v1/customers/1/devices", func() error { return track.AddDevice("1", "device", "ios", nil) }},
		{"DeleteDevice", "DELETE", "/api/v1/customers/1/devices/device", func() error { return track.DeleteDevice("1", "device") }},
		{"Suppress", "POST", "/api/v1/customers/1/suppress", func() error { return track.Suppress("1") }},
		{"Unsuppress", "POST", "/api/v1/customers/1/unsuppress", func() error { return track.Unsuppress("1") }},
		{"MergeCustomers", "POST", "/api/v1/merge_customers", func() error { return track.MergeCustomers(primary, secondary) }},
		{"AddPeopleToSegment", "POST", "/api/v1/segments/7/add_customers", func() error { return track.AddPeopleToSegment(ctx, 7, []string{"1"}) }},
		{"RemovePeopleFromSegment", "POST", "/api/v1/segments/7/remove_customers", func() error { return track.RemovePeopleFromSegment(ctx, 7, []string{"1"}) }},
	}

	for i, c := range calls {
		t.Run(c.name, func(t *testing.T) {
			if err := c.call(); err != nil {
				t.Fatal(err)
			}
			got := seen()
			if len(got) != i+1 {
				t.Fatalf("expected %d requests, got %d", i+1, len(got))
			}
			req := got[i]
			if req.method != c.method || req.path != c.path {
				t.Errorf("wrong request. got: %s %s, want: %s %s", req.method, req.path, c.method, c.path)
			}
			if req.auth != "Bearer sk_us_secret" {
				t.Errorf("wrong Authorization. got: %q, want: %q", req.auth, "Bearer sk_us_secret")
			}
		})
	}
}

func TestNewClientSendsBearerOnAppAPI(t *testing.T) {
	srv, seen := bearerServer(t)
	client, err := customerio.NewClient("sk_eu_secret", customerio.WithURL(srv.URL), customerio.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}
	api, err := client.API()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	calls := []struct {
		name   string
		method string
		path   string
		call   func() error
	}{
		{"SendEmail", "POST", "/v1/send/email", func() error {
			_, err := api.SendEmail(ctx, &customerio.SendEmailRequest{TransactionalMessageID: "1", Identifiers: map[string]string{"id": "1"}})
			return err
		}},
		{"TriggerBroadcast", "POST", "/v1/campaigns/3/triggers", func() error {
			_, err := api.TriggerBroadcast(ctx, 3, nil, customerio.BroadcastRecipients{}, customerio.BroadcastOptions{})
			return err
		}},
		{"GetImport", "GET", "/v1/imports/5", func() error {
			_, err := api.GetImport(ctx, 5)
			return err
		}},
	}

	for i, c := range calls {
		t.Run(c.name, func(t *testing.T) {
			if err := c.call(); err != nil {
				t.Fatal(err)
			}
			got := seen()
			if len(got) != i+1 {
				t.Fatalf("expected %d requests, got %d", i+1, len(got))
			}
			req := got[i]
			if req.method != c.method || req.path != c.path {
				t.Errorf("wrong request. got: %s %s, want: %s %s", req.method, req.path, c.method, c.path)
			}
			if req.auth != "Bearer sk_eu_secret" {
				t.Errorf("wrong Authorization. got: %q, want: %q", req.auth, "Bearer sk_eu_secret")
			}
		})
	}
}

func TestNewClientPublicKeyRefusesAppAPI(t *testing.T) {
	srv, seen := bearerServer(t)
	client, err := customerio.NewClient("pk_us_public", customerio.WithURL(srv.URL), customerio.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}

	api, err := client.API()
	if api != nil {
		t.Errorf("expected no App API client for a public key, got %#v", api)
	}
	var capErr *customerio.KeyCapabilityError
	if !errors.As(err, &capErr) {
		t.Fatalf("expected a *KeyCapabilityError, got %T: %v", err, err)
	}
	if capErr.Capability != "transactional" {
		t.Errorf("wrong capability. got: %q, want: %q", capErr.Capability, "transactional")
	}
	if !strings.Contains(err.Error(), "pk_") || !strings.Contains(err.Error(), "sk_") {
		t.Errorf("expected the error to name both key types, got %q", err)
	}
	if got := seen(); len(got) != 0 {
		t.Fatalf("expected no requests, got %d", len(got))
	}

	// A public key still tracks, with the key as a Bearer token.
	if err := client.Track().Identify("1", map[string]any{"a": "1"}); err != nil {
		t.Fatal(err)
	}
	got := seen()
	if len(got) != 1 || got[0].auth != "Bearer pk_us_public" {
		t.Errorf("expected one Track request with Bearer pk_us_public, got %#v", got)
	}
}

func TestNewClientAppliesOptionsToBothAPIs(t *testing.T) {
	srv, seen := bearerServer(t)
	hc := srv.Client()
	client, err := customerio.NewClient("sk_us_secret",
		customerio.WithURL(srv.URL),
		customerio.WithHTTPClient(hc),
		customerio.WithUserAgent("custom-agent"),
	)
	if err != nil {
		t.Fatal(err)
	}
	track := client.Track()
	api, err := client.API()
	if err != nil {
		t.Fatal(err)
	}

	if track.URL != srv.URL || api.URL != srv.URL {
		t.Errorf("wrong urls. got track: %s, api: %s, want: %s", track.URL, api.URL, srv.URL)
	}
	if track.Client != hc || api.Client != hc {
		t.Errorf("expected both APIs to use the given HTTP client")
	}
	if track.UserAgent != "custom-agent" || api.UserAgent != "custom-agent" {
		t.Errorf("wrong user agents. got track: %s, api: %s", track.UserAgent, api.UserAgent)
	}

	if err := track.Identify("1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := api.GetImport(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	for _, req := range seen() {
		if req.ua != "custom-agent" {
			t.Errorf("wrong User-Agent on %s %s. got: %q", req.method, req.path, req.ua)
		}
	}

	if client.Track() != track {
		t.Error("expected Track to return the same client each time")
	}
	if again, _ := client.API(); again != api {
		t.Error("expected API to return the same client each time")
	}
}

func TestNewClientDefaults(t *testing.T) {
	client, err := customerio.NewClient("sk_us_secret")
	if err != nil {
		t.Fatal(err)
	}
	api, err := client.API()
	if err != nil {
		t.Fatal(err)
	}
	if client.Track().UserAgent != customerio.DefaultUserAgent || api.UserAgent != customerio.DefaultUserAgent {
		t.Errorf("expected the default user agent on both APIs")
	}
	if api.Key != "sk_us_secret" {
		t.Errorf("wrong App API key. got: %q", api.Key)
	}
}

// NewTrackClient must keep Basic site ID and API key auth, even alongside a
// Bearer client from NewClient.
func TestNewTrackClientStillSendsBasicAuth(t *testing.T) {
	srv, seen := bearerServer(t)
	if _, err := customerio.NewClient("sk_us_secret", customerio.WithURL(srv.URL), customerio.WithHTTPClient(srv.Client())); err != nil {
		t.Fatal(err)
	}

	track := customerio.NewTrackClient("siteid", "apikey", customerio.WithURL(srv.URL), customerio.WithHTTPClient(srv.Client()))
	if err := track.Identify("1", map[string]any{"a": "1"}); err != nil {
		t.Fatal(err)
	}

	want := "Basic " + base64.URLEncoding.EncodeToString([]byte("siteid:apikey"))
	got := seen()
	if len(got) != 1 || got[0].auth != want {
		t.Errorf("expected one request with %q, got %#v", want, got)
	}
}
