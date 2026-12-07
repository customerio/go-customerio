package customerio_test

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testObject = `{"object_type_id":"1","identifiers":{"object_id":"acme","cio_object_id":"ob020101"},"attributes":{"name":"Acme Corp","plan":"enterprise"},"timestamps":{"name":1609957805,"plan":1609957872}}`

func testObjectFilter() map[string]any {
	return map[string]any{"and": []any{
		map[string]any{"object_attribute": map[string]any{"field": "name", "operator": "exists", "type_id": "1"}},
		map[string]any{"not": map[string]any{"object_attribute": map[string]any{"field": "name", "operator": "eq", "value": "acme corp", "type_id": "1"}}},
	}}
}

func TestObjectCallsRejectInvalidParams(t *testing.T) {
	api, srv := importServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	for _, id := range []int{0, -1} {
		_, err := api.FindObjects(ctx, id, testObjectFilter(), customerio.FindObjectsOptions{})
		checkParamError(t, err, "objectTypeID")
		_, err = api.GetObjectAttributes(ctx, id, "acme", "")
		checkParamError(t, err, "objectTypeID")
		_, err = api.GetObjectRelationships(ctx, id, "acme", customerio.ObjectRelationshipsOptions{})
		checkParamError(t, err, "objectTypeID")
	}

	_, err := api.FindObjects(ctx, 1, nil, customerio.FindObjectsOptions{})
	checkParamError(t, err, "filter")
	_, err = api.FindObjects(ctx, 1, map[string]any{}, customerio.FindObjectsOptions{})
	checkParamError(t, err, "filter")
	_, err = api.GetObjectAttributes(ctx, 1, "", customerio.ObjectIDTypeObjectID)
	checkParamError(t, err, "objectID")
	_, err = api.GetObjectRelationships(ctx, 1, "", customerio.ObjectRelationshipsOptions{})
	checkParamError(t, err, "objectID")
}

func TestListObjectTypes(t *testing.T) {
	response := `{"types":[{"id":"1","name":"Companies","singular_name":"Company","slug":"companies","singular_slug":"company","enabled":true,"icon":"building"},{"id":"2","name":"Concerts","singular_name":"Concert","slug":"concerts","singular_slug":"concert","enabled":false}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/object_types", nil)
	})
	defer srv.Close()

	types, err := api.ListObjectTypes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []customerio.ObjectType{
		{ID: 1, Name: "Companies", SingularName: "Company", Slug: "companies", SingularSlug: "company", Enabled: true, Icon: "building"},
		{ID: 2, Name: "Concerts", SingularName: "Concert", Slug: "concerts", SingularSlug: "concert", Enabled: false},
	}
	if !reflect.DeepEqual(types, want) {
		t.Errorf("unexpected types: %#v", types)
	}
}

func TestListObjectTypesError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusUnauthorized, `{"meta":{"error":"unauthorized"}}`, nil)
	defer srv.Close()

	types, err := api.ListObjectTypes(context.Background())
	if types != nil {
		t.Errorf("expected no types, got %#v", types)
	}
	checkStatusError(t, err, http.StatusUnauthorized)
}

func TestFindObjects(t *testing.T) {
	filter := testObjectFilter()
	response := `{"identifiers":[{"object_id":"acme","cio_object_id":"ob020101"},{"object_id":"globex","cio_object_id":"ob020102"}],"ids":["acme","globex"],"next":"MDoy"}`
	api, srv := importServer(t, http.StatusOK, response, func(req *http.Request, body []byte) {
		// object_type_id goes as a string: the API refuses a JSON number.
		expectCustomerPost(t, req, body, "/v1/objects", url.Values{"start": {"MDow"}, "limit": {"2"}}, map[string]any{
			"object_type_id": "1",
			"filter":         filter,
		})
	})
	defer srv.Close()

	page, err := api.FindObjects(context.Background(), 1, filter, customerio.FindObjectsOptions{Start: "MDow", Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	want := customerio.ObjectSearchPage{
		Identifiers: []customerio.ObjectIdentifiers{
			{ObjectID: "acme", CioObjectID: "ob020101"},
			{ObjectID: "globex", CioObjectID: "ob020102"},
		},
		IDs:  []string{"acme", "globex"},
		Next: "MDoy",
	}
	if !reflect.DeepEqual(*page, want) {
		t.Errorf("unexpected page: %#v", page)
	}
}

func TestFindObjectsDefaults(t *testing.T) {
	filter := map[string]any{"object_attribute": map[string]any{"field": "name", "operator": "exists", "type_id": "12"}}
	api, srv := importServer(t, http.StatusOK, `{"identifiers":[],"ids":[],"next":""}`, func(req *http.Request, body []byte) {
		expectCustomerPost(t, req, body, "/v1/objects", nil, map[string]any{"object_type_id": "12", "filter": filter})
	})
	defer srv.Close()

	page, err := api.FindObjects(context.Background(), 12, filter, customerio.FindObjectsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "" || len(page.Identifiers) != 0 || len(page.IDs) != 0 {
		t.Errorf("unexpected page: %#v", page)
	}
}

func TestFindObjectsError(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"meta":{"error":"filter is required"}}`, nil)
	defer srv.Close()

	page, err := api.FindObjects(context.Background(), 1, testObjectFilter(), customerio.FindObjectsOptions{})
	if page != nil {
		t.Errorf("expected no page, got %#v", page)
	}
	checkStatusError(t, err, http.StatusBadRequest)
}

func checkObject(t *testing.T, o *customerio.Object) {
	t.Helper()
	if o == nil {
		t.Fatal("expected object")
	}
	want := customerio.Object{
		ObjectTypeID: 1,
		Identifiers:  customerio.ObjectIdentifiers{ObjectID: "acme", CioObjectID: "ob020101"},
		Attributes:   map[string]string{"name": "Acme Corp", "plan": "enterprise"},
		Timestamps:   map[string]int64{"name": 1609957805, "plan": 1609957872},
	}
	if !reflect.DeepEqual(*o, want) {
		t.Errorf("unexpected object: %#v", o)
	}
}

func TestGetObjectAttributes(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"object":`+testObject+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/objects/1/acme%2Finc/attributes", nil)
	})
	defer srv.Close()

	object, err := api.GetObjectAttributes(context.Background(), 1, "acme/inc", "")
	if err != nil {
		t.Fatal(err)
	}
	checkObject(t, object)
}

func TestGetObjectAttributesByCioObjectID(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"object":`+testObject+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/objects/1/ob020101/attributes", url.Values{"id_type": {"cio_object_id"}})
	})
	defer srv.Close()

	object, err := api.GetObjectAttributes(context.Background(), 1, "ob020101", customerio.ObjectIDTypeCioObjectID)
	if err != nil {
		t.Fatal(err)
	}
	checkObject(t, object)
}

func TestGetObjectAttributesError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"meta":{"error":"not found"}}`, nil)
	defer srv.Close()

	object, err := api.GetObjectAttributes(context.Background(), 1, "missing", customerio.ObjectIDTypeObjectID)
	if object != nil {
		t.Errorf("expected no object, got %#v", object)
	}
	checkStatusError(t, err, http.StatusNotFound)
}

func TestGetObjectRelationships(t *testing.T) {
	response := `{"cio_relationships":[{"object_type_id":"0","object_type_disabled":true,"identifiers":{"id":"42","email":"person@example.com","cio_id":"03000001"}},{"object_type_id":"0","identifiers":{"cio_id":"03000002"}}],"next":"Mg=="}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/objects/3/ob020101/relationships", url.Values{
			"id_type": {"cio_object_id"},
			"start":   {"MA=="},
			"limit":   {"2"},
		})
	})
	defer srv.Close()

	page, err := api.GetObjectRelationships(context.Background(), 3, "ob020101", customerio.ObjectRelationshipsOptions{
		IDType: customerio.ObjectIDTypeCioObjectID,
		Start:  "MA==",
		Limit:  2,
	})
	if err != nil {
		t.Fatal(err)
	}
	id, email := "42", "person@example.com"
	want := customerio.ObjectRelationshipPage{
		Relationships: []customerio.ObjectRelationship{
			{
				ObjectTypeID:       0,
				ObjectTypeDisabled: true,
				Identifiers:        customerio.CustomerIdentifiers{ID: &id, Email: &email, CioID: "03000001"},
			},
			{
				Identifiers: customerio.CustomerIdentifiers{CioID: "03000002"},
			},
		},
		Next: "Mg==",
	}
	if !reflect.DeepEqual(*page, want) {
		t.Errorf("unexpected page: %#v", page)
	}
}

func TestGetObjectRelationshipsDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"cio_relationships":[],"next":""}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/objects/1/acme/relationships", nil)
	})
	defer srv.Close()

	page, err := api.GetObjectRelationships(context.Background(), 1, "acme", customerio.ObjectRelationshipsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if page.Next != "" || len(page.Relationships) != 0 {
		t.Errorf("unexpected page: %#v", page)
	}
}

func TestGetObjectRelationshipsError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusBadRequest, `{"meta":{"error":"invalid value for id_type parameter"}}`, nil)
	defer srv.Close()

	page, err := api.GetObjectRelationships(context.Background(), 1, "acme", customerio.ObjectRelationshipsOptions{IDType: "id"})
	if page != nil {
		t.Errorf("expected no page, got %#v", page)
	}
	checkStatusError(t, err, http.StatusBadRequest)
}
