package customerio_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testCreatedSegment = `{"id":9,"deduplicate_id":"9:1609958000","name":"VIP","description":"Hand-picked people","state":"finished","progress":null,"type":"manual","tags":null,"created_at":1609958000,"updated_at":1609958000}`

func TestSegmentWritesRejectInvalidParams(t *testing.T) {
	api, srv := importServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	_, err := api.CreateSegment(ctx, nil)
	checkParamError(t, err, "req")
	_, err = api.CreateSegment(ctx, &customerio.CreateSegmentRequest{Description: "no name"})
	checkParamError(t, err, "Name")
	for _, id := range []int{0, -1} {
		err = api.DeleteSegment(ctx, id)
		checkParamError(t, err, "segmentID")
	}
}

// expectSegmentWrite checks the method, path and auth header of a segment
// write call.
func expectSegmentWrite(t *testing.T, req *http.Request, method, path string) {
	t.Helper()
	if req.Method != method {
		t.Errorf("expected %s, got %s", method, req.Method)
	}
	if req.URL.EscapedPath() != path {
		t.Errorf("expected %s, got %s", path, req.URL.EscapedPath())
	}
	if req.URL.RawQuery != "" {
		t.Errorf("expected no query, got %q", req.URL.RawQuery)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer myKey" {
		t.Errorf("expected Authorization %q, got %q", "Bearer myKey", got)
	}
}

func TestCreateSegment(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"segment":`+testCreatedSegment+`}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/segments")
		if got := req.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("expected Content-Type application/json, got %q", got)
		}
		want := `{"segment":{"name":"VIP","description":"Hand-picked people"}}`
		if string(body) != want {
			t.Errorf("unexpected body %s", body)
		}
	})
	defer srv.Close()

	segment, err := api.CreateSegment(context.Background(), &customerio.CreateSegmentRequest{
		Name:        "VIP",
		Description: "Hand-picked people",
	})
	if err != nil {
		t.Fatal(err)
	}
	if segment == nil {
		t.Fatal("expected segment")
	}
	if segment.ID != 9 || segment.DeduplicateID != "9:1609958000" || segment.Name != "VIP" || segment.Description != "Hand-picked people" {
		t.Errorf("unexpected segment: %#v", segment)
	}
	if segment.Type != "manual" || segment.State != "finished" || segment.Progress != nil || segment.Tags != nil || segment.Conditions != nil {
		t.Errorf("unexpected manual segment: %#v", segment)
	}
	if segment.CreatedAt != 1609958000 || segment.UpdatedAt != 1609958000 {
		t.Errorf("unexpected timestamps: %d %d", segment.CreatedAt, segment.UpdatedAt)
	}
}

func TestCreateSegmentWithoutDescription(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"segment":`+testCreatedSegment+`}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/segments")
		// An empty Description is left out.
		want := `{"segment":{"name":"VIP"}}`
		if string(body) != want {
			t.Errorf("unexpected body %s", body)
		}
	})
	defer srv.Close()

	if _, err := api.CreateSegment(context.Background(), &customerio.CreateSegmentRequest{Name: "VIP"}); err != nil {
		t.Fatal(err)
	}
}

func TestCreateSegmentError(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"meta":{"error":"bad request"}}`, nil)
	defer srv.Close()

	segment, err := api.CreateSegment(context.Background(), &customerio.CreateSegmentRequest{Name: "VIP"})
	if segment != nil {
		t.Errorf("expected no segment, got %#v", segment)
	}
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, cioErr.StatusCode())
	}
}

func TestDeleteSegment(t *testing.T) {
	api, srv := importServer(t, http.StatusNoContent, "", func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "DELETE", "/v1/segments/9")
		if len(body) != 0 {
			t.Errorf("expected empty body, got %q", string(body))
		}
	})
	defer srv.Close()

	if err := api.DeleteSegment(context.Background(), 9); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteSegmentError(t *testing.T) {
	api, srv := importServer(t, http.StatusUnprocessableEntity, `{"meta":{"error":"the segment can't be deleted"}}`, nil)
	defer srv.Close()

	err := api.DeleteSegment(context.Background(), 7)
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusUnprocessableEntity {
		t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, cioErr.StatusCode())
	}
}
