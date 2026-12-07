package customerio_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testExport = `{"id":110,"user_id":3,"user_email":"person@example.com","total":1234,"deduplicate_id":"110:1530296738","type":"customers","failed":false,"status":"done","description":"Customers in segment 4","downloads":2,"created_at":1530296738,"updated_at":1530296740}`

const testPendingExport = `{"id":111,"user_id":3,"user_email":"person@example.com","total":0,"deduplicate_id":"111:1530296742","type":"deliveries","failed":false,"status":"pending","description":"Full deliveries export (created via the api)","downloads":0,"created_at":1530296742,"updated_at":1530296742}`

func checkExport(t *testing.T, e *customerio.Export) {
	t.Helper()
	if e == nil {
		t.Fatal("expected export")
	}
	want := customerio.Export{
		ID:            110,
		UserID:        3,
		UserEmail:     "person@example.com",
		Total:         1234,
		DeduplicateID: "110:1530296738",
		Type:          "customers",
		Failed:        false,
		Status:        "done",
		Description:   "Customers in segment 4",
		Downloads:     2,
		CreatedAt:     1530296738,
		UpdatedAt:     1530296740,
	}
	if *e != want {
		t.Errorf("unexpected export: %#v", e)
	}
}

func checkPendingExport(t *testing.T, e *customerio.Export) {
	t.Helper()
	if e == nil {
		t.Fatal("expected export")
	}
	if e.ID != 111 || e.Type != "deliveries" || e.Status != "pending" || e.Total != 0 || e.Downloads != 0 {
		t.Errorf("unexpected export: %#v", e)
	}
}

func checkStatusError(t *testing.T, err error, status int) {
	t.Helper()
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != status {
		t.Errorf("expected status %d, got %d", status, cioErr.StatusCode())
	}
}

func TestExportReadsRejectInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	for _, id := range []int{0, -1} {
		_, err := api.GetExport(ctx, id)
		checkParamError(t, err, "exportID")
		_, err = api.DownloadExport(ctx, id)
		checkParamError(t, err, "exportID")
	}
}

func TestExportWritesRejectInvalidParams(t *testing.T) {
	api, srv := importServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	_, err := api.CreateCustomersExport(ctx, nil)
	checkParamError(t, err, "req")
	_, err = api.CreateCustomersExport(ctx, &customerio.CreateCustomersExportRequest{Attributes: []string{"plan"}})
	checkParamError(t, err, "Filters")
	_, err = api.CreateCustomersExport(ctx, &customerio.CreateCustomersExportRequest{Filters: map[string]any{}})
	checkParamError(t, err, "Filters")
}

func TestListExports(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"exports":[`+testExport+`,`+testPendingExport+`]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/exports", nil)
	})
	defer srv.Close()

	exports, err := api.ListExports(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(exports) != 2 {
		t.Fatalf("expected 2 exports, got %d", len(exports))
	}
	checkExport(t, &exports[0])
	checkPendingExport(t, &exports[1])
}

func TestListExportsEmpty(t *testing.T) {
	// The API answers null when the workspace has no exports.
	api, srv := broadcastReadServer(t, http.StatusOK, `{"exports":null}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/exports", nil)
	})
	defer srv.Close()

	exports, err := api.ListExports(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if exports != nil {
		t.Errorf("expected nil, got %#v", exports)
	}
}

func TestListExportsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusUnauthorized, `{"meta":{"error":"unauthorized"}}`, nil)
	defer srv.Close()

	exports, err := api.ListExports(context.Background())
	if exports != nil {
		t.Errorf("expected no exports, got %#v", exports)
	}
	checkStatusError(t, err, http.StatusUnauthorized)
}

func TestGetExport(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"export":`+testExport+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/exports/110", nil)
	})
	defer srv.Close()

	export, err := api.GetExport(context.Background(), 110)
	if err != nil {
		t.Fatal(err)
	}
	checkExport(t, export)
}

func TestGetExportError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"meta":{"error":"export id=9 not found"}}`, nil)
	defer srv.Close()

	export, err := api.GetExport(context.Background(), 9)
	if export != nil {
		t.Errorf("expected no export, got %#v", export)
	}
	checkStatusError(t, err, http.StatusNotFound)
}

func TestDownloadExport(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"url":"https://example.com/exports/110.csv?signature=abc"}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/exports/110/download", nil)
	})
	defer srv.Close()

	download, err := api.DownloadExport(context.Background(), 110)
	if err != nil {
		t.Fatal(err)
	}
	if download == nil || download.URL != "https://example.com/exports/110.csv?signature=abc" {
		t.Errorf("unexpected download: %#v", download)
	}
}

func TestDownloadExportErrors(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusGone} {
		api, srv := broadcastReadServer(t, status, `{"meta":{"error":"export"}}`, nil)

		download, err := api.DownloadExport(context.Background(), 110)
		if download != nil {
			t.Errorf("expected no download, got %#v", download)
		}
		checkStatusError(t, err, status)
		srv.Close()
	}
}

func TestCreateCustomersExport(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"export":`+testExport+`}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/exports/customers")
		if got := req.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("expected Content-Type application/json, got %q", got)
		}
		want := `{"filters":{"and":[{"segment":{"id":4}},{"attribute":{"field":"plan","operator":"eq","value":"pro"}}]},"attributes":["plan","email"]}`
		if string(body) != want {
			t.Errorf("unexpected body %s", body)
		}
	})
	defer srv.Close()

	export, err := api.CreateCustomersExport(context.Background(), &customerio.CreateCustomersExportRequest{
		Filters: map[string]any{
			"and": []any{
				map[string]any{"segment": map[string]any{"id": 4}},
				map[string]any{"attribute": map[string]any{"field": "plan", "operator": "eq", "value": "pro"}},
			},
		},
		Attributes: []string{"plan", "email"},
	})
	if err != nil {
		t.Fatal(err)
	}
	checkExport(t, export)
}

func TestCreateCustomersExportWithoutAttributes(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"export":`+testExport+`}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/exports/customers")
		// Nil Attributes are left out.
		want := `{"filters":{"segment":{"id":4}}}`
		if string(body) != want {
			t.Errorf("unexpected body %s", body)
		}
	})
	defer srv.Close()

	_, err := api.CreateCustomersExport(context.Background(), &customerio.CreateCustomersExportRequest{
		Filters: map[string]any{"segment": map[string]any{"id": 4}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreateCustomersExportError(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"meta":{"error":"filters is invalid"}}`, nil)
	defer srv.Close()

	export, err := api.CreateCustomersExport(context.Background(), &customerio.CreateCustomersExportRequest{
		Filters: map[string]any{"segment": map[string]any{"id": 4}},
	})
	if export != nil {
		t.Errorf("expected no export, got %#v", export)
	}
	checkStatusError(t, err, http.StatusBadRequest)
}

func TestCreateDeliveriesExport(t *testing.T) {
	cases := []struct {
		name string
		req  *customerio.CreateDeliveriesExportRequest
		want string
	}{
		{
			name: "one id",
			req:  &customerio.CreateDeliveriesExportRequest{NewsletterID: 999},
			want: `{"newsletter_id":999}`,
		},
		{
			name: "every field",
			req: &customerio.CreateDeliveriesExportRequest{
				NewsletterID:           999,
				CampaignID:             46,
				ActionID:               77,
				TemplateID:             12,
				TransactionalMessageID: 22,
				Start:                  1517529600,
				End:                    1517702400,
				Attributes:             []string{"plan"},
				Metric:                 "opened",
				Drafts:                 true,
			},
			want: `{"newsletter_id":999,"campaign_id":46,"action_id":77,"template_id":12,"transactional_message_id":22,"start":1517529600,"end":1517702400,"attributes":["plan"],"metric":"opened","drafts":true}`,
		},
		{
			name: "no fields",
			req:  &customerio.CreateDeliveriesExportRequest{},
			want: `{}`,
		},
		{
			name: "nil request",
			req:  nil,
			want: `{}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api, srv := importServer(t, http.StatusOK, `{"export":`+testPendingExport+`}`, func(req *http.Request, body []byte) {
				expectSegmentWrite(t, req, "POST", "/v1/exports/deliveries")
				if got := req.Header.Get("Content-Type"); got != "application/json" {
					t.Errorf("expected Content-Type application/json, got %q", got)
				}
				if string(body) != tc.want {
					t.Errorf("unexpected body %s", body)
				}
			})
			defer srv.Close()

			export, err := api.CreateDeliveriesExport(context.Background(), tc.req)
			if err != nil {
				t.Fatal(err)
			}
			checkPendingExport(t, export)
		})
	}
}

func TestCreateDeliveriesExportError(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"meta":{"error":"maximum timespan is 1 year"}}`, nil)
	defer srv.Close()

	export, err := api.CreateDeliveriesExport(context.Background(), &customerio.CreateDeliveriesExportRequest{Start: 1, End: 1600000000})
	if export != nil {
		t.Errorf("expected no export, got %#v", export)
	}
	checkStatusError(t, err, http.StatusBadRequest)
}
