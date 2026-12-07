package customerio_test

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testDynamicSegment = `{"id":7,"deduplicate_id":"7:1609957872","name":"Pro plan","description":"People on the pro plan","state":"build","progress":0,"type":"dynamic","tags":["billing"],"conditions":{"and":[{"attribute":{"field":"plan","operator":"eq","value":"pro"}}]},"created_at":1609957805,"updated_at":1609957872}`

const testManualSegment = `{"id":8,"deduplicate_id":"8:1609957900","name":"Beta testers","description":"","state":"finished","progress":null,"type":"manual","tags":null,"created_at":1609957890,"updated_at":1609957900}`

func checkDynamicSegment(t *testing.T, s *customerio.Segment) {
	t.Helper()
	if s == nil {
		t.Fatal("expected segment")
	}
	if s.ID != 7 || s.DeduplicateID != "7:1609957872" || s.Name != "Pro plan" || s.Description != "People on the pro plan" {
		t.Errorf("unexpected segment: %#v", s)
	}
	if s.State != "build" || s.Progress == nil || *s.Progress != 0 || s.Type != "dynamic" {
		t.Errorf("unexpected state: %#v", s)
	}
	if !reflect.DeepEqual(s.Tags, []string{"billing"}) {
		t.Errorf("unexpected tags: %#v", s.Tags)
	}
	want := map[string]any{"and": []any{map[string]any{"attribute": map[string]any{"field": "plan", "operator": "eq", "value": "pro"}}}}
	if !reflect.DeepEqual(s.Conditions, want) {
		t.Errorf("unexpected conditions: %#v", s.Conditions)
	}
	if s.CreatedAt != 1609957805 || s.UpdatedAt != 1609957872 {
		t.Errorf("unexpected timestamps: %d %d", s.CreatedAt, s.UpdatedAt)
	}
}

func TestSegmentCallsRejectInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	for _, id := range []int{0, -1} {
		_, err := api.GetSegment(ctx, id)
		checkParamError(t, err, "segmentID")
		_, err = api.GetSegmentCustomerCount(ctx, id)
		checkParamError(t, err, "segmentID")
		_, err = api.GetSegmentMembership(ctx, id, customerio.SegmentMembershipOptions{})
		checkParamError(t, err, "segmentID")
		_, err = api.GetSegmentUsedBy(ctx, id)
		checkParamError(t, err, "segmentID")
	}
}

func TestListSegments(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"segments":[`+testDynamicSegment+`,`+testManualSegment+`]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/segments", nil)
	})
	defer srv.Close()

	segments, err := api.ListSegments(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(segments) != 2 {
		t.Fatalf("expected 2 segments, got %d", len(segments))
	}
	checkDynamicSegment(t, &segments[0])
	manual := segments[1]
	if manual.ID != 8 || manual.Type != "manual" || manual.State != "finished" {
		t.Errorf("unexpected manual segment: %#v", manual)
	}
	if manual.Progress != nil || manual.Tags != nil || manual.Conditions != nil {
		t.Errorf("expected nil progress, tags and conditions, got %#v", manual)
	}
}

func TestGetSegment(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"segment":`+testDynamicSegment+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/segments/7", nil)
	})
	defer srv.Close()

	s, err := api.GetSegment(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	checkDynamicSegment(t, s)
}

func TestGetSegmentNotFound(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"segment id=7 not found","status":"404"}]}`, nil)
	defer srv.Close()

	_, err := api.GetSegment(context.Background(), 7)
	cioErr, ok := err.(*customerio.CustomerIOError)
	if !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if cioErr.StatusCode() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, cioErr.StatusCode())
	}
}

func TestGetSegmentCustomerCount(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"segment_id":7,"count":1250}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/segments/7/customer_count", nil)
	})
	defer srv.Close()

	n, err := api.GetSegmentCustomerCount(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1250 {
		t.Errorf("expected 1250, got %d", n)
	}
}

func TestGetSegmentCustomerCountError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"segment id=7 not found","status":"404"}]}`, nil)
	defer srv.Close()

	n, err := api.GetSegmentCustomerCount(context.Background(), 7)
	if _, ok := err.(*customerio.CustomerIOError); !ok {
		t.Fatalf("expected *CustomerIOError, got %T", err)
	}
	if n != 0 {
		t.Errorf("expected 0 on error, got %d", n)
	}
}

func TestGetSegmentMembership(t *testing.T) {
	response := `{"segment_id":7,"ids":["42",""],"identifiers":[{"id":"42","email":"person@example.com","cio_id":"03000001"},{"cio_id":"03000002"}],"next":"MTIz"}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/segments/7/membership", url.Values{"start": {"MTAw"}, "limit": {"2"}})
	})
	defer srv.Close()

	page, err := api.GetSegmentMembership(context.Background(), 7, customerio.SegmentMembershipOptions{Start: "MTAw", Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if page.SegmentID != 7 || page.Next != "MTIz" || !reflect.DeepEqual(page.IDs, []string{"42", ""}) || len(page.Identifiers) != 2 {
		t.Fatalf("unexpected page: %#v", page)
	}
	first := page.Identifiers[0]
	if first.ID == nil || *first.ID != "42" || first.Email == nil || *first.Email != "person@example.com" || first.CioID != "03000001" {
		t.Errorf("unexpected first identifiers: %#v", first)
	}
	// A person without an id, in a workspace without email identifiers.
	second := page.Identifiers[1]
	if second.ID != nil || second.Email != nil || second.CioID != "03000002" {
		t.Errorf("unexpected second identifiers: %#v", second)
	}
}

func TestGetSegmentMembershipDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"segment_id":7,"ids":null,"identifiers":null,"next":""}`, func(req *http.Request) {
		// No start or limit is sent by default.
		expectBroadcastGet(t, req, "/v1/segments/7/membership", nil)
	})
	defer srv.Close()

	page, err := api.GetSegmentMembership(context.Background(), 7, customerio.SegmentMembershipOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "" || len(page.IDs) != 0 || len(page.Identifiers) != 0 {
		t.Errorf("expected an empty last page, got %#v", page)
	}
}

func TestGetSegmentUsedBy(t *testing.T) {
	response := `{"used_by":{"segment_id":7,"campaigns":[3,5],"sent_newsletters":[11],"draft_newsletters":[]}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/segments/7/used_by", nil)
	})
	defer srv.Close()

	usage, err := api.GetSegmentUsedBy(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if usage.SegmentID != 7 || !reflect.DeepEqual(usage.Campaigns, []int{3, 5}) || !reflect.DeepEqual(usage.SentNewsletters, []int{11}) {
		t.Errorf("unexpected usage: %#v", usage)
	}
	if usage.DraftNewsletters == nil || len(usage.DraftNewsletters) != 0 {
		t.Errorf("expected an empty, non-nil draft list, got %#v", usage.DraftNewsletters)
	}
}
