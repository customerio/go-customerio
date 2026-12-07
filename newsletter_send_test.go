package customerio_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testScheduledNewsletter = `{"newsletter":{"id":128275,"name":"Weekly Product Update","type":"email","content_ids":[45],"send_state":"scheduled","sent_at":null,"scheduled_at":1719849600,"timezone":"America/New_York","recipient_segment_ids":[42]}}`

func TestNewsletterSendRejectInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	_, err := api.CreateNewsletter(ctx, nil)
	checkParamError(t, err, "req")
	_, err = api.CreateNewsletter(ctx, &customerio.CreateNewsletterRequest{Type: "email", Subject: "Hi", Body: "<p>Hi</p>"})
	checkParamError(t, err, "Name")

	err = api.DeleteNewsletter(ctx, 0)
	checkParamError(t, err, "newsletterID")
	err = api.DeleteNewsletter(ctx, -1)
	checkParamError(t, err, "newsletterID")

	_, err = api.SendNewsletter(ctx, 0, nil)
	checkParamError(t, err, "newsletterID")
	_, err = api.SendNewsletter(ctx, -2, &customerio.SendNewsletterRequest{})
	checkParamError(t, err, "newsletterID")

	_, err = api.ScheduleNewsletter(ctx, 0, &customerio.ScheduleNewsletterRequest{})
	checkParamError(t, err, "newsletterID")
	_, err = api.ScheduleNewsletter(ctx, 128275, nil)
	checkParamError(t, err, "req")
	_, err = api.ScheduleNewsletter(ctx, 128275, &customerio.ScheduleNewsletterRequest{ScheduledAt: -1})
	checkParamError(t, err, "ScheduledAt")
	_, err = api.ScheduleNewsletter(ctx, 128275, &customerio.ScheduleNewsletterRequest{ScheduledAt: 1719849600})
	checkParamError(t, err, "Timezone")
}

func TestCreateNewsletter(t *testing.T) {
	want := `{"name":"Weekly update","type":"email","recipients":{"and":[{"or":[{"segment":{"id":42}}]}]},"subject":"This week","body":"\u003cp\u003eHi\u003c/p\u003e"}`
	api, srv := importServer(t, http.StatusOK, testNewsletterWithVariants, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters")
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	n, err := api.CreateNewsletter(context.Background(), &customerio.CreateNewsletterRequest{
		Name: "Weekly update",
		Type: "email",
		Recipients: map[string]any{
			"and": []any{map[string]any{"or": []any{map[string]any{"segment": map[string]any{"id": 42}}}}},
		},
		Subject: "This week",
		Body:    "<p>Hi</p>",
	})
	if err != nil {
		t.Fatal(err)
	}
	checkNewsletterWithVariants(t, n)
}

func TestCreateNewsletterAllFields(t *testing.T) {
	want := `{"name":"Launch","type":"email","recipient_file_url":"https://files.example.com/a.csv",` +
		`"send_now":true,"scheduled_at":1719849600,"expires_after":0,"subscription_topic_id":5,"tag_ids":[1,2],"deduped":false,` +
		`"rate_limit_email_rate":500,"rate_limit_time_period":60,"rate_limit_spread":true,` +
		`"subject":"Hi","preheader_text":"Pre","body":"\u003cp\u003eHi\u003c/p\u003e","body_plain":"Hi","layout_id":3,` +
		`"from":"Team \u003cteam@example.com\u003e","from_id":7,"body_json":"{}","request_method":"POST","url":"https://hooks.example.com",` +
		`"web_origin":"https://shop.example.com"}`
	api, srv := importServer(t, http.StatusOK, testNewsletterWithVariants, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters")
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	// Not a valid combination for the API; this checks every field's key.
	if _, err := api.CreateNewsletter(context.Background(), &customerio.CreateNewsletterRequest{
		Name:                "Launch",
		Type:                "email",
		RecipientFileURL:    "https://files.example.com/a.csv",
		SendNow:             true,
		ScheduledAt:         1719849600,
		ExpiresAfter:        intPtr(0),
		SubscriptionTopicID: 5,
		TagIDs:              []int{1, 2},
		Deduped:             boolPtr(false),
		RateLimitEmailRate:  500,
		RateLimitTimePeriod: 60,
		RateLimitSpread:     boolPtr(true),
		Subject:             "Hi",
		PreheaderText:       "Pre",
		Body:                "<p>Hi</p>",
		BodyPlain:           "Hi",
		LayoutID:            3,
		From:                "Team <team@example.com>",
		FromID:              7,
		BodyJSON:            "{}",
		RequestMethod:       "POST",
		URL:                 "https://hooks.example.com",
		WebOrigin:           "https://shop.example.com",
	}); err != nil {
		t.Fatal(err)
	}
}

func TestCreateNewsletterNameOnly(t *testing.T) {
	// Fields left at their zero value are not sent.
	api, srv := importServer(t, http.StatusOK, testNewsletterWithVariants, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters")
		expectJSONBody(t, req, body, `{"name":"Draft"}`)
	})
	defer srv.Close()

	if _, err := api.CreateNewsletter(context.Background(), &customerio.CreateNewsletterRequest{Name: "Draft"}); err != nil {
		t.Fatal(err)
	}
}

func TestCreateNewsletterError(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusUnprocessableEntity} {
		api, srv := importServer(t, status, `{"errors":[{"detail":"invalid filter","status":"x"}]}`, nil)
		n, err := api.CreateNewsletter(context.Background(), &customerio.CreateNewsletterRequest{Name: "Draft"})
		checkStatusError(t, err, status)
		if n != nil {
			t.Errorf("%d: expected nil newsletter, got %#v", status, n)
		}
		srv.Close()
	}
}

func TestDeleteNewsletter(t *testing.T) {
	api, srv := importServer(t, http.StatusNoContent, ``, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "DELETE", "/v1/newsletters/128275")
		expectNoBody(t, req, body)
	})
	defer srv.Close()

	if err := api.DeleteNewsletter(context.Background(), 128275); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteNewsletterError(t *testing.T) {
	api, srv := importServer(t, http.StatusNotFound, `{"errors":[{"detail":"newsletter id=1 not found","status":"404"}]}`, nil)
	defer srv.Close()

	err := api.DeleteNewsletter(context.Background(), 1)
	checkStatusError(t, err, http.StatusNotFound)
}

func TestSendNewsletter(t *testing.T) {
	want := `{"expires_after":21600,"rate_limit_email_rate":1000,"rate_limit_time_period":3600,"rate_limit_spread":false}`
	api, srv := importServer(t, http.StatusOK, testNewsletterWithVariants, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters/128275/send")
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	n, err := api.SendNewsletter(context.Background(), 128275, &customerio.SendNewsletterRequest{
		ExpiresAfter:        intPtr(21600),
		RateLimitEmailRate:  1000,
		RateLimitTimePeriod: 3600,
		RateLimitSpread:     boolPtr(false),
	})
	if err != nil {
		t.Fatal(err)
	}
	checkNewsletterWithVariants(t, n)
}

func TestSendNewsletterNoSettings(t *testing.T) {
	// A nil request and an empty one both send {}.
	for _, req := range []*customerio.SendNewsletterRequest{nil, {}} {
		api, srv := importServer(t, http.StatusOK, testNewsletterWithVariants, func(r *http.Request, body []byte) {
			expectSegmentWrite(t, r, "POST", "/v1/newsletters/128275/send")
			expectJSONBody(t, r, body, `{}`)
		})
		if _, err := api.SendNewsletter(context.Background(), 128275, req); err != nil {
			t.Fatal(err)
		}
		srv.Close()
	}
}

func TestSendNewsletterError(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusNotFound, http.StatusUnprocessableEntity} {
		api, srv := importServer(t, status, `{"errors":[{"detail":"newsletter has already been sent","status":"x"}]}`, nil)
		n, err := api.SendNewsletter(context.Background(), 128275, nil)
		checkStatusError(t, err, status)
		if n != nil {
			t.Errorf("%d: expected nil newsletter, got %#v", status, n)
		}
		srv.Close()
	}
}

func TestScheduleNewsletter(t *testing.T) {
	want := `{"scheduled_at":1719849600,"timezone":"America/New_York","tz_match_enabled":true,"expires_after":0,` +
		`"rate_limit_email_rate":500,"rate_limit_time_period":60,"rate_limit_spread":true}`
	api, srv := importServer(t, http.StatusOK, testScheduledNewsletter, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters/128275/schedule")
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	n, err := api.ScheduleNewsletter(context.Background(), 128275, &customerio.ScheduleNewsletterRequest{
		ScheduledAt:         1719849600,
		Timezone:            "America/New_York",
		TZMatchEnabled:      true,
		ExpiresAfter:        intPtr(0),
		RateLimitEmailRate:  500,
		RateLimitTimePeriod: 60,
		RateLimitSpread:     boolPtr(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	if n.SendState != "scheduled" || n.ScheduledAt == nil || *n.ScheduledAt != 1719849600 || n.Timezone != "America/New_York" {
		t.Errorf("unexpected newsletter: %#v", n)
	}
}

func TestScheduleNewsletterMinimal(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, testScheduledNewsletter, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters/128275/schedule")
		expectJSONBody(t, req, body, `{"scheduled_at":1719849600,"timezone":"Europe/Paris"}`)
	})
	defer srv.Close()

	if _, err := api.ScheduleNewsletter(context.Background(), 128275, &customerio.ScheduleNewsletterRequest{
		ScheduledAt: 1719849600,
		Timezone:    "Europe/Paris",
	}); err != nil {
		t.Fatal(err)
	}
}

func TestScheduleNewsletterDeschedule(t *testing.T) {
	// ScheduledAt 0 is always sent, and needs no Timezone.
	api, srv := importServer(t, http.StatusOK, testNewsletterWithVariants, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters/128275/schedule")
		expectJSONBody(t, req, body, `{"scheduled_at":0}`)
	})
	defer srv.Close()

	n, err := api.ScheduleNewsletter(context.Background(), 128275, &customerio.ScheduleNewsletterRequest{})
	if err != nil {
		t.Fatal(err)
	}
	checkNewsletterWithVariants(t, n)
}

func TestScheduleNewsletterError(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusNotFound, http.StatusUnprocessableEntity} {
		api, srv := importServer(t, status, `{"errors":[{"detail":"newsletter is not currently scheduled","status":"x"}]}`, nil)
		n, err := api.ScheduleNewsletter(context.Background(), 128275, &customerio.ScheduleNewsletterRequest{})
		checkStatusError(t, err, status)
		if n != nil {
			t.Errorf("%d: expected nil newsletter, got %#v", status, n)
		}
		srv.Close()
	}
}
