package customerio_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

type trackAPIRequest struct {
	method string
	path   string
	auth   string
	ctype  string
	body   []byte
}

// trackAPIServer answers every request with status and response, and
// records the requests it gets.
func trackAPIServer(t *testing.T, status int, response string) (*customerio.CustomerIO, *[]trackAPIRequest, *httptest.Server) {
	t.Helper()
	var got []trackAPIRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		b, err := io.ReadAll(req.Body)
		if err != nil {
			t.Error(err)
		}
		got = append(got, trackAPIRequest{
			method: req.Method,
			path:   req.URL.EscapedPath(),
			auth:   req.Header.Get("Authorization"),
			ctype:  req.Header.Get("Content-Type"),
			body:   b,
		})
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	client := customerio.NewTrackClient("site", "key")
	client.URL = srv.URL
	return client, &got, srv
}

func checkBasicAuth(t *testing.T, r trackAPIRequest) {
	t.Helper()
	want := "Basic " + base64.URLEncoding.EncodeToString([]byte("site:key"))
	if r.auth != want {
		t.Errorf("expected Authorization %q, got %q", want, r.auth)
	}
}

func checkJSONBody(t *testing.T, r trackAPIRequest, want string) {
	t.Helper()
	if r.ctype != "application/json" {
		t.Errorf("expected a JSON body, got Content-Type %q", r.ctype)
	}
	var gotV, wantV any
	if err := json.Unmarshal(r.body, &gotV); err != nil {
		t.Fatalf("body is not JSON: %q", r.body)
	}
	if err := json.Unmarshal([]byte(want), &wantV); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotV, wantV) {
		t.Errorf("expected body %s, got %s", want, r.body)
	}
}

func TestGetAccountRegion(t *testing.T) {
	client, got, srv := trackAPIServer(t, http.StatusOK, `{"url":"https://track-eu.customer.io","region":"eu","environment_id":3}`)
	defer srv.Close()

	region, err := client.GetAccountRegion(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := customerio.AccountRegion{URL: "https://track-eu.customer.io", Region: customerio.RegionEU, EnvironmentID: 3}
	if *region != want {
		t.Errorf("expected %#v, got %#v", want, *region)
	}
	if len(*got) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*got))
	}
	r := (*got)[0]
	if r.method != "GET" || r.path != "/api/v1/accounts/region" || len(r.body) != 0 {
		t.Errorf("unexpected request %s %s %q", r.method, r.path, r.body)
	}
	checkBasicAuth(t, r)
}

func TestGetAccountRegionError(t *testing.T) {
	client, _, srv := trackAPIServer(t, http.StatusForbidden, `{"meta":{"error":"public keys can't use this endpoint"}}`)
	defer srv.Close()

	region, err := client.GetAccountRegion(context.Background())
	if region != nil {
		t.Errorf("expected no region, got %#v", region)
	}
	var cioErr *customerio.CustomerIOError
	if !errors.As(err, &cioErr) || cioErr.StatusCode() != http.StatusForbidden {
		t.Fatalf("expected a 403 *CustomerIOError, got %v", err)
	}
}

func TestGetAccountRegionWithOneKeyClient(t *testing.T) {
	var auth, path string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		auth = req.Header.Get("Authorization")
		path = req.URL.Path
		_, _ = w.Write([]byte(`{"url":"https://track.customer.io","region":"us","environment_id":3}`))
	}))
	defer srv.Close()

	client, err := customerio.NewClient("sk_us_secret", customerio.WithURL(srv.URL), customerio.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}
	region, err := client.Track().GetAccountRegion(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if region.Region != customerio.RegionUS || path != "/api/v1/accounts/region" {
		t.Errorf("unexpected region %#v for %s", region, path)
	}
	if auth != "Bearer sk_us_secret" {
		t.Errorf("expected Bearer auth, got %q", auth)
	}
}

func TestSubmitForm(t *testing.T) {
	client, got, srv := trackAPIServer(t, http.StatusNoContent, "")
	defer srv.Close()

	err := client.SubmitForm(context.Background(), "contact us/2", map[string]string{
		"email":      "jane@example.com",
		"first_name": "Jane",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(*got) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*got))
	}
	r := (*got)[0]
	if r.method != "POST" || r.path != "/api/v1/forms/contact%20us%2F2/submit" {
		t.Errorf("unexpected request %s %s", r.method, r.path)
	}
	checkBasicAuth(t, r)
	checkJSONBody(t, r, `{"data":{"email":"jane@example.com","first_name":"Jane"}}`)
}

func TestSubmitFormParams(t *testing.T) {
	client, got, srv := trackAPIServer(t, http.StatusNoContent, "")
	defer srv.Close()
	ctx := context.Background()

	checkParamError(t, client.SubmitForm(ctx, "", map[string]string{"email": "jane@example.com"}), "formID")
	checkParamError(t, client.SubmitForm(ctx, "signup", nil), "data")
	checkParamError(t, client.SubmitForm(ctx, "signup", map[string]string{}), "data")
	if len(*got) != 0 {
		t.Errorf("expected no request, got %d", len(*got))
	}
}

func TestSubmitFormError(t *testing.T) {
	client, _, srv := trackAPIServer(t, http.StatusBadRequest, `{"meta":{"errors":["missing identifier form field"]}}`)
	defer srv.Close()

	err := client.SubmitForm(context.Background(), "signup", map[string]string{"email_address": "jane@example.com"})
	var cioErr *customerio.CustomerIOError
	if !errors.As(err, &cioErr) || cioErr.StatusCode() != http.StatusBadRequest {
		t.Fatalf("expected a 400 *CustomerIOError, got %v", err)
	}
	if string(cioErr.Body()) != `{"meta":{"errors":["missing identifier form field"]}}` {
		t.Errorf("unexpected body %q", cioErr.Body())
	}
}
