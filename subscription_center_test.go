package customerio_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestListSubscriptionTopics(t *testing.T) {
	response := `{"topics":[` +
		`{"id":1,"identifier":"topic_1","name":"Product Updates","description":"For people who want updates on product releases.","subscribed_by_default":false},` +
		`{"id":4,"identifier":"topic_4","name":"Newsletter","description":"","subscribed_by_default":true}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/subscription_topics", nil)
	})
	defer srv.Close()

	topics, err := api.ListSubscriptionTopics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []customerio.SubscriptionTopic{
		{ID: 1, Identifier: "topic_1", Name: "Product Updates", Description: "For people who want updates on product releases."},
		{ID: 4, Identifier: "topic_4", Name: "Newsletter", SubscribedByDefault: true},
	}
	if !reflect.DeepEqual(topics, want) {
		t.Errorf("want %#v got %#v", want, topics)
	}
}

func TestListSubscriptionTopicsEmpty(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"topics":[]}`, nil)
	defer srv.Close()

	topics, err := api.ListSubscriptionTopics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(topics) != 0 {
		t.Errorf("expected no topics, got %#v", topics)
	}
}

func TestListSubscriptionTopicsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusUnauthorized, `{"meta":{"error":"unauthorized"}}`, nil)
	defer srv.Close()

	topics, err := api.ListSubscriptionTopics(context.Background())
	checkStatusError(t, err, http.StatusUnauthorized)
	if topics != nil {
		t.Errorf("expected nil topics, got %#v", topics)
	}
}

func TestListSubscriptionChannels(t *testing.T) {
	response := `{"channels":[` +
		`{"id":1,"type":"email","name":"Email","description":"Email messages","subscribed_by_default":true},` +
		`{"id":2,"type":"web_push","name":"Web browsers","description":"","subscribed_by_default":false}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/subscription_channels", nil)
	})
	defer srv.Close()

	channels, err := api.ListSubscriptionChannels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []customerio.SubscriptionChannel{
		{ID: 1, Type: "email", Name: "Email", Description: "Email messages", SubscribedByDefault: true},
		{ID: 2, Type: "web_push", Name: "Web browsers"},
	}
	if !reflect.DeepEqual(channels, want) {
		t.Errorf("want %#v got %#v", want, channels)
	}
}

func TestListSubscriptionChannelsEmpty(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"channels":[]}`, nil)
	defer srv.Close()

	channels, err := api.ListSubscriptionChannels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(channels) != 0 {
		t.Errorf("expected no channels, got %#v", channels)
	}
}

func TestListSubscriptionChannelsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusUnauthorized, `{"meta":{"error":"unauthorized"}}`, nil)
	defer srv.Close()

	channels, err := api.ListSubscriptionChannels(context.Background())
	checkStatusError(t, err, http.StatusUnauthorized)
	if channels != nil {
		t.Errorf("expected nil channels, got %#v", channels)
	}
}

func TestGetSubscriptionCenterTokenRejectsEmptyID(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()

	token, err := api.GetSubscriptionCenterToken(context.Background(), "")
	checkParamError(t, err, "customerID")
	if token != nil {
		t.Errorf("expected nil token, got %#v", token)
	}
}

func TestGetSubscriptionCenterToken(t *testing.T) {
	response := `{"token":"abc.def","url":"https://track.customer.io/u/i/abc.def"}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/subscription_center/42/token", nil)
	})
	defer srv.Close()

	token, err := api.GetSubscriptionCenterToken(context.Background(), "42")
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.SubscriptionCenterToken{Token: "abc.def", URL: "https://track.customer.io/u/i/abc.def"}
	if !reflect.DeepEqual(token, want) {
		t.Errorf("want %#v got %#v", want, token)
	}
}

func TestGetSubscriptionCenterTokenEscapesID(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"token":"t","url":"u"}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/subscription_center/a%2Fb%3Fc%20d/token", nil)
	})
	defer srv.Close()

	if _, err := api.GetSubscriptionCenterToken(context.Background(), "a/b?c d"); err != nil {
		t.Fatal(err)
	}
}

func TestGetSubscriptionCenterTokenUnknownPerson(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusBadRequest, `{"errors":[{"detail":"bad request","status":"400"}]}`, nil)
	defer srv.Close()

	token, err := api.GetSubscriptionCenterToken(context.Background(), "nobody")
	checkStatusError(t, err, http.StatusBadRequest)
	if token != nil {
		t.Errorf("expected nil token, got %#v", token)
	}
}
