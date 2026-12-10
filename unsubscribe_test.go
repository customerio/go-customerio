package customerio_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestUnsubscribe(t *testing.T) {
	client, got, srv := trackAPIServer(t, http.StatusOK, "")
	defer srv.Close()

	if err := client.Unsubscribe(context.Background(), "dgOq0QQBAA", true); err != nil {
		t.Fatal(err)
	}
	if err := client.Unsubscribe(context.Background(), "dgOq0QQBAA", false); err != nil {
		t.Fatal(err)
	}
	if len(*got) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(*got))
	}
	for i, want := range []string{`{"unsubscribe":true}`, `{"unsubscribe":false}`} {
		r := (*got)[i]
		if r.method != "POST" || r.path != "/unsubscribe/dgOq0QQBAA" {
			t.Errorf("unexpected request %s %s", r.method, r.path)
		}
		checkBasicAuth(t, r)
		checkJSONBody(t, r, want)
	}
}

func TestUnsubscribeEscapesDeliveryID(t *testing.T) {
	client, got, srv := trackAPIServer(t, http.StatusOK, "")
	defer srv.Close()

	if err := client.Unsubscribe(context.Background(), "a/b c", true); err != nil {
		t.Fatal(err)
	}
	if len(*got) != 1 || (*got)[0].path != "/unsubscribe/a%2Fb%20c" {
		t.Errorf("unexpected requests %#v", *got)
	}
}

func TestUnsubscribeParams(t *testing.T) {
	client, got, srv := trackAPIServer(t, http.StatusOK, "")
	defer srv.Close()

	checkParamError(t, client.Unsubscribe(context.Background(), "", true), "deliveryID")
	if len(*got) != 0 {
		t.Errorf("expected no request, got %d", len(*got))
	}
}

func TestUnsubscribeError(t *testing.T) {
	client, _, srv := trackAPIServer(t, http.StatusBadRequest, "")
	defer srv.Close()

	err := client.Unsubscribe(context.Background(), "not-a-delivery", true)
	var cioErr *customerio.CustomerIOError
	if !errors.As(err, &cioErr) || cioErr.StatusCode() != http.StatusBadRequest {
		t.Fatalf("expected a 400 *CustomerIOError, got %v", err)
	}
}

func TestUnsubscribeWithOneKeyClient(t *testing.T) {
	var auth, path string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		auth = req.Header.Get("Authorization")
		path = req.URL.Path
	}))
	defer srv.Close()

	client, err := customerio.NewClient("sk_us_secret", customerio.WithURL(srv.URL), customerio.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Track().Unsubscribe(context.Background(), "dgOq0QQBAA", true); err != nil {
		t.Fatal(err)
	}
	if path != "/unsubscribe/dgOq0QQBAA" {
		t.Errorf("unexpected path %s", path)
	}
	if auth != "Bearer sk_us_secret" {
		t.Errorf("expected Bearer auth, got %q", auth)
	}
}
