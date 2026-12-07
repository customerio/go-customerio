package customerio_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/customerio/go-customerio/v3"
)

const testNotFound = `{"errors":[{"detail":"not found","status":"404"}]}`

func TestCollectionCallsRejectInvalidParams(t *testing.T) {
	api, srv := broadcastReadServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	_, err := api.GetCollection(ctx, 0)
	checkParamError(t, err, "collectionID")
	_, err = api.GetCollectionContent(ctx, -1, customerio.CollectionContentOptions{})
	checkParamError(t, err, "collectionID")
	_, err = api.GetCollectionContent(ctx, 12, customerio.CollectionContentOptions{Keys: []string{"A-100", ""}})
	checkParamError(t, err, "Keys")
	_, err = api.GetCollectionWrite(ctx, 0, "w1")
	checkParamError(t, err, "collectionID")
	_, err = api.GetCollectionWrite(ctx, 12, "")
	checkParamError(t, err, "writeID")
	_, err = api.GetCollectionSync(ctx, 0)
	checkParamError(t, err, "collectionID")
	_, err = api.GetCollectionSyncRejects(ctx, -3, customerio.CollectionSyncRejectsOptions{})
	checkParamError(t, err, "collectionID")
	_, err = api.GetCollectionSource(ctx, "")
	checkParamError(t, err, "sourceID")
}

func TestListCollections(t *testing.T) {
	response := `{"collections":[` +
		`{"id":12,"name":"products","schema":["sku","price"],"rows":3,"bytes":96,"created_at":1764000000,"updated_at":1764000100,"key_field":"sku","delete_field":"deleted"},` +
		`{"id":13,"name":"events","schema":[],"rows":0,"bytes":0,"created_at":1764000200,"updated_at":1764000200}` +
		`]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/collections", nil)
	})
	defer srv.Close()

	collections, err := api.ListCollections(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []customerio.Collection{{
		ID:          12,
		Name:        "products",
		Schema:      []string{"sku", "price"},
		Rows:        3,
		Bytes:       96,
		CreatedAt:   1764000000,
		UpdatedAt:   1764000100,
		KeyField:    "sku",
		DeleteField: "deleted",
	}, {
		ID:        13,
		Name:      "events",
		Schema:    []string{},
		CreatedAt: 1764000200,
		UpdatedAt: 1764000200,
	}}
	if !reflect.DeepEqual(collections, want) {
		t.Errorf("want %#v got %#v", want, collections)
	}
}

func TestGetCollection(t *testing.T) {
	response := `{"collection":{"id":12,"name":"products","schema":["sku"],"rows":3,"bytes":96,"created_at":1764000000,"updated_at":1764000100,"key_field":"sku"}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/collections/12", nil)
	})
	defer srv.Close()

	collection, err := api.GetCollection(context.Background(), 12)
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.Collection{ID: 12, Name: "products", Schema: []string{"sku"}, Rows: 3, Bytes: 96, CreatedAt: 1764000000, UpdatedAt: 1764000100, KeyField: "sku"}
	if !reflect.DeepEqual(collection, want) {
		t.Errorf("want %#v got %#v", want, collection)
	}
}

func TestGetCollectionNotFound(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, testNotFound, nil)
	defer srv.Close()

	collection, err := api.GetCollection(context.Background(), 12)
	checkStatusError(t, err, http.StatusNotFound)
	if collection != nil {
		t.Errorf("expected nil collection, got %#v", collection)
	}
}

func TestGetCollectionContentWhole(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		want []map[string]any
	}{
		"several rows": {
			body: "{\"sku\":\"A-100\",\"price\":19}\n{\"sku\":\"A-101\",\"price\":24}\n{\"sku\":\"A-102\",\"tags\":[\"new\"]}\n",
			want: []map[string]any{
				{"sku": "A-100", "price": float64(19)},
				{"sku": "A-101", "price": float64(24)},
				{"sku": "A-102", "tags": []any{"new"}},
			},
		},
		"one row without a trailing newline": {
			body: `{"sku":"A-100"}`,
			want: []map[string]any{{"sku": "A-100"}},
		},
		"empty collection answered as null": {
			body: "null",
			want: []map[string]any{},
		},
		"empty body": {
			body: "",
			want: []map[string]any{},
		},
	} {
		t.Run(name, func(t *testing.T) {
			api, srv := broadcastReadServer(t, http.StatusOK, tc.body, func(req *http.Request) {
				expectBroadcastGet(t, req, "/v1/collections/12/content", nil)
			})
			defer srv.Close()

			rows, err := api.GetCollectionContent(context.Background(), 12, customerio.CollectionContentOptions{})
			if err != nil {
				t.Fatal(err)
			}
			want := &customerio.CollectionRows{Rows: tc.want}
			if !reflect.DeepEqual(rows, want) {
				t.Errorf("want %#v got %#v", want, rows)
			}
		})
	}
}

func TestGetCollectionContentWholeInvalid(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, "{\"sku\":\"A-100\"}\nnot json\n", nil)
	defer srv.Close()

	rows, err := api.GetCollectionContent(context.Background(), 12, customerio.CollectionContentOptions{})
	if err == nil {
		t.Fatalf("expected an error, got %#v", rows)
	}
	if rows != nil {
		t.Errorf("expected nil rows, got %#v", rows)
	}
}

func TestGetCollectionContentByKeys(t *testing.T) {
	response := `{"rows":[{"sku":"B,2","price":5},{"sku":"A-100","price":19}]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/collections/12/content", url.Values{"keys": {"B,2", "A-100", "missing"}})
		if req.URL.RawQuery != "keys=B%2C2&keys=A-100&keys=missing" {
			t.Errorf("unexpected raw query %q", req.URL.RawQuery)
		}
	})
	defer srv.Close()

	rows, err := api.GetCollectionContent(context.Background(), 12, customerio.CollectionContentOptions{Keys: []string{"B,2", "A-100", "missing"}})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.CollectionRows{Rows: []map[string]any{
		{"sku": "B,2", "price": float64(5)},
		{"sku": "A-100", "price": float64(19)},
	}}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("want %#v got %#v", want, rows)
	}
}

func TestGetCollectionContentPage(t *testing.T) {
	response := `{"rows":[{"sku":"A-101"},{"sku":"A-102"}],"next_cursor":"MS40NTg"}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/collections/12/content", url.Values{"cursor": {"MC4x"}, "limit": {"2"}})
	})
	defer srv.Close()

	rows, err := api.GetCollectionContent(context.Background(), 12, customerio.CollectionContentOptions{Cursor: "MC4x", Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.CollectionRows{Rows: []map[string]any{{"sku": "A-101"}, {"sku": "A-102"}}, NextCursor: "MS40NTg"}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("want %#v got %#v", want, rows)
	}
}

// largeCollectionRow returns row i of a large collection as one JSON object
// of exactly 1023 bytes, so a row and its newline take 1 KiB.
func largeCollectionRow(i int) string {
	head := fmt.Sprintf(`{"sku":"A-%06d","pad":"`, i)
	return head + strings.Repeat("x", 1023-len(head)-2) + `"}`
}

// largeCollectionLines returns n rows as JSON Lines, n KiB in all.
func largeCollectionLines(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString(largeCollectionRow(i))
		b.WriteByte('\n')
	}
	return b.String()
}

// largeCollectionPage returns n rows as the JSON object of a page or a read
// by key, with the cursor after the rows.
func largeCollectionPage(n int, cursor string) string {
	rows := make([]string, n)
	for i := range rows {
		rows[i] = largeCollectionRow(i)
	}
	return `{"rows":[` + strings.Join(rows, ",") + `],"next_cursor":"` + cursor + `"}`
}

func checkLargeCollectionRows(t *testing.T, rows *customerio.CollectionRows, n int, cursor string) {
	t.Helper()
	if len(rows.Rows) != n {
		t.Fatalf("want %d rows, got %d", n, len(rows.Rows))
	}
	for _, i := range []int{0, n / 2, n - 1} {
		if want := fmt.Sprintf("A-%06d", i); rows.Rows[i]["sku"] != want {
			t.Errorf("row %d: want sku %q, got %v", i, want, rows.Rows[i]["sku"])
		}
	}
	if rows.NextCursor != cursor {
		t.Errorf("want NextCursor %q, got %q", cursor, rows.NextCursor)
	}
}

// A whole collection read can be far larger than 1 MiB; every row comes back.
func TestGetCollectionContentWholeLargerThan1MiB(t *testing.T) {
	const n = 3 << 10 // 3 MiB of rows
	api, srv := broadcastReadServer(t, http.StatusOK, largeCollectionLines(n), nil)
	defer srv.Close()

	rows, err := api.GetCollectionContent(context.Background(), 12, customerio.CollectionContentOptions{})
	if err != nil {
		t.Fatal(err)
	}
	checkLargeCollectionRows(t, rows, n, "")
}

// A page, or a read by key, can hold up to 4 MB of rows.
func TestGetCollectionContentObjectLargerThan1MiB(t *testing.T) {
	const n = 3 << 10
	for name, tc := range map[string]struct {
		opts   customerio.CollectionContentOptions
		cursor string
	}{
		"page":   {opts: customerio.CollectionContentOptions{Limit: 1000}, cursor: "MS40NTg"},
		"by key": {opts: customerio.CollectionContentOptions{Keys: []string{"A-000000", "A-000001"}}},
	} {
		t.Run(name, func(t *testing.T) {
			api, srv := broadcastReadServer(t, http.StatusOK, largeCollectionPage(n, tc.cursor), nil)
			defer srv.Close()

			rows, err := api.GetCollectionContent(context.Background(), 12, tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			checkLargeCollectionRows(t, rows, n, tc.cursor)
		})
	}
}

// A body past the read bound is an error, never the rows that fit.
func TestGetCollectionContentTooLarge(t *testing.T) {
	const n = 33 << 10 // 33 MiB of rows, past the 32 MiB bound
	for name, tc := range map[string]struct {
		body string
		opts customerio.CollectionContentOptions
	}{
		"whole": {body: largeCollectionLines(n)},
		"page":  {body: largeCollectionPage(n, "MS40NTg"), opts: customerio.CollectionContentOptions{Limit: 1000}},
	} {
		t.Run(name, func(t *testing.T) {
			api, srv := broadcastReadServer(t, http.StatusOK, tc.body, nil)
			defer srv.Close()

			rows, err := api.GetCollectionContent(context.Background(), 12, tc.opts)
			if err == nil {
				t.Fatalf("expected an error, got %d rows", len(rows.Rows))
			}
			if rows != nil {
				t.Errorf("expected nil rows, got %d rows", len(rows.Rows))
			}
		})
	}
}

func TestGetCollectionContentErrors(t *testing.T) {
	for name, opts := range map[string]customerio.CollectionContentOptions{
		"whole": {},
		"page":  {Limit: 2},
	} {
		t.Run(name, func(t *testing.T) {
			api, srv := broadcastReadServer(t, http.StatusNotFound, testNotFound, nil)
			defer srv.Close()

			rows, err := api.GetCollectionContent(context.Background(), 12, opts)
			checkStatusError(t, err, http.StatusNotFound)
			if rows != nil {
				t.Errorf("expected nil rows, got %#v", rows)
			}
		})
	}
}

func TestGetCollectionWrite(t *testing.T) {
	response := `{"write":{"id":"01JD/8X4","state":"failed","code":"items","message":"item 1 (\"A-100\"): duplicate-key","items":[{"index":1,"key":"A-100","code":"duplicate-key"},{"index":2,"code":"missing-key"}]}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/collections/12/writes/01JD%2F8X4", nil)
	})
	defer srv.Close()

	write, err := api.GetCollectionWrite(context.Background(), 12, "01JD/8X4")
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.CollectionWrite{
		ID:      "01JD/8X4",
		State:   "failed",
		Code:    "items",
		Message: `item 1 ("A-100"): duplicate-key`,
		Items: []customerio.CollectionWriteItem{
			{Index: 1, Key: "A-100", Code: "duplicate-key"},
			{Index: 2, Code: "missing-key"},
		},
	}
	if !reflect.DeepEqual(write, want) {
		t.Errorf("want %#v got %#v", want, write)
	}
}

func TestGetCollectionWriteNotFound(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, testNotFound, nil)
	defer srv.Close()

	write, err := api.GetCollectionWrite(context.Background(), 12, "nope")
	checkStatusError(t, err, http.StatusNotFound)
	if write != nil {
		t.Errorf("expected nil write, got %#v", write)
	}
}

func TestGetCollectionSync(t *testing.T) {
	response := `{"sync":{"collection_id":12,"source_id":"01JD8X4Q","prefix":"daily/","poll_hours":1,"state":"failed",` +
		`"last_file":{"path":"daily/2026-11-02.csv","version":"1793630000123456","applied_at":"2026-11-02T15:31:31Z"},` +
		`"last_error":{"message":"could not read daily/2026-11-03.csv","at":"2026-11-03T15:31:31Z"},` +
		`"next_run_at":"2026-11-03T16:31:31Z","created_at":"2026-11-02T15:00:00Z","updated_at":"2026-11-03T15:31:31Z"}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/collections/12/sync", nil)
	})
	defer srv.Close()

	sync, err := api.GetCollectionSync(context.Background(), 12)
	if err != nil {
		t.Fatal(err)
	}
	at := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	applied, next := at("2026-11-02T15:31:31Z"), at("2026-11-03T16:31:31Z")
	want := &customerio.CollectionSync{
		CollectionID: 12,
		SourceID:     "01JD8X4Q",
		Prefix:       "daily/",
		PollHours:    1,
		State:        "failed",
		LastFile:     &customerio.CollectionSyncFile{Path: "daily/2026-11-02.csv", Version: "1793630000123456", AppliedAt: &applied},
		LastError:    &customerio.CollectionSyncFailure{Message: "could not read daily/2026-11-03.csv", At: at("2026-11-03T15:31:31Z")},
		NextRunAt:    &next,
		CreatedAt:    at("2026-11-02T15:00:00Z"),
		UpdatedAt:    at("2026-11-03T15:31:31Z"),
	}
	if !reflect.DeepEqual(sync, want) {
		t.Errorf("want %#v got %#v", want, sync)
	}
}

func TestGetCollectionSyncNotFound(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, testNotFound, nil)
	defer srv.Close()

	sync, err := api.GetCollectionSync(context.Background(), 12)
	checkStatusError(t, err, http.StatusNotFound)
	if sync != nil {
		t.Errorf("expected nil sync, got %#v", sync)
	}
}

func TestGetCollectionSyncRejects(t *testing.T) {
	response := `{"rejects":[{"file":"daily/2026-11-02.csv","row":17,"key":"A-100","code":"duplicate-key","file_version":"1793630000123456","created_at":"2026-11-02T15:31:31Z"},{"file":"daily/2026-11-02.csv","row":18,"code":"missing-key","created_at":"2026-11-02T15:31:31Z"}],"next_cursor":"Mi4x"}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/collections/12/sync/rejects", url.Values{"cursor": {"MS4x"}, "limit": {"2"}})
	})
	defer srv.Close()

	page, err := api.GetCollectionSyncRejects(context.Background(), 12, customerio.CollectionSyncRejectsOptions{Cursor: "MS4x", Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	created := time.Date(2026, 11, 2, 15, 31, 31, 0, time.UTC)
	want := &customerio.CollectionSyncRejectPage{
		Rejects: []customerio.CollectionSyncReject{
			{File: "daily/2026-11-02.csv", Row: 17, Key: "A-100", Code: "duplicate-key", FileVersion: "1793630000123456", CreatedAt: created},
			{File: "daily/2026-11-02.csv", Row: 18, Code: "missing-key", CreatedAt: created},
		},
		NextCursor: "Mi4x",
	}
	if len(page.Rejects) != 2 || page.NextCursor != want.NextCursor {
		t.Fatalf("want %#v got %#v", want, page)
	}
	for i := range want.Rejects {
		got, w := page.Rejects[i], want.Rejects[i]
		if !got.CreatedAt.Equal(w.CreatedAt) {
			t.Errorf("reject %d: want created_at %v got %v", i, w.CreatedAt, got.CreatedAt)
		}
		got.CreatedAt, w.CreatedAt = time.Time{}, time.Time{}
		if !reflect.DeepEqual(got, w) {
			t.Errorf("reject %d: want %#v got %#v", i, w, got)
		}
	}
}

func TestGetCollectionSyncRejectsDefaults(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"rejects":[]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/collections/12/sync/rejects", nil)
	})
	defer srv.Close()

	page, err := api.GetCollectionSyncRejects(context.Background(), 12, customerio.CollectionSyncRejectsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rejects) != 0 || page.NextCursor != "" {
		t.Errorf("expected an empty last page, got %#v", page)
	}
}

func TestGetCollectionSyncRejectsNotFound(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, testNotFound, nil)
	defer srv.Close()

	page, err := api.GetCollectionSyncRejects(context.Background(), 12, customerio.CollectionSyncRejectsOptions{})
	checkStatusError(t, err, http.StatusNotFound)
	if page != nil {
		t.Errorf("expected nil page, got %#v", page)
	}
}

const testCollectionSource = `{"id":"01JD/8X4Q","name":"exports","provider":"s3","bucket":"acme-exports","prefix":"imports","region":"us-east-1","created_at":"2026-11-02T15:31:31Z","updated_at":"2026-11-02T15:31:31Z"}`

func checkCollectionSource(t *testing.T, s customerio.CollectionSource) {
	t.Helper()
	at := time.Date(2026, 11, 2, 15, 31, 31, 0, time.UTC)
	if !s.CreatedAt.Equal(at) || !s.UpdatedAt.Equal(at) {
		t.Errorf("unexpected times: %v %v", s.CreatedAt, s.UpdatedAt)
	}
	s.CreatedAt, s.UpdatedAt = time.Time{}, time.Time{}
	want := customerio.CollectionSource{ID: "01JD/8X4Q", Name: "exports", Provider: "s3", Bucket: "acme-exports", Prefix: "imports", Region: "us-east-1"}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("want %#v got %#v", want, s)
	}
}

func TestListCollectionSources(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"sources":[`+testCollectionSource+`]}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/collections/sources", nil)
	})
	defer srv.Close()

	sources, err := api.ListCollectionSources(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 1 {
		t.Fatalf("expected 1 source, got %#v", sources)
	}
	checkCollectionSource(t, sources[0])
}

func TestListCollectionSourcesEmpty(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"sources":[]}`, nil)
	defer srv.Close()

	sources, err := api.ListCollectionSources(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 0 {
		t.Errorf("expected no sources, got %#v", sources)
	}
}

func TestGetCollectionSource(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"source":`+testCollectionSource+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/collections/sources/01JD%2F8X4Q", nil)
	})
	defer srv.Close()

	source, err := api.GetCollectionSource(context.Background(), "01JD/8X4Q")
	if err != nil {
		t.Fatal(err)
	}
	checkCollectionSource(t, *source)
}

func TestGetCollectionSourceNotFound(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, testNotFound, nil)
	defer srv.Close()

	source, err := api.GetCollectionSource(context.Background(), "nope")
	checkStatusError(t, err, http.StatusNotFound)
	if source != nil {
		t.Errorf("expected nil source, got %#v", source)
	}
}
