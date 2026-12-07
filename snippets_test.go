package customerio_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testSnippet = `{"name":"footer","value":"<p>Thanks for reading, {{ customer.first_name }}</p>","updated_at":1582500000}`

func checkTestSnippet(t *testing.T, s *customerio.Snippet) {
	t.Helper()
	if s == nil {
		t.Fatal("expected a snippet")
	}
	want := customerio.Snippet{Name: "footer", Value: "<p>Thanks for reading, {{ customer.first_name }}</p>", UpdatedAt: 1582500000}
	if *s != want {
		t.Errorf("unexpected snippet: %#v", s)
	}
}

func TestSnippetsRejectInvalidParams(t *testing.T) {
	api, srv := importServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	writes := map[string]func(context.Context, *customerio.SnippetRequest) (*customerio.Snippet, error){
		"CreateSnippet": api.CreateSnippet,
		"UpdateSnippet": api.UpdateSnippet,
	}
	for name, write := range writes {
		t.Run(name, func(t *testing.T) {
			snippet, err := write(ctx, nil)
			checkParamError(t, err, "req")
			if snippet != nil {
				t.Errorf("expected no snippet, got %#v", snippet)
			}
			for _, blank := range []string{"", "  \n"} {
				_, err = write(ctx, &customerio.SnippetRequest{Name: blank, Value: "value"})
				checkParamError(t, err, "Name")
				_, err = write(ctx, &customerio.SnippetRequest{Name: "footer", Value: blank})
				checkParamError(t, err, "Value")
			}
		})
	}
	for _, blank := range []string{"", " "} {
		checkParamError(t, api.DeleteSnippet(ctx, blank), "name")
	}
}

func TestListSnippets(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"snippets":[`+testSnippet+`,{"name":"address","value":"1234 Fake St","updated_at":1582600000}]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/snippets", nil)
	})
	defer srv.Close()

	snippets, err := api.ListSnippets(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(snippets) != 2 {
		t.Fatalf("expected 2 snippets, got %d", len(snippets))
	}
	checkTestSnippet(t, &snippets[0])
	if snippets[1].Name != "address" || snippets[1].Value != "1234 Fake St" || snippets[1].UpdatedAt != 1582600000 {
		t.Errorf("unexpected snippet: %#v", snippets[1])
	}
}

func TestListSnippetsEmpty(t *testing.T) {
	for _, response := range []string{`{"snippets":[]}`, `{"snippets":null}`, `{}`} {
		t.Run(response, func(t *testing.T) {
			api, srv := broadcastReadServer(t, http.StatusOK, response, nil)
			defer srv.Close()

			snippets, err := api.ListSnippets(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if len(snippets) != 0 {
				t.Errorf("expected no snippets, got %#v", snippets)
			}
		})
	}
}

func TestListSnippetsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusUnauthorized, `{"meta":{"error":"unauthorized"}}`, nil)
	defer srv.Close()

	snippets, err := api.ListSnippets(context.Background())
	if snippets != nil {
		t.Errorf("expected no snippets, got %#v", snippets)
	}
	checkStatusError(t, err, http.StatusUnauthorized)
}

func TestSnippetWrites(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		method string
		write  func(*customerio.APIClient) (*customerio.Snippet, error)
	}{
		{"POST", func(api *customerio.APIClient) (*customerio.Snippet, error) {
			return api.CreateSnippet(ctx, &customerio.SnippetRequest{Name: "footer", Value: "<p>Thanks for reading, {{ customer.first_name }}</p>"})
		}},
		{"PUT", func(api *customerio.APIClient) (*customerio.Snippet, error) {
			return api.UpdateSnippet(ctx, &customerio.SnippetRequest{Name: "footer", Value: "<p>Thanks for reading, {{ customer.first_name }}</p>"})
		}},
	}
	for _, c := range cases {
		t.Run(c.method, func(t *testing.T) {
			api, srv := importServer(t, http.StatusOK, `{"snippet":`+testSnippet+`}`, func(req *http.Request, body []byte) {
				expectSegmentWrite(t, req, c.method, "/v1/snippets")
				if got := req.Header.Get("Content-Type"); got != "application/json" {
					t.Errorf("expected Content-Type application/json, got %q", got)
				}
				// name and value at the top level, no envelope.
				want := `{"name":"footer","value":"\u003cp\u003eThanks for reading, {{ customer.first_name }}\u003c/p\u003e"}`
				if string(body) != want {
					t.Errorf("unexpected body %s", body)
				}
			})
			defer srv.Close()

			snippet, err := c.write(api)
			if err != nil {
				t.Fatal(err)
			}
			checkTestSnippet(t, snippet)
		})
	}
}

func TestSnippetWritesError(t *testing.T) {
	ctx := context.Background()
	refusal := `{"errors":[{"detail":"A snippet with that name already exists","source":{"pointer":"/name"},"status":"422"}]}`

	api, srv := importServer(t, http.StatusUnprocessableEntity, refusal, nil)
	defer srv.Close()
	snippet, err := api.CreateSnippet(ctx, &customerio.SnippetRequest{Name: "footer", Value: "value"})
	if snippet != nil {
		t.Errorf("expected no snippet, got %#v", snippet)
	}
	checkStatusError(t, err, http.StatusUnprocessableEntity)

	api, srv = importServer(t, http.StatusBadRequest, `malformed request`, nil)
	defer srv.Close()
	snippet, err = api.UpdateSnippet(ctx, &customerio.SnippetRequest{Name: "footer", Value: "value"})
	if snippet != nil {
		t.Errorf("expected no snippet, got %#v", snippet)
	}
	checkStatusError(t, err, http.StatusBadRequest)
}

func TestDeleteSnippet(t *testing.T) {
	cases := map[string]string{
		"footer":            "/v1/snippets/footer",
		"email footer":      "/v1/snippets/email%20footer",
		"footers/marketing": "/v1/snippets/footers%2Fmarketing",
	}
	for name, path := range cases {
		t.Run(name, func(t *testing.T) {
			api, srv := importServer(t, http.StatusNoContent, "", func(req *http.Request, body []byte) {
				expectSegmentWrite(t, req, "DELETE", path)
				if len(body) != 0 {
					t.Errorf("expected empty body, got %q", string(body))
				}
			})
			defer srv.Close()

			if err := api.DeleteSnippet(context.Background(), name); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDeleteSnippetError(t *testing.T) {
	answers := map[int]string{
		http.StatusBadRequest: `{"errors":[{"detail":"unable to delete snippet in use","status":"400"}]}`,
		http.StatusNotFound:   `{"errors":[{"detail":"not found","status":"404"}]}`,
	}
	for status, body := range answers {
		api, srv := importServer(t, status, body, nil)
		checkStatusError(t, api.DeleteSnippet(context.Background(), "footer"), status)
		srv.Close()
	}
}
