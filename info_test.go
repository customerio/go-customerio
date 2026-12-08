package customerio_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

func TestListIPAddresses(t *testing.T) {
	response := `{"ip_addresses":["35.188.196.183","104.198.177.219","104.154.232.87"]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/info/ip_addresses", nil)
	})
	defer srv.Close()

	addresses, err := api.ListIPAddresses(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"35.188.196.183", "104.198.177.219", "104.154.232.87"}
	if !reflect.DeepEqual(addresses, want) {
		t.Errorf("want %#v got %#v", want, addresses)
	}
}

func TestListIPAddressesEmpty(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"ip_addresses":[]}`, nil)
	defer srv.Close()

	addresses, err := api.ListIPAddresses(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(addresses) != 0 {
		t.Errorf("expected no addresses, got %#v", addresses)
	}
}

func TestListIPAddressesError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusTooManyRequests, `{"meta":{"error":"too many requests"}}`, nil)
	defer srv.Close()

	addresses, err := api.ListIPAddresses(context.Background())
	checkStatusError(t, err, http.StatusTooManyRequests)
	if addresses != nil {
		t.Errorf("expected nil addresses, got %#v", addresses)
	}
}
