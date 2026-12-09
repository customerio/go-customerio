package customerio_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestBatch(t *testing.T) {
	client, got, srv := trackAPIServer(t, http.StatusOK, `{}`)
	defer srv.Close()

	result, err := client.Batch(context.Background(), []customerio.BatchOperation{
		{
			Type:        "person",
			Action:      "identify",
			Identifiers: map[string]string{"id": "42"},
			Timestamp:   1772013598,
			TimestampMs: 1772013598123,
			Attributes:  map[string]any{"plan": "premium"},
			Relationships: []customerio.BatchRelationship{{
				Identifiers: map[string]string{"object_type_id": "1", "object_id": "acme"},
				Attributes:  map[string]any{"role": "admin"},
			}},
			Bulk: true,
		},
		{
			Type:        "person",
			Action:      "event",
			Identifiers: map[string]string{"email": "jane@example.com"},
			ID:          "01ARZ3NDEKTSV4RRFFQ69G5FAV",
			Name:        "purchase",
			Attributes:  map[string]any{"total": 9.5},
		},
		{
			Type:        "person",
			Action:      "add_device",
			Identifiers: map[string]string{"cio_id": "a3000001"},
			Device: &customerio.BatchDevice{
				Token:      "device-token",
				Platform:   "ios",
				LastUsed:   1772013598,
				Attributes: map[string]any{"app_version": "1.2.3"},
			},
		},
		{
			Type:      "person",
			Action:    "merge",
			Primary:   map[string]string{"id": "42"},
			Secondary: map[string]string{"email": "jane@example.com"},
		},
		{
			Type:        "object",
			Action:      "delete",
			Identifiers: map[string]string{"cio_object_id": "obb7fd050101"},
		},
		{
			Type:        "delivery",
			Action:      "event",
			Identifiers: map[string]string{"id": "dgOq6QWq6QUDAAF2"},
			Name:        "opened",
			Attributes:  map[string]any{"device_token": "device-token"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || len(result.Failures) != 0 {
		t.Errorf("expected no failures, got %#v", result)
	}
	if len(*got) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*got))
	}
	r := (*got)[0]
	if r.method != "POST" || r.path != "/api/v2/batch" {
		t.Errorf("unexpected request %s %s", r.method, r.path)
	}
	checkBasicAuth(t, r)
	checkJSONBody(t, r, `{"batch":[
		{"type":"person","action":"identify","identifiers":{"id":"42"},"timestamp":1772013598,"timestamp_ms":1772013598123,"attributes":{"plan":"premium"},"cio_relationships":[{"identifiers":{"object_type_id":"1","object_id":"acme"},"relationship_attributes":{"role":"admin"}}],"bulk":true},
		{"type":"person","action":"event","identifiers":{"email":"jane@example.com"},"id":"01ARZ3NDEKTSV4RRFFQ69G5FAV","name":"purchase","attributes":{"total":9.5}},
		{"type":"person","action":"add_device","identifiers":{"cio_id":"a3000001"},"device":{"token":"device-token","platform":"ios","last_used":1772013598,"attributes":{"app_version":"1.2.3"}}},
		{"type":"person","action":"merge","primary":{"id":"42"},"secondary":{"email":"jane@example.com"}},
		{"type":"object","action":"delete","identifiers":{"cio_object_id":"obb7fd050101"}},
		{"type":"delivery","action":"event","identifiers":{"id":"dgOq6QWq6QUDAAF2"},"name":"opened","attributes":{"device_token":"device-token"}}
	]}`)
}

func TestBatchPartialFailure(t *testing.T) {
	client, _, srv := trackAPIServer(t, http.StatusMultiStatus, `{"errors":[{"batch_index":1,"reason":"required","field":"identifiers","message":"missing value"}]}`)
	defer srv.Close()

	result, err := client.Batch(context.Background(), []customerio.BatchOperation{
		{Type: "person", Action: "identify", Identifiers: map[string]string{"id": "42"}},
		{Type: "person", Action: "identify"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := customerio.BatchFailure{BatchIndex: 1, Reason: "required", Field: "identifiers", Message: "missing value"}
	if len(result.Failures) != 1 || result.Failures[0] != want {
		t.Errorf("expected %#v, got %#v", want, result.Failures)
	}
}

func TestBatchRefused(t *testing.T) {
	body := `{"errors":[{"reason":"required","field":"batch","message":"missing value"}]}`
	client, _, srv := trackAPIServer(t, http.StatusBadRequest, body)
	defer srv.Close()

	result, err := client.Batch(context.Background(), []customerio.BatchOperation{{Type: "person", Action: "identify"}})
	if result != nil {
		t.Errorf("expected no result, got %#v", result)
	}
	var cioErr *customerio.CustomerIOError
	if !errors.As(err, &cioErr) || cioErr.StatusCode() != http.StatusBadRequest || string(cioErr.Body()) != body {
		t.Fatalf("expected a 400 *CustomerIOError with the body, got %v", err)
	}
}

func TestBatchParams(t *testing.T) {
	client, got, srv := trackAPIServer(t, http.StatusOK, `{}`)
	defer srv.Close()

	for _, ops := range [][]customerio.BatchOperation{nil, {}} {
		result, err := client.Batch(context.Background(), ops)
		if result != nil {
			t.Errorf("expected no result, got %#v", result)
		}
		checkParamError(t, err, "operations")
	}
	if len(*got) != 0 {
		t.Errorf("expected no request, got %d", len(*got))
	}
}

func TestEntity(t *testing.T) {
	client, got, srv := trackAPIServer(t, http.StatusOK, `{}`)
	defer srv.Close()

	err := client.Entity(context.Background(), &customerio.BatchOperation{
		Type:        "object",
		Action:      "identify",
		Identifiers: map[string]string{"object_type_id": "1", "object_id": "acme"},
		Attributes:  map[string]any{"name": "Acme Corp"},
		Relationships: []customerio.BatchRelationship{{
			Identifiers: map[string]string{"id": "42"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(*got) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*got))
	}
	r := (*got)[0]
	if r.method != "POST" || r.path != "/api/v2/entity" {
		t.Errorf("unexpected request %s %s", r.method, r.path)
	}
	checkBasicAuth(t, r)
	checkJSONBody(t, r, `{"type":"object","action":"identify","identifiers":{"object_type_id":"1","object_id":"acme"},"attributes":{"name":"Acme Corp"},"cio_relationships":[{"identifiers":{"id":"42"}}]}`)
}

func TestEntityRefused(t *testing.T) {
	body := `{"errors":[{"reason":"invalid","field":"action","message":"expected one of identify, delete"}]}`
	client, _, srv := trackAPIServer(t, http.StatusBadRequest, body)
	defer srv.Close()

	err := client.Entity(context.Background(), &customerio.BatchOperation{Type: "person", Action: "bogus"})
	var cioErr *customerio.CustomerIOError
	if !errors.As(err, &cioErr) || cioErr.StatusCode() != http.StatusBadRequest || string(cioErr.Body()) != body {
		t.Fatalf("expected a 400 *CustomerIOError with the body, got %v", err)
	}
}

func TestEntityParams(t *testing.T) {
	client, got, srv := trackAPIServer(t, http.StatusOK, `{}`)
	defer srv.Close()

	checkParamError(t, client.Entity(context.Background(), nil), "operation")
	if len(*got) != 0 {
		t.Errorf("expected no request, got %d", len(*got))
	}
}
