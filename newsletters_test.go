package customerio_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testNewsletterContent = `{"id":45,"newsletter_id":128275,"deduplicate_id":"45:1481653919","name":"Variant A","layout":"<html>{{ content }}</html>","body":"<p>hi</p>","type":"email","language":"","recipient":"{{customer.email}}","from":"from@example.com","from_id":1,"reply_to":"reply@example.com","reply_to_id":null,"preprocessor":"premailer","subject":"Weekly update","cc":"cc@example.com","bcc":"","fake_bcc":true,"preheader_text":"Hi","body_amp":"<amp>","headers":"[]"}`

func checkNewsletterContent(t *testing.T, c *customerio.NewsletterContent) {
	t.Helper()
	if c == nil {
		t.Fatal("expected content")
	}
	want := customerio.NewsletterContent{
		ID:            45,
		NewsletterID:  128275,
		DeduplicateID: "45:1481653919",
		Name:          "Variant A",
		Layout:        "<html>{{ content }}</html>",
		Body:          "<p>hi</p>",
		Type:          "email",
		Recipient:     "{{customer.email}}",
		From:          "from@example.com",
		FromID:        intPtr(1),
		ReplyTo:       "reply@example.com",
		Preprocessor:  "premailer",
		Subject:       "Weekly update",
		CC:            "cc@example.com",
		FakeBCC:       true,
		PreheaderText: "Hi",
		BodyAMP:       "<amp>",
		Headers:       "[]",
	}
	if !reflect.DeepEqual(*c, want) {
		t.Errorf("want %#v got %#v", want, *c)
	}
}

func int64Ptr(i int64) *int64 { return &i }

func TestNewsletterCallsRejectInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	_, err := api.GetNewsletter(ctx, 0)
	checkParamError(t, err, "newsletterID")
	_, err = api.GetNewsletterContents(ctx, -1)
	checkParamError(t, err, "newsletterID")
	_, err = api.GetNewsletterContent(ctx, 0, 45)
	checkParamError(t, err, "newsletterID")
	_, err = api.GetNewsletterContent(ctx, 128275, 0)
	checkParamError(t, err, "contentID")
	_, err = api.GetNewsletterLanguage(ctx, 0, "fr")
	checkParamError(t, err, "newsletterID")
	_, err = api.GetNewsletterMessages(ctx, -2, customerio.NewsletterMessagesOptions{})
	checkParamError(t, err, "newsletterID")
}

func TestListNewsletters(t *testing.T) {
	response := `{"newsletters":[` +
		`{"id":128275,"deduplicate_id":"128275:1481653929","name":"Weekly Product Update","type":"email","content_ids":[45,46],"created":1481653919,"updated":1481653929,"sent_at":1481653929,"send_state":"sent","scheduled_at":null,"tags":["Product Updates"],"recipient_segment_ids":[42,99],"subscription_topic_id":5,"expires_after":86400},` +
		`{"id":128276,"deduplicate_id":"128276:1481653930","name":"Launch","type":"push","content_ids":[47],"created":1481653920,"updated":1481653930,"sent_at":null,"send_state":"scheduled","scheduled_at":1719849600,"timezone":"America/New_York","tz_match_enabled":true,"tags":[]},` +
		`{"id":128277,"name":"Imported","type":"email","content_ids":[],"sent_at":null,"send_state":"drafted","scheduled_at":null,"tags":null,"recipient_file_status":"error","recipient_file_error":"bad file"}` +
		`],"next":"MTI4Mjc3"}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters", url.Values{"start": {"MTI4Mjc0"}, "limit": {"3"}, "sort": {"desc"}})
	})
	defer srv.Close()

	page, err := api.ListNewsletters(context.Background(), customerio.ListNewslettersOptions{Start: "MTI4Mjc0", Limit: 3, Sort: "desc"})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.NewsletterPage{
		Newsletters: []customerio.Newsletter{{
			ID:                  128275,
			DeduplicateID:       "128275:1481653929",
			Name:                "Weekly Product Update",
			Type:                "email",
			ContentIDs:          []int{45, 46},
			Created:             1481653919,
			Updated:             1481653929,
			SentAt:              int64Ptr(1481653929),
			SendState:           "sent",
			Tags:                []string{"Product Updates"},
			RecipientSegmentIDs: []int{42, 99},
			SubscriptionTopicID: 5,
			ExpiresAfter:        86400,
		}, {
			ID:             128276,
			DeduplicateID:  "128276:1481653930",
			Name:           "Launch",
			Type:           "push",
			ContentIDs:     []int{47},
			Created:        1481653920,
			Updated:        1481653930,
			SendState:      "scheduled",
			ScheduledAt:    int64Ptr(1719849600),
			Timezone:       "America/New_York",
			TZMatchEnabled: true,
			Tags:           []string{},
		}, {
			ID:                  128277,
			Name:                "Imported",
			Type:                "email",
			ContentIDs:          []int{},
			SendState:           "drafted",
			RecipientFileStatus: "error",
			RecipientFileError:  "bad file",
		}},
		Next: "MTI4Mjc3",
	}
	if !reflect.DeepEqual(page, want) {
		t.Errorf("want %#v got %#v", want, page)
	}
}

func TestListNewslettersDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"newsletters":[],"next":""}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters", nil)
	})
	defer srv.Close()

	page, err := api.ListNewsletters(context.Background(), customerio.ListNewslettersOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Newsletters) != 0 || page.Next != "" {
		t.Errorf("expected an empty last page, got %#v", page)
	}
}

func TestListNewslettersError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusUnauthorized, `{"meta":{"error":"unauthorized"}}`, nil)
	defer srv.Close()

	page, err := api.ListNewsletters(context.Background(), customerio.ListNewslettersOptions{})
	checkStatusError(t, err, http.StatusUnauthorized)
	if page != nil {
		t.Errorf("expected nil page, got %#v", page)
	}
}

func TestGetNewsletter(t *testing.T) {
	response := `{"newsletter":{"id":128275,"name":"Weekly Product Update","type":"email","content_ids":[45],"send_state":"sent","sent_at":1481653929,"scheduled_at":null}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/128275", nil)
	})
	defer srv.Close()

	n, err := api.GetNewsletter(context.Background(), 128275)
	if err != nil {
		t.Fatal(err)
	}
	if n.ID != 128275 || n.Name != "Weekly Product Update" || n.SendState != "sent" || !reflect.DeepEqual(n.ContentIDs, []int{45}) {
		t.Errorf("unexpected newsletter: %#v", n)
	}
	if n.SentAt == nil || *n.SentAt != 1481653929 || n.ScheduledAt != nil {
		t.Errorf("unexpected sent_at/scheduled_at: %v %v", n.SentAt, n.ScheduledAt)
	}
}

func TestGetNewsletterNotFound(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"not found","status":"404"}]}`, nil)
	defer srv.Close()

	n, err := api.GetNewsletter(context.Background(), 128275)
	checkStatusError(t, err, http.StatusNotFound)
	if n != nil {
		t.Errorf("expected nil newsletter, got %#v", n)
	}
}

func TestGetNewsletterContents(t *testing.T) {
	response := `{"contents":[` + testNewsletterContent + `,{"id":46,"newsletter_id":128275,"type":"email","language":"fr","subject":"Mise à jour"}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/128275/contents", nil)
	})
	defer srv.Close()

	contents, err := api.GetNewsletterContents(context.Background(), 128275)
	if err != nil {
		t.Fatal(err)
	}
	if len(contents) != 2 {
		t.Fatalf("expected 2 contents, got %#v", contents)
	}
	checkNewsletterContent(t, &contents[0])
	if contents[1].ID != 46 || contents[1].Language != "fr" || contents[1].Subject != "Mise à jour" {
		t.Errorf("unexpected content: %#v", contents[1])
	}
}

func TestGetNewsletterContentsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"not found","status":"404"}]}`, nil)
	defer srv.Close()

	contents, err := api.GetNewsletterContents(context.Background(), 128275)
	checkStatusError(t, err, http.StatusNotFound)
	if contents != nil {
		t.Errorf("expected nil contents, got %#v", contents)
	}
}

func TestNewsletterContentTypeFields(t *testing.T) {
	var got customerio.NewsletterContent
	sms := `{"id":47,"newsletter_id":128276,"type":"twilio","recipient":"{{customer.phone}}","from":"+15555550100","from_id":3,"image_url":"https://example.com/a.png"}`
	if err := json.Unmarshal([]byte(sms), &got); err != nil {
		t.Fatal(err)
	}
	want := customerio.NewsletterContent{ID: 47, NewsletterID: 128276, Type: "twilio", Recipient: "{{customer.phone}}", From: "+15555550100", FromID: intPtr(3), ImageURL: "https://example.com/a.png"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("want %#v got %#v", want, got)
	}
}

func TestGetNewsletterContent(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"content":`+testNewsletterContent+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/128275/contents/45", nil)
	})
	defer srv.Close()

	content, err := api.GetNewsletterContent(context.Background(), 128275, 45)
	if err != nil {
		t.Fatal(err)
	}
	checkNewsletterContent(t, content)
}

func TestGetNewsletterContentError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"not found","status":"404"}]}`, nil)
	defer srv.Close()

	content, err := api.GetNewsletterContent(context.Background(), 128275, 45)
	checkStatusError(t, err, http.StatusNotFound)
	if content != nil {
		t.Errorf("expected nil content, got %#v", content)
	}
}

func TestGetNewsletterLanguage(t *testing.T) {
	response := `{"content":{"id":46,"newsletter_id":128275,"type":"email","language":"pt/BR","subject":"Oi"}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/128275/language/pt%2FBR", nil)
	})
	defer srv.Close()

	content, err := api.GetNewsletterLanguage(context.Background(), 128275, "pt/BR")
	if err != nil {
		t.Fatal(err)
	}
	if content.ID != 46 || content.NewsletterID != 128275 || content.Language != "pt/BR" || content.Subject != "Oi" {
		t.Errorf("unexpected content: %#v", content)
	}
}

func TestGetNewsletterLanguageDefault(t *testing.T) {
	// An empty language reads the default variant through the trailing-slash
	// path.
	api, srv := broadcastReadServer(t, http.StatusOK, `{"content":`+testNewsletterContent+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/128275/language/", nil)
	})
	defer srv.Close()

	content, err := api.GetNewsletterLanguage(context.Background(), 128275, "")
	if err != nil {
		t.Fatal(err)
	}
	checkNewsletterContent(t, content)
}

func TestGetNewsletterLanguageError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusBadRequest, `{"errors":[{"detail":"no variant","status":"400"}]}`, nil)
	defer srv.Close()

	content, err := api.GetNewsletterLanguage(context.Background(), 128275, "fr")
	checkStatusError(t, err, http.StatusBadRequest)
	if content != nil {
		t.Errorf("expected nil content, got %#v", content)
	}
}

func TestGetNewsletterMessages(t *testing.T) {
	response := `{"messages":[{"id":"dgOq6QWq6QUDAAF2","customer_id":"42","recipient":"person@example.com","metrics":{"delivered":1609957872,"sent":1609957832},"created":1609957805,"newsletter_id":72,"content_id":178,"type":"in_app","tracked_responses":{"how-satisfied":{"id":1,"ts":1715769560}}}],"next":"MDox"}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/72/messages", url.Values{
			"start":                 {"MDow"},
			"limit":                 {"10"},
			"metric":                {"delivered"},
			"start_ts":              {"1609900000"},
			"end_ts":                {"1609999999"},
			"get_tracked_responses": {"true"},
		})
	})
	defer srv.Close()

	page, err := api.GetNewsletterMessages(context.Background(), 72, customerio.NewsletterMessagesOptions{
		Start:               "MDow",
		Limit:               10,
		Metric:              "delivered",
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
	if m.ID != "dgOq6QWq6QUDAAF2" || m.NewsletterID == nil || *m.NewsletterID != 72 || m.ContentID == nil || *m.ContentID != 178 {
		t.Errorf("unexpected delivery: %#v", m)
	}
	if m.TrackedResponses["how-satisfied"].ID != 1 {
		t.Errorf("unexpected tracked responses: %#v", m.TrackedResponses)
	}
}

func TestGetNewsletterMessagesDefaults(t *testing.T) {
	// Unset options, a false boolean included, are not sent.
	api, srv := broadcastReadServer(t, http.StatusOK, `{"messages":[],"next":""}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/72/messages", nil)
	})
	defer srv.Close()

	page, err := api.GetNewsletterMessages(context.Background(), 72, customerio.NewsletterMessagesOptions{GetTrackedResponses: false})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Messages) != 0 || page.Next != "" {
		t.Errorf("expected an empty last page, got %#v", page)
	}
}

func TestGetNewsletterMessagesError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusTooManyRequests, `{"meta":{"error":"rate limited"}}`, nil)
	defer srv.Close()

	page, err := api.GetNewsletterMessages(context.Background(), 72, customerio.NewsletterMessagesOptions{})
	checkStatusError(t, err, http.StatusTooManyRequests)
	if page != nil {
		t.Errorf("expected nil page, got %#v", page)
	}
}
