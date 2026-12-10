package customerio_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testWrittenCollection = `{"id":12,"name":"products","schema":["price","sku"],"rows":2,"bytes":52,"created_at":1793630000,"updated_at":1793630100,"key_field":"sku"}`

var wantWrittenCollection = &customerio.Collection{
	ID:        12,
	Name:      "products",
	Schema:    []string{"price", "sku"},
	Rows:      2,
	Bytes:     52,
	CreatedAt: 1793630000,
	UpdatedAt: 1793630100,
	KeyField:  "sku",
}

const testQueuedWrite = `{"id":"01JD8X4Q6R2W7N3K5M9P1T0VZC","state":"queued"}`

var wantQueuedWrite = &customerio.CollectionWrite{ID: "01JD8X4Q6R2W7N3K5M9P1T0VZC", State: "queued"}

// checkCollectionChange checks the collection and write a collection call
// returned.
func checkCollectionChange(t *testing.T, collection *customerio.Collection, write, wantWrite *customerio.CollectionWrite) {
	t.Helper()
	if !reflect.DeepEqual(collection, wantWrittenCollection) {
		t.Errorf("want %#v got %#v", wantWrittenCollection, collection)
	}
	if !reflect.DeepEqual(write, wantWrite) {
		t.Errorf("want write %#v got %#v", wantWrite, write)
	}
}

func TestCollectionWritesRejectInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()
	rows := []map[string]any{{"sku": "A-100"}}

	_, _, err := api.CreateCollection(ctx, nil)
	checkParamError(t, err, "req")
	_, _, err = api.CreateCollection(ctx, &customerio.CreateCollectionRequest{Data: rows})
	checkParamError(t, err, "Name")

	for _, id := range []int{0, -1} {
		_, _, err = api.UpdateCollection(ctx, id, &customerio.UpdateCollectionRequest{Name: "x"})
		checkParamError(t, err, "collectionID")
		err = api.DeleteCollection(ctx, id)
		checkParamError(t, err, "collectionID")
		_, _, err = api.UpdateCollectionContent(ctx, id, rows)
		checkParamError(t, err, "collectionID")
		_, err = api.SubmitCollectionWrite(ctx, id, &customerio.SubmitCollectionWriteRequest{Data: rows})
		checkParamError(t, err, "collectionID")
		_, err = api.SetCollectionSync(ctx, id, &customerio.SetCollectionSyncRequest{SourceID: "s1"})
		checkParamError(t, err, "collectionID")
		err = api.PollCollectionSync(ctx, id)
		checkParamError(t, err, "collectionID")
		err = api.DeleteCollectionSync(ctx, id)
		checkParamError(t, err, "collectionID")
	}

	_, _, err = api.UpdateCollection(ctx, 12, nil)
	checkParamError(t, err, "req")
	_, _, err = api.UpdateCollectionContent(ctx, 12, nil)
	checkParamError(t, err, "rows")
	_, err = api.SubmitCollectionWrite(ctx, 12, nil)
	checkParamError(t, err, "req")
	_, err = api.SetCollectionSync(ctx, 12, nil)
	checkParamError(t, err, "req")
	_, err = api.SetCollectionSync(ctx, 12, &customerio.SetCollectionSyncRequest{Prefix: "daily/"})
	checkParamError(t, err, "SourceID")

	_, err = api.CreateCollectionSource(ctx, nil)
	checkParamError(t, err, "req")
	_, err = api.CreateCollectionSource(ctx, &customerio.CreateCollectionSourceRequest{Provider: "s3"})
	checkParamError(t, err, "Name")
	err = api.CheckCollectionSource(ctx, "")
	checkParamError(t, err, "sourceID")
	err = api.DeleteCollectionSource(ctx, "")
	checkParamError(t, err, "sourceID")
}

func TestCreateCollection(t *testing.T) {
	want := `{"name":"products","data":[{"price":19,"sku":"A-100"},{"price":24,"sku":"A-101"}],"key_field":"sku","delete_field":"deleted"}`
	api, srv := importServer(t, http.StatusOK, `{"collection":`+testWrittenCollection+`}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/collections")
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	collection, write, err := api.CreateCollection(context.Background(), &customerio.CreateCollectionRequest{
		Name:        "products",
		Data:        []map[string]any{{"sku": "A-100", "price": 19}, {"sku": "A-101", "price": 24}},
		KeyField:    "sku",
		DeleteField: "deleted",
	})
	if err != nil {
		t.Fatal(err)
	}
	checkCollectionChange(t, collection, write, nil)
}

func TestCreateCollectionFromURL(t *testing.T) {
	want := `{"name":"products","url":"https://files.example.com/products.csv"}`
	api, srv := importServer(t, http.StatusAccepted, `{"collection":`+testWrittenCollection+`,"write":`+testQueuedWrite+`}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/collections")
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	collection, write, err := api.CreateCollection(context.Background(), &customerio.CreateCollectionRequest{
		Name: "products",
		URL:  "https://files.example.com/products.csv",
	})
	if err != nil {
		t.Fatal(err)
	}
	checkCollectionChange(t, collection, write, wantQueuedWrite)
}

func TestCreateCollectionNameOnly(t *testing.T) {
	// Fields left at their zero value are not sent.
	api, srv := importServer(t, http.StatusOK, `{"collection":`+testWrittenCollection+`}`, func(req *http.Request, body []byte) {
		expectJSONBody(t, req, body, `{"name":"products"}`)
	})
	defer srv.Close()

	if _, _, err := api.CreateCollection(context.Background(), &customerio.CreateCollectionRequest{Name: "products"}); err != nil {
		t.Fatal(err)
	}
}

func TestCreateCollectionError(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusUnprocessableEntity} {
		api, srv := importServer(t, status, `{"errors":[{"detail":"A collection with that name already exists","status":"422"}]}`, nil)
		collection, write, err := api.CreateCollection(context.Background(), &customerio.CreateCollectionRequest{Name: "products"})
		checkStatusError(t, err, status)
		if collection != nil || write != nil {
			t.Errorf("%d: expected nil results, got %#v %#v", status, collection, write)
		}
		srv.Close()
	}
}

func TestUpdateCollectionRename(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"collection":`+testWrittenCollection+`}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "PUT", "/v1/collections/12")
		expectJSONBody(t, req, body, `{"name":"products"}`)
	})
	defer srv.Close()

	collection, write, err := api.UpdateCollection(context.Background(), 12, &customerio.UpdateCollectionRequest{Name: "products"})
	if err != nil {
		t.Fatal(err)
	}
	checkCollectionChange(t, collection, write, nil)
}

func TestUpdateCollectionFieldsQueued(t *testing.T) {
	api, srv := importServer(t, http.StatusAccepted, `{"collection":`+testWrittenCollection+`,"write":`+testQueuedWrite+`}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "PUT", "/v1/collections/12")
		expectJSONBody(t, req, body, `{"key_field":"sku","delete_field":""}`)
	})
	defer srv.Close()

	// An empty delete field removes it.
	collection, write, err := api.UpdateCollection(context.Background(), 12, &customerio.UpdateCollectionRequest{
		KeyField:    strPtr("sku"),
		DeleteField: strPtr(""),
	})
	if err != nil {
		t.Fatal(err)
	}
	checkCollectionChange(t, collection, write, wantQueuedWrite)
}

func TestUpdateCollectionAllFields(t *testing.T) {
	want := `{"name":"products","data":[{"sku":"A-100"}],"url":"https://files.example.com/products.json","key_field":"sku","delete_field":"deleted"}`
	api, srv := importServer(t, http.StatusOK, `{"collection":`+testWrittenCollection+`}`, func(req *http.Request, body []byte) {
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	// Not a valid combination for the API; this checks every field's key.
	if _, _, err := api.UpdateCollection(context.Background(), 12, &customerio.UpdateCollectionRequest{
		Name:        "products",
		Data:        []map[string]any{{"sku": "A-100"}},
		URL:         "https://files.example.com/products.json",
		KeyField:    strPtr("sku"),
		DeleteField: strPtr("deleted"),
	}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateCollectionEmpty(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"collection":`+testWrittenCollection+`}`, func(req *http.Request, body []byte) {
		expectJSONBody(t, req, body, `{}`)
	})
	defer srv.Close()

	if _, _, err := api.UpdateCollection(context.Background(), 12, &customerio.UpdateCollectionRequest{}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateCollectionErrors(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity} {
		api, srv := importServer(t, status, testNotFound, nil)
		collection, write, err := api.UpdateCollection(context.Background(), 12, &customerio.UpdateCollectionRequest{Name: "x"})
		checkStatusError(t, err, status)
		if collection != nil || write != nil {
			t.Errorf("%d: expected nil results, got %#v %#v", status, collection, write)
		}
		srv.Close()
	}
}

func TestDeleteCollection(t *testing.T) {
	api, srv := importServer(t, http.StatusNoContent, ``, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "DELETE", "/v1/collections/12")
		expectNoBody(t, req, body)
	})
	defer srv.Close()

	if err := api.DeleteCollection(context.Background(), 12); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteCollectionErrors(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusUnprocessableEntity} {
		api, srv := importServer(t, status, testNotFound, nil)
		checkStatusError(t, api.DeleteCollection(context.Background(), 12), status)
		srv.Close()
	}
}

func TestUpdateCollectionContent(t *testing.T) {
	want := `[{"price":19,"sku":"A-100"},{"sku":"A-101","tags":["new"]}]`
	api, srv := importServer(t, http.StatusOK, `{"collection":`+testWrittenCollection+`}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "PUT", "/v1/collections/12/content")
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	collection, write, err := api.UpdateCollectionContent(context.Background(), 12, []map[string]any{
		{"sku": "A-100", "price": 19},
		{"sku": "A-101", "tags": []string{"new"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	checkCollectionChange(t, collection, write, nil)
}

func TestUpdateCollectionContentEmpty(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"collection":`+testWrittenCollection+`}`, func(req *http.Request, body []byte) {
		expectJSONBody(t, req, body, `[]`)
	})
	defer srv.Close()

	if _, _, err := api.UpdateCollectionContent(context.Background(), 12, []map[string]any{}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateCollectionContentQueued(t *testing.T) {
	api, srv := importServer(t, http.StatusAccepted, `{"collection":`+testWrittenCollection+`,"write":`+testQueuedWrite+`}`, nil)
	defer srv.Close()

	collection, write, err := api.UpdateCollectionContent(context.Background(), 12, []map[string]any{{"sku": "A-100"}})
	if err != nil {
		t.Fatal(err)
	}
	checkCollectionChange(t, collection, write, wantQueuedWrite)
}

func TestUpdateCollectionContentNotFound(t *testing.T) {
	api, srv := importServer(t, http.StatusNotFound, testNotFound, nil)
	defer srv.Close()

	collection, write, err := api.UpdateCollectionContent(context.Background(), 12, []map[string]any{})
	checkStatusError(t, err, http.StatusNotFound)
	if collection != nil || write != nil {
		t.Errorf("expected nil results, got %#v %#v", collection, write)
	}
}

func TestSubmitCollectionWrite(t *testing.T) {
	want := `{"data":[{"price":21,"sku":"A-100"},{"deleted":true,"sku":"A-101"}]}`
	api, srv := importServer(t, http.StatusAccepted, `{"write":`+testQueuedWrite+`}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/collections/12/writes")
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	write, err := api.SubmitCollectionWrite(context.Background(), 12, &customerio.SubmitCollectionWriteRequest{
		Data: []map[string]any{{"sku": "A-100", "price": 21}, {"sku": "A-101", "deleted": true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(write, wantQueuedWrite) {
		t.Errorf("want %#v got %#v", wantQueuedWrite, write)
	}
}

func TestSubmitCollectionWriteFromSource(t *testing.T) {
	want := `{"source_id":"01JD8X4Q","path":"daily/products.csv"}`
	api, srv := importServer(t, http.StatusAccepted, `{"write":`+testQueuedWrite+`}`, func(req *http.Request, body []byte) {
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	if _, err := api.SubmitCollectionWrite(context.Background(), 12, &customerio.SubmitCollectionWriteRequest{
		SourceID: "01JD8X4Q",
		Path:     "daily/products.csv",
	}); err != nil {
		t.Fatal(err)
	}
}

func TestSubmitCollectionWriteFromURL(t *testing.T) {
	want := `{"url":"https://files.example.com/products.csv"}`
	api, srv := importServer(t, http.StatusAccepted, `{"write":`+testQueuedWrite+`}`, func(req *http.Request, body []byte) {
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	if _, err := api.SubmitCollectionWrite(context.Background(), 12, &customerio.SubmitCollectionWriteRequest{
		URL: "https://files.example.com/products.csv",
	}); err != nil {
		t.Fatal(err)
	}
}

func TestSubmitCollectionWriteErrors(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusUnprocessableEntity} {
		api, srv := importServer(t, status, testNotFound, nil)
		write, err := api.SubmitCollectionWrite(context.Background(), 12, &customerio.SubmitCollectionWriteRequest{})
		checkStatusError(t, err, status)
		if write != nil {
			t.Errorf("%d: expected nil write, got %#v", status, write)
		}
		srv.Close()
	}
}

func TestSetCollectionSync(t *testing.T) {
	response := `{"sync":{"collection_id":12,"source_id":"01JD8X4Q","prefix":"daily/","poll_hours":6,"state":"active","created_at":"2026-11-02T15:00:00Z","updated_at":"2026-11-02T15:00:00Z"}}`
	api, srv := importServer(t, http.StatusOK, response, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "PUT", "/v1/collections/12/sync")
		expectJSONBody(t, req, body, `{"source_id":"01JD8X4Q","prefix":"daily/","poll_hours":6}`)
	})
	defer srv.Close()

	sync, err := api.SetCollectionSync(context.Background(), 12, &customerio.SetCollectionSyncRequest{
		SourceID:  "01JD8X4Q",
		Prefix:    "daily/",
		PollHours: 6,
	})
	if err != nil {
		t.Fatal(err)
	}
	if sync.CollectionID != 12 || sync.SourceID != "01JD8X4Q" || sync.Prefix != "daily/" || sync.PollHours != 6 || sync.State != "active" || sync.CreatedAt.IsZero() {
		t.Errorf("unexpected sync: %#v", sync)
	}
}

func TestSetCollectionSyncSourceOnly(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"sync":{"collection_id":12,"source_id":"01JD8X4Q","prefix":"","poll_hours":1,"state":"active","created_at":"2026-11-02T15:00:00Z","updated_at":"2026-11-02T15:00:00Z"}}`, func(req *http.Request, body []byte) {
		expectJSONBody(t, req, body, `{"source_id":"01JD8X4Q"}`)
	})
	defer srv.Close()

	if _, err := api.SetCollectionSync(context.Background(), 12, &customerio.SetCollectionSyncRequest{SourceID: "01JD8X4Q"}); err != nil {
		t.Fatal(err)
	}
}

func TestSetCollectionSyncErrors(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusUnprocessableEntity} {
		api, srv := importServer(t, status, testNotFound, nil)
		sync, err := api.SetCollectionSync(context.Background(), 12, &customerio.SetCollectionSyncRequest{SourceID: "nope"})
		checkStatusError(t, err, status)
		if sync != nil {
			t.Errorf("%d: expected nil sync, got %#v", status, sync)
		}
		srv.Close()
	}
}

func TestPollCollectionSync(t *testing.T) {
	api, srv := importServer(t, http.StatusAccepted, `{}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/collections/12/sync/poll")
		expectNoBody(t, req, body)
	})
	defer srv.Close()

	if err := api.PollCollectionSync(context.Background(), 12); err != nil {
		t.Fatal(err)
	}
}

func TestPollCollectionSyncNotFound(t *testing.T) {
	api, srv := importServer(t, http.StatusNotFound, testNotFound, nil)
	defer srv.Close()

	checkStatusError(t, api.PollCollectionSync(context.Background(), 12), http.StatusNotFound)
}

func TestDeleteCollectionSync(t *testing.T) {
	api, srv := importServer(t, http.StatusNoContent, ``, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "DELETE", "/v1/collections/12/sync")
		expectNoBody(t, req, body)
	})
	defer srv.Close()

	if err := api.DeleteCollectionSync(context.Background(), 12); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteCollectionSyncNotFound(t *testing.T) {
	api, srv := importServer(t, http.StatusNotFound, testNotFound, nil)
	defer srv.Close()

	checkStatusError(t, api.DeleteCollectionSync(context.Background(), 12), http.StatusNotFound)
}

func TestCreateCollectionSource(t *testing.T) {
	want := `{"name":"exports","provider":"s3","bucket":"acme-exports","prefix":"imports","region":"us-east-1",` +
		`"credentials":{"access_key_id":"AKIAEXAMPLE","secret_access_key":"secret"}}`
	api, srv := importServer(t, http.StatusOK, `{"source":`+testCollectionSource+`}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/collections/sources")
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	source, err := api.CreateCollectionSource(context.Background(), &customerio.CreateCollectionSourceRequest{
		Name:        "exports",
		Provider:    "s3",
		Bucket:      "acme-exports",
		Prefix:      "imports",
		Region:      "us-east-1",
		Credentials: &customerio.CollectionSourceCredentials{AccessKeyID: "AKIAEXAMPLE", SecretAccessKey: "secret"},
	})
	if err != nil {
		t.Fatal(err)
	}
	checkCollectionSource(t, *source)
}

func TestCreateCollectionSourceCredentialFields(t *testing.T) {
	want := `{"name":"exports","provider":"azure","credentials":{"service_account_key":"{}","sas_url":"https://acme.blob.core.windows.net/exports?sp=rl"}}`
	api, srv := importServer(t, http.StatusOK, `{"source":`+testCollectionSource+`}`, func(req *http.Request, body []byte) {
		expectJSONBody(t, req, body, want)
	})
	defer srv.Close()

	// Not a valid combination for the API; this checks the other credential keys.
	if _, err := api.CreateCollectionSource(context.Background(), &customerio.CreateCollectionSourceRequest{
		Name:        "exports",
		Provider:    "azure",
		Credentials: &customerio.CollectionSourceCredentials{ServiceAccountKey: "{}", SASURL: "https://acme.blob.core.windows.net/exports?sp=rl"},
	}); err != nil {
		t.Fatal(err)
	}
}

// TestCreateCollectionSourceNameOnly checks that a source without a provider
// or credentials fails with a ParamError before anything is sent: the API
// refuses it with a 422 ("provider must be s3, gcs or azure", or the
// credentials its provider needs).
func TestCreateCollectionSourceNameOnly(t *testing.T) {
	api, srv := importServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()
	creds := &customerio.CollectionSourceCredentials{AccessKeyID: "AKIAEXAMPLE", SecretAccessKey: "secret"}

	source, err := api.CreateCollectionSource(ctx, &customerio.CreateCollectionSourceRequest{Name: "exports"})
	checkParamError(t, err, "provider")
	if source != nil {
		t.Errorf("expected nil source, got %#v", source)
	}
	_, err = api.CreateCollectionSource(ctx, &customerio.CreateCollectionSourceRequest{Name: "exports", Bucket: "acme-exports", Credentials: creds})
	checkParamError(t, err, "provider")
	_, err = api.CreateCollectionSource(ctx, &customerio.CreateCollectionSourceRequest{Name: "exports", Provider: "s3", Bucket: "acme-exports", Region: "us-east-1"})
	checkParamError(t, err, "credentials")
	_, err = api.CreateCollectionSource(ctx, &customerio.CreateCollectionSourceRequest{
		Name: "exports", Provider: "s3", Bucket: "acme-exports", Region: "us-east-1", Credentials: &customerio.CollectionSourceCredentials{},
	})
	checkParamError(t, err, "credentials")
}

func TestCheckCollectionSource(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"readable":true}`, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "POST", "/v1/collections/sources/01JD%2F8X4Q/check")
		expectNoBody(t, req, body)
	})
	defer srv.Close()

	if err := api.CheckCollectionSource(context.Background(), "01JD/8X4Q"); err != nil {
		t.Fatal(err)
	}
}

func TestCheckCollectionSourceErrors(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusUnprocessableEntity} {
		api, srv := importServer(t, status, testNotFound, nil)
		checkStatusError(t, api.CheckCollectionSource(context.Background(), "nope"), status)
		srv.Close()
	}
}

func TestDeleteCollectionSource(t *testing.T) {
	api, srv := importServer(t, http.StatusNoContent, ``, func(req *http.Request, body []byte) {
		expectSegmentWrite(t, req, "DELETE", "/v1/collections/sources/01JD%2F8X4Q")
		expectNoBody(t, req, body)
	})
	defer srv.Close()

	if err := api.DeleteCollectionSource(context.Background(), "01JD/8X4Q"); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteCollectionSourceNotFound(t *testing.T) {
	api, srv := importServer(t, http.StatusNotFound, testNotFound, nil)
	defer srv.Close()

	checkStatusError(t, api.DeleteCollectionSource(context.Background(), "nope"), http.StatusNotFound)
}
