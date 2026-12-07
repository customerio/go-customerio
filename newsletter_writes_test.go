package customerio_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testNewsletterWithVariants = `{"newsletter":{"id":128275,"name":"Weekly Product Update","type":"email","content_ids":[45,46],"send_state":"drafted","sent_at":null,"scheduled_at":null}}`

func strPtr(s string) *string { return &s }

// checkNewsletterWithVariants checks the one-time send decoded from
// testNewsletterWithVariants.
func checkNewsletterWithVariants(t *testing.T, n *customerio.Newsletter) {
	t.Helper()
	if n == nil {
		t.Fatal("expected a newsletter")
	}
	if n.ID != 128275 || n.SendState != "drafted" || !reflect.DeepEqual(n.ContentIDs, []int{45, 46}) || n.SentAt != nil {
		t.Errorf("unexpected newsletter: %#v", n)
	}
}

// expectNoBody checks that a request carries no body and no JSON content
// type.
func expectNoBody(t *testing.T, req *http.Request, body []byte) {
	t.Helper()
	if len(body) != 0 {
		t.Errorf("expected no body, got %q", body)
	}
	if got := req.Header.Get("Content-Type"); got != "" {
		t.Errorf("expected no Content-Type, got %q", got)
	}
}

// expectJSONBody checks the content type and the exact bytes of a request
// body. encoding/json escapes <, > and & in strings (\u003c, \u003e, \u0026),
// so want carries them escaped.
func expectJSONBody(t *testing.T, req *http.Request, body []byte, want string) {
	t.Helper()
	if got := req.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", got)
	}
	if string(body) != want {
		t.Errorf("body mismatch:\nwant %s\ngot  %s", want, body)
	}
}

func TestNewsletterWritesRejectInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()
	update := &customerio.UpdateNewsletterContentRequest{}
	create := &customerio.CreateNewsletterLanguageRequest{Language: "fr"}

	_, err := api.GetNewsletterTestGroups(ctx, 0)
	checkParamError(t, err, "newsletterID")
	_, err = api.GetNewsletterTestGroupLanguage(ctx, -1, 0, "fr")
	checkParamError(t, err, "newsletterID")
	_, err = api.GetNewsletterTestGroupLanguage(ctx, 128275, -1, "fr")
	checkParamError(t, err, "testGroupID")

	_, err = api.UpdateNewsletterContent(ctx, 0, 45, update)
	checkParamError(t, err, "newsletterID")
	_, err = api.UpdateNewsletterContent(ctx, 128275, 0, update)
	checkParamError(t, err, "contentID")
	_, err = api.UpdateNewsletterContent(ctx, 128275, 45, nil)
	checkParamError(t, err, "req")

	_, err = api.CreateNewsletterLanguage(ctx, 0, create)
	checkParamError(t, err, "newsletterID")
	_, err = api.CreateNewsletterLanguage(ctx, 128275, nil)
	checkParamError(t, err, "req")
	_, err = api.CreateNewsletterLanguage(ctx, 128275, &customerio.CreateNewsletterLanguageRequest{Subject: strPtr("Bonjour"), Body: strPtr("<p>Salut</p>")})
	checkParamError(t, err, "Language")

	_, err = api.UpdateNewsletterLanguage(ctx, -3, "fr", update)
	checkParamError(t, err, "newsletterID")
	_, err = api.UpdateNewsletterLanguage(ctx, 128275, "fr", nil)
	checkParamError(t, err, "req")

	err = api.DeleteNewsletterLanguage(ctx, 0, "fr")
	checkParamError(t, err, "newsletterID")
	err = api.DeleteNewsletterLanguage(ctx, 128275, "")
	checkParamError(t, err, "language")

	_, err = api.CreateNewsletterTestGroup(ctx, 0)
	checkParamError(t, err, "newsletterID")

	_, err = api.CreateNewsletterTestGroupLanguage(ctx, 0, 1, create)
	checkParamError(t, err, "newsletterID")
	_, err = api.CreateNewsletterTestGroupLanguage(ctx, 128275, -1, create)
	checkParamError(t, err, "testGroupID")
	_, err = api.CreateNewsletterTestGroupLanguage(ctx, 128275, 1, nil)
	checkParamError(t, err, "req")
	_, err = api.CreateNewsletterTestGroupLanguage(ctx, 128275, 1, &customerio.CreateNewsletterLanguageRequest{})
	checkParamError(t, err, "Language")

	_, err = api.UpdateNewsletterTestGroupLanguage(ctx, 0, 1, "fr", update)
	checkParamError(t, err, "newsletterID")
	_, err = api.UpdateNewsletterTestGroupLanguage(ctx, 128275, -2, "fr", update)
	checkParamError(t, err, "testGroupID")
	_, err = api.UpdateNewsletterTestGroupLanguage(ctx, 128275, 1, "fr", nil)
	checkParamError(t, err, "req")

	err = api.DeleteNewsletterTestGroupLanguage(ctx, -1, 1, "fr")
	checkParamError(t, err, "newsletterID")
	err = api.DeleteNewsletterTestGroupLanguage(ctx, 128275, -1, "fr")
	checkParamError(t, err, "testGroupID")
	err = api.DeleteNewsletterTestGroupLanguage(ctx, 128275, 1, "")
	checkParamError(t, err, "language")
}

func TestGetNewsletterTestGroups(t *testing.T) {
	response := `{"test_groups":[` +
		`{"id":0,"name":"A","label":"Variant A","winner":false,"content_ids":[45,46]},` +
		`{"id":2,"name":"B","label":"","winner":true,"content_ids":[47]}` +
		`]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/128275/test_groups", nil)
	})
	defer srv.Close()

	groups, err := api.GetNewsletterTestGroups(context.Background(), 128275)
	if err != nil {
		t.Fatal(err)
	}
	want := []customerio.NewsletterTestGroup{
		{ID: 0, Name: "A", Label: "Variant A", Winner: false, ContentIDs: []int{45, 46}},
		{ID: 2, Name: "B", Winner: true, ContentIDs: []int{47}},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Errorf("want %#v got %#v", want, groups)
	}
}

func TestGetNewsletterTestGroupsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"not found","status":"404"}]}`, nil)
	defer srv.Close()

	groups, err := api.GetNewsletterTestGroups(context.Background(), 128275)
	checkStatusError(t, err, http.StatusNotFound)
	if groups != nil {
		t.Errorf("expected no groups, got %#v", groups)
	}
}

func TestGetNewsletterTestGroupLanguage(t *testing.T) {
	response := `{"content":{"id":48,"newsletter_id":128275,"type":"email","language":"pt/BR","subject":"Oi"}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/128275/test_group/2/language/pt%2FBR", nil)
	})
	defer srv.Close()

	content, err := api.GetNewsletterTestGroupLanguage(context.Background(), 128275, 2, "pt/BR")
	if err != nil {
		t.Fatal(err)
	}
	if content.ID != 48 || content.Language != "pt/BR" || content.Subject != "Oi" {
		t.Errorf("unexpected content: %#v", content)
	}
}

func TestGetNewsletterTestGroupLanguageDefault(t *testing.T) {
	// Test group 0 is valid; an empty language reads the default variant
	// through the trailing-slash path.
	api, srv := broadcastReadServer(t, http.StatusOK, `{"content":`+testNewsletterContent+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/newsletters/128275/test_group/0/language/", nil)
	})
	defer srv.Close()

	content, err := api.GetNewsletterTestGroupLanguage(context.Background(), 128275, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	checkNewsletterContent(t, content)
}

func TestGetNewsletterTestGroupLanguageError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusBadRequest, `{"errors":[{"detail":"no test group","status":"400"}]}`, nil)
	defer srv.Close()

	content, err := api.GetNewsletterTestGroupLanguage(context.Background(), 128275, 9, "fr")
	checkStatusError(t, err, http.StatusBadRequest)
	if content != nil {
		t.Errorf("expected nil content, got %#v", content)
	}
}

func TestUpdateNewsletterContent(t *testing.T) {
	want := `{"body":"\u003cp\u003ehi\u003c/p\u003e","recipient":"{{customer.email}}","subject":"Weekly update","from_id":1,"reply_to_id":3,"preheader_text":"","body_amp":"\u003camp\u003e","body_plain":"hi","image_url":"https://example.com/a.png","headers":[{"name":"X-Tag","value":"weekly"}]}`
	api, srv := importServer(t, http.StatusOK, `{"content":`+testNewsletterContent+`}`, func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/newsletters/128275/contents/45")
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	content, err := api.UpdateNewsletterContent(context.Background(), 128275, 45, &customerio.UpdateNewsletterContentRequest{
		Body:          strPtr("<p>hi</p>"),
		Recipient:     strPtr("{{customer.email}}"),
		Subject:       strPtr("Weekly update"),
		FromID:        intPtr(1),
		ReplyToID:     intPtr(3),
		PreheaderText: strPtr(""),
		BodyAMP:       strPtr("<amp>"),
		BodyPlain:     strPtr("hi"),
		ImageURL:      strPtr("https://example.com/a.png"),
		Headers:       []customerio.BroadcastActionHeader{{Name: "X-Tag", Value: "weekly"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	checkNewsletterContent(t, content)
}

func TestUpdateNewsletterContentPartial(t *testing.T) {
	// Fields left nil and an empty Headers list are not sent.
	api, srv := importServer(t, http.StatusOK, `{"content":`+testNewsletterContent+`}`, func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/newsletters/128275/contents/45")
		expectJSONBody(t, req, body, `{"subject":"Weekly update"}`)
	})
	defer srv.Close()

	if _, err := api.UpdateNewsletterContent(context.Background(), 128275, 45, &customerio.UpdateNewsletterContentRequest{
		Subject: strPtr("Weekly update"),
		Headers: []customerio.BroadcastActionHeader{},
	}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateNewsletterContentEmptyRequest(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"content":`+testNewsletterContent+`}`, func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/newsletters/128275/contents/45")
		expectJSONBody(t, req, body, `{}`)
	})
	defer srv.Close()

	if _, err := api.UpdateNewsletterContent(context.Background(), 128275, 45, &customerio.UpdateNewsletterContentRequest{}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateNewsletterContentError(t *testing.T) {
	cases := []int{http.StatusBadRequest, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity}
	for _, status := range cases {
		api, srv := importServer(t, status, `{"errors":[{"detail":"refused","status":"x"}]}`, nil)
		content, err := api.UpdateNewsletterContent(context.Background(), 128275, 45, &customerio.UpdateNewsletterContentRequest{Subject: strPtr("x")})
		checkStatusError(t, err, status)
		if content != nil {
			t.Errorf("%d: expected nil content, got %#v", status, content)
		}
		srv.Close()
	}
}

func TestCreateNewsletterLanguage(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, testNewsletterWithVariants, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters/128275/language")
		expectJSONBody(t, req, body, `{"language":"fr","subject":"Bonjour","body":"\u003cp\u003eSalut\u003c/p\u003e"}`)
	})
	defer srv.Close()

	n, err := api.CreateNewsletterLanguage(context.Background(), 128275, &customerio.CreateNewsletterLanguageRequest{
		Language: "fr",
		Subject:  strPtr("Bonjour"),
		Body:     strPtr("<p>Salut</p>"),
	})
	if err != nil {
		t.Fatal(err)
	}
	checkNewsletterWithVariants(t, n)
}

func TestCreateNewsletterLanguageAllFields(t *testing.T) {
	want := `{"language":"es","subject":"Hola","body":"\u003cp\u003eHola\u003c/p\u003e","body_json":"{}","body_amp":"\u003camp\u003e","body_plain":"Hola","preheader_text":""}`
	api, srv := importServer(t, http.StatusOK, testNewsletterWithVariants, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters/128275/language")
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	if _, err := api.CreateNewsletterLanguage(context.Background(), 128275, &customerio.CreateNewsletterLanguageRequest{
		Language:      "es",
		Subject:       strPtr("Hola"),
		Body:          strPtr("<p>Hola</p>"),
		BodyJSON:      strPtr("{}"),
		BodyAMP:       strPtr("<amp>"),
		BodyPlain:     strPtr("Hola"),
		PreheaderText: strPtr(""),
	}); err != nil {
		t.Fatal(err)
	}
}

func TestCreateNewsletterLanguageError(t *testing.T) {
	api, srv := importServer(t, http.StatusUnprocessableEntity, `{"errors":[{"detail":"body is required for email","source":{"pointer":"/body"},"status":"422"}]}`, nil)
	defer srv.Close()

	n, err := api.CreateNewsletterLanguage(context.Background(), 128275, &customerio.CreateNewsletterLanguageRequest{Language: "fr", Subject: strPtr("Bonjour")})
	checkStatusError(t, err, http.StatusUnprocessableEntity)
	if n != nil {
		t.Errorf("expected nil newsletter, got %#v", n)
	}
}

func TestUpdateNewsletterLanguage(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"content":{"id":46,"newsletter_id":128275,"type":"email","language":"pt/BR","subject":"Oi"}}`, func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/newsletters/128275/language/pt%2FBR")
		expectJSONBody(t, req, body, `{"subject":"Oi"}`)
	})
	defer srv.Close()

	content, err := api.UpdateNewsletterLanguage(context.Background(), 128275, "pt/BR", &customerio.UpdateNewsletterContentRequest{Subject: strPtr("Oi")})
	if err != nil {
		t.Fatal(err)
	}
	if content.ID != 46 || content.Language != "pt/BR" || content.Subject != "Oi" {
		t.Errorf("unexpected content: %#v", content)
	}
}

func TestUpdateNewsletterLanguageDefault(t *testing.T) {
	// An empty language updates the default variant through the
	// trailing-slash path.
	api, srv := importServer(t, http.StatusOK, `{"content":`+testNewsletterContent+`}`, func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/newsletters/128275/language/")
		expectJSONBody(t, req, body, `{"subject":"Weekly update"}`)
	})
	defer srv.Close()

	content, err := api.UpdateNewsletterLanguage(context.Background(), 128275, "", &customerio.UpdateNewsletterContentRequest{Subject: strPtr("Weekly update")})
	if err != nil {
		t.Fatal(err)
	}
	checkNewsletterContent(t, content)
}

func TestUpdateNewsletterLanguageError(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"errors":[{"detail":"no variant","status":"400"}]}`, nil)
	defer srv.Close()

	content, err := api.UpdateNewsletterLanguage(context.Background(), 128275, "fr", &customerio.UpdateNewsletterContentRequest{})
	checkStatusError(t, err, http.StatusBadRequest)
	if content != nil {
		t.Errorf("expected nil content, got %#v", content)
	}
}

func TestDeleteNewsletterLanguage(t *testing.T) {
	api, srv := importServer(t, http.StatusNoContent, ``, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "DELETE", "/v1/newsletters/128275/language/pt%2FBR")
		expectNoBody(t, req, body)
	})
	defer srv.Close()

	if err := api.DeleteNewsletterLanguage(context.Background(), 128275, "pt/BR"); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteNewsletterLanguageError(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusNotFound} {
		api, srv := importServer(t, status, `{"errors":[{"detail":"refused","status":"x"}]}`, nil)
		err := api.DeleteNewsletterLanguage(context.Background(), 128275, "fr")
		checkStatusError(t, err, status)
		srv.Close()
	}
}

func TestCreateNewsletterTestGroup(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, testNewsletterWithVariants, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters/128275/test_groups")
		expectNoBody(t, req, body)
	})
	defer srv.Close()

	n, err := api.CreateNewsletterTestGroup(context.Background(), 128275)
	if err != nil {
		t.Fatal(err)
	}
	checkNewsletterWithVariants(t, n)
}

func TestCreateNewsletterTestGroupError(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusNotFound, http.StatusConflict} {
		api, srv := importServer(t, status, `{"errors":[{"detail":"refused","status":"x"}]}`, nil)
		n, err := api.CreateNewsletterTestGroup(context.Background(), 128275)
		checkStatusError(t, err, status)
		if n != nil {
			t.Errorf("%d: expected nil newsletter, got %#v", status, n)
		}
		srv.Close()
	}
}

func TestCreateNewsletterTestGroupLanguage(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, testNewsletterWithVariants, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/newsletters/128275/test_group/0/language")
		expectJSONBody(t, req, body, `{"language":"fr","subject":"Bonjour","body":"\u003cp\u003eSalut\u003c/p\u003e"}`)
	})
	defer srv.Close()

	n, err := api.CreateNewsletterTestGroupLanguage(context.Background(), 128275, 0, &customerio.CreateNewsletterLanguageRequest{
		Language: "fr",
		Subject:  strPtr("Bonjour"),
		Body:     strPtr("<p>Salut</p>"),
	})
	if err != nil {
		t.Fatal(err)
	}
	checkNewsletterWithVariants(t, n)
}

func TestCreateNewsletterTestGroupLanguageError(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"errors":[{"detail":"no test group","status":"400"}]}`, nil)
	defer srv.Close()

	n, err := api.CreateNewsletterTestGroupLanguage(context.Background(), 128275, 9, &customerio.CreateNewsletterLanguageRequest{Language: "fr"})
	checkStatusError(t, err, http.StatusBadRequest)
	if n != nil {
		t.Errorf("expected nil newsletter, got %#v", n)
	}
}

func TestUpdateNewsletterTestGroupLanguage(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"content":{"id":48,"newsletter_id":128275,"type":"email","language":"pt/BR","subject":"Oi"}}`, func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/newsletters/128275/test_group/2/language/pt%2FBR")
		expectJSONBody(t, req, body, `{"body":"\u003cp\u003eOi\u003c/p\u003e","subject":"Oi"}`)
	})
	defer srv.Close()

	content, err := api.UpdateNewsletterTestGroupLanguage(context.Background(), 128275, 2, "pt/BR", &customerio.UpdateNewsletterContentRequest{
		Body:    strPtr("<p>Oi</p>"),
		Subject: strPtr("Oi"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if content.ID != 48 || content.Language != "pt/BR" || content.Subject != "Oi" {
		t.Errorf("unexpected content: %#v", content)
	}
}

func TestUpdateNewsletterTestGroupLanguageDefault(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"content":`+testNewsletterContent+`}`, func(req *http.Request, body []byte) {
		expectBroadcastPut(t, req, "/v1/newsletters/128275/test_group/0/language/")
		expectJSONBody(t, req, body, `{}`)
	})
	defer srv.Close()

	content, err := api.UpdateNewsletterTestGroupLanguage(context.Background(), 128275, 0, "", &customerio.UpdateNewsletterContentRequest{})
	if err != nil {
		t.Fatal(err)
	}
	checkNewsletterContent(t, content)
}

func TestUpdateNewsletterTestGroupLanguageError(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"errors":[{"detail":"no variant","status":"400"}]}`, nil)
	defer srv.Close()

	content, err := api.UpdateNewsletterTestGroupLanguage(context.Background(), 128275, 2, "fr", &customerio.UpdateNewsletterContentRequest{})
	checkStatusError(t, err, http.StatusBadRequest)
	if content != nil {
		t.Errorf("expected nil content, got %#v", content)
	}
}

func TestDeleteNewsletterTestGroupLanguage(t *testing.T) {
	api, srv := importServer(t, http.StatusNoContent, ``, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "DELETE", "/v1/newsletters/128275/test_group/0/language/pt%2FBR")
		expectNoBody(t, req, body)
	})
	defer srv.Close()

	if err := api.DeleteNewsletterTestGroupLanguage(context.Background(), 128275, 0, "pt/BR"); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteNewsletterTestGroupLanguageError(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusNotFound} {
		api, srv := importServer(t, status, `{"errors":[{"detail":"refused","status":"x"}]}`, nil)
		err := api.DeleteNewsletterTestGroupLanguage(context.Background(), 128275, 2, "fr")
		checkStatusError(t, err, status)
		srv.Close()
	}
}
