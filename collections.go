package customerio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"strconv"
	"time"
)

// Collection describes a collection, without its rows. It is returned by
// ListCollections and GetCollection; read the rows with GetCollectionContent.
type Collection struct {
	// ID identifies the collection.
	ID int `json:"id"`
	// Name is the name of the collection, which is how Liquid refers to it.
	Name string `json:"name"`
	// Schema lists the top-level keys of the collection's rows.
	Schema []string `json:"schema"`
	// Rows is the number of rows in the collection.
	Rows int `json:"rows"`
	// Bytes is the size of the collection in bytes.
	Bytes int `json:"bytes"`
	// CreatedAt and UpdatedAt are unix timestamps in seconds.
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`
	// KeyField is the attribute that holds each row's unique key. It is empty
	// when the collection has no key field.
	KeyField string `json:"key_field,omitempty"`
	// DeleteField is the attribute that marks a row for deletion in a write
	// or a synced file. It is empty when the collection has no delete field.
	DeleteField string `json:"delete_field,omitempty"`
}

// CollectionContentOptions picks the rows GetCollectionContent reads. The zero
// value reads the whole collection. Set Keys to read rows by key, or Limit
// and Cursor to read a page.
type CollectionContentOptions struct {
	// Keys are the keys of the rows to read. The collection needs a key
	// field. The rows come back in the order of Keys, and keys that don't
	// match a row are left out. Each key is sent as its own keys parameter,
	// so a key holding a comma can be read when more than one key is set
	// (the API reads a lone key as a comma-separated list).
	Keys []string
	// Cursor is the NextCursor of the previous page.
	Cursor string
	// Limit is the most rows to return on a page, at most 1000.
	Limit int
}

func (o CollectionContentOptions) values() url.Values {
	q := url.Values{}
	if len(o.Keys) > 0 {
		q["keys"] = append([]string(nil), o.Keys...)
	}
	setCursorPage(q, o.Cursor, o.Limit)
	return q
}

// CollectionRows holds rows of a collection, as returned by
// GetCollectionContent. Each row is a JSON object decoded into a map, so
// numbers are float64, as with the other free-form data in this package.
type CollectionRows struct {
	// Rows holds the rows read.
	Rows []map[string]any `json:"rows"`
	// NextCursor is the Cursor for the next page. It is empty on the last
	// page, on reads by key and on reads of the whole collection.
	NextCursor string `json:"next_cursor,omitempty"`
}

// CollectionWrite is the status of a write submitted to a collection, as
// returned by GetCollectionWrite.
type CollectionWrite struct {
	// ID identifies the write.
	ID string `json:"id"`
	// State is "queued", "applied", "replaced" or "failed". "replaced" means
	// a later replacement of the whole collection ran first, so the
	// collection ends up as if this write ran before it.
	State string `json:"state"`
	// Code explains why a write failed, such as "items", "too-large" or
	// "no-key-field". It is empty unless State is "failed".
	Code string `json:"code,omitempty"`
	// Message is a readable explanation of the failure.
	Message string `json:"message,omitempty"`
	// Items lists up to 500 of the rows rejected by a write that failed with
	// the code "items".
	Items []CollectionWriteItem `json:"items,omitempty"`
}

// CollectionWriteItem is a row that a collection write rejected.
type CollectionWriteItem struct {
	// Index is the row's position in the write, starting at 0.
	Index int `json:"index"`
	// Key is the row's key, if it has one.
	Key string `json:"key,omitempty"`
	// Code is why the row failed, such as "missing-key" or "duplicate-key".
	Code string `json:"code"`
}

// CollectionSync is a collection's sync from a collection source, as returned
// by GetCollectionSync.
type CollectionSync struct {
	// CollectionID identifies the collection the sync loads into.
	CollectionID int `json:"collection_id"`
	// SourceID identifies the collection source the sync reads files from.
	SourceID string `json:"source_id"`
	// Prefix is the folder the sync watches, relative to the source's prefix.
	Prefix string `json:"prefix"`
	// PollHours is how often the folder is checked for new or changed files,
	// in hours.
	PollHours int `json:"poll_hours"`
	// State is "active", or "failed" when the last check stopped at a file
	// that couldn't be loaded; the next check tries that file again.
	State string `json:"state"`
	// LastFile is the last file loaded. It is nil until the first file loads.
	LastFile *CollectionSyncFile `json:"last_file,omitempty"`
	// LastError is the most recent error. It is nil when the sync hasn't had
	// an error.
	LastError *CollectionSyncFailure `json:"last_error,omitempty"`
	// NextRunAt is when the folder is checked next. It is nil when the next
	// check isn't scheduled yet.
	NextRunAt *time.Time `json:"next_run_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// CollectionSyncFile is a file a collection sync loaded.
type CollectionSyncFile struct {
	// Path is the file's path in the bucket.
	Path string `json:"path"`
	// Version is the storage provider's version ID for the file.
	Version string `json:"version,omitempty"`
	// AppliedAt is when the file was loaded.
	AppliedAt *time.Time `json:"applied_at,omitempty"`
}

// CollectionSyncFailure is the most recent error of a collection sync.
type CollectionSyncFailure struct {
	// Message describes the error.
	Message string `json:"message"`
	// At is when the error happened.
	At time.Time `json:"at"`
}

// CollectionSyncRejectsOptions pages GetCollectionSyncRejects. The zero value
// returns the first page with the API's default size.
type CollectionSyncRejectsOptions struct {
	// Cursor is the NextCursor of the previous page.
	Cursor string
	// Limit is the most rejected rows to return on a page, at most 1000.
	Limit int
}

func (o CollectionSyncRejectsOptions) values() url.Values {
	q := url.Values{}
	setCursorPage(q, o.Cursor, o.Limit)
	return q
}

// CollectionSyncRejectPage is one page of the rows a collection sync couldn't
// load, sorted by file and then by row.
type CollectionSyncRejectPage struct {
	// Rejects holds the rejected rows on this page.
	Rejects []CollectionSyncReject `json:"rejects"`
	// NextCursor is the Cursor for the next page. It is empty on the last
	// page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// CollectionSyncReject is a row of a synced file that couldn't be loaded.
type CollectionSyncReject struct {
	// File is the path of the file that held the row.
	File string `json:"file"`
	// Row is the row's position in the file, starting at 1. In a CSV file the
	// header row doesn't count.
	Row int `json:"row"`
	// Key is the row's key, when it has one.
	Key string `json:"key,omitempty"`
	// Code is why the row was rejected, such as "missing-key",
	// "duplicate-key" or "too-large".
	Code string `json:"code"`
	// FileVersion is the storage provider's version ID for the file.
	FileVersion string    `json:"file_version,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// CollectionSource is a cloud storage bucket connected to the workspace as a
// collection source. The API never returns a source's credentials.
type CollectionSource struct {
	// ID identifies the source.
	ID string `json:"id"`
	// Name is the name of the source.
	Name string `json:"name"`
	// Provider is the storage service: "s3", "gcs" or "azure".
	Provider string `json:"provider"`
	// Bucket is the bucket, or for Azure the container.
	Bucket string `json:"bucket"`
	// Prefix is the folder in the bucket the source reads, if any.
	Prefix string `json:"prefix,omitempty"`
	// Region is the AWS region of an S3 bucket.
	Region    string    `json:"region,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ListCollections lists the collections in the workspace by sending a GET to
// /v1/collections.
func (c *APIClient) ListCollections(ctx context.Context) ([]Collection, error) {
	var resp struct {
		Collections []Collection `json:"collections"`
	}
	if err := c.doBroadcastRequest(ctx, "/v1/collections", &resp); err != nil {
		return nil, err
	}
	return resp.Collections, nil
}

// GetCollection reads one collection, without its rows, by sending a GET to
// /v1/collections/{id}.
func (c *APIClient) GetCollection(ctx context.Context, collectionID int) (*Collection, error) {
	if collectionID <= 0 {
		return nil, ParamError{Param: "collectionID"}
	}

	var resp struct {
		Collection Collection `json:"collection"`
	}
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/collections/%d", collectionID), &resp); err != nil {
		return nil, err
	}
	return &resp.Collection, nil
}

// maxCollectionContentBody bounds the body GetCollectionContent reads. A whole
// collection can be far larger than the 1 MiB the other calls read, and a page
// can hold up to 4 MB of rows. A larger body is an error, never cut short.
const maxCollectionContentBody = 32 << 20

// GetCollectionContent reads a collection's rows by sending a GET to
// /v1/collections/{id}/content.
//
// With Keys set it reads those rows, and with Limit or Cursor set it reads a
// page; pass the returned NextCursor as opts.Cursor to read the next page.
// The API answers both with a JSON object holding the rows. With Keys set the
// API ignores Cursor and Limit. Each key is sent as its own keys parameter,
// and the API splits a lone key on commas, so a key holding a comma is read
// as one key only when more than one key is set.
//
// With the zero opts it reads the whole collection, which the API returns as
// JSON Lines, one row per line, rather than as one JSON document.
// GetCollectionContent decodes each line as a row, so the result has the
// same shape as a page, with an empty NextCursor; an empty collection gives
// no rows. The API answers 400 when a collection is too large to read whole:
// page through it instead.
//
// A response body larger than 32 MiB returns an error rather than the rows
// that fit. A workspace can allow collections larger than that, so read a
// very large collection a page at a time (set Limit) rather than whole.
//
// An empty string in opts.Keys returns a ParamError without sending a
// request.
func (c *APIClient) GetCollectionContent(ctx context.Context, collectionID int, opts CollectionContentOptions) (*CollectionRows, error) {
	if collectionID <= 0 {
		return nil, ParamError{Param: "collectionID"}
	}
	for _, key := range opts.Keys {
		if key == "" {
			return nil, ParamError{Param: "Keys"}
		}
	}

	q := opts.values()
	requestPath := withQuery(formatPath("/v1/collections/%d/content", collectionID), q)
	body, err := c.broadcastResponseBody(ctx, "GET", requestPath, nil, false, maxCollectionContentBody)
	if err != nil {
		return nil, err
	}
	if len(q) > 0 {
		var resp CollectionRows
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, err
		}
		return &resp, nil
	}

	rows, err := decodeCollectionRows(body)
	if err != nil {
		return nil, err
	}
	return &CollectionRows{Rows: rows}, nil
}

// GetCollectionWrite reads the status of a write submitted to a collection by
// sending a GET to /v1/collections/{id}/writes/{write_id}. The write ID is
// escaped as one path segment. The API keeps each result for 24 hours and
// answers 404 after that.
func (c *APIClient) GetCollectionWrite(ctx context.Context, collectionID int, writeID string) (*CollectionWrite, error) {
	if collectionID <= 0 {
		return nil, ParamError{Param: "collectionID"}
	}
	if writeID == "" {
		return nil, ParamError{Param: "writeID"}
	}

	var resp struct {
		Write CollectionWrite `json:"write"`
	}
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/collections/%d/writes/%s", collectionID, writeID), &resp); err != nil {
		return nil, err
	}
	return &resp.Write, nil
}

// GetCollectionSync reads a collection's sync by sending a GET to
// /v1/collections/{id}/sync. The API answers 404 when the collection has no
// sync.
func (c *APIClient) GetCollectionSync(ctx context.Context, collectionID int) (*CollectionSync, error) {
	if collectionID <= 0 {
		return nil, ParamError{Param: "collectionID"}
	}

	var resp struct {
		Sync CollectionSync `json:"sync"`
	}
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/collections/%d/sync", collectionID), &resp); err != nil {
		return nil, err
	}
	return &resp.Sync, nil
}

// GetCollectionSyncRejects lists the rows of a collection's synced files that
// couldn't be loaded, one page at a time, by sending a GET to
// /v1/collections/{id}/sync/rejects. Pass the returned NextCursor as
// opts.Cursor to read the next page. The API answers 404 when the collection
// has no sync.
func (c *APIClient) GetCollectionSyncRejects(ctx context.Context, collectionID int, opts CollectionSyncRejectsOptions) (*CollectionSyncRejectPage, error) {
	if collectionID <= 0 {
		return nil, ParamError{Param: "collectionID"}
	}

	var resp CollectionSyncRejectPage
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/collections/%d/sync/rejects", collectionID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListCollectionSources lists the collection sources connected to the
// workspace by sending a GET to /v1/collections/sources.
func (c *APIClient) ListCollectionSources(ctx context.Context) ([]CollectionSource, error) {
	var resp struct {
		Sources []CollectionSource `json:"sources"`
	}
	if err := c.doBroadcastRequest(ctx, "/v1/collections/sources", &resp); err != nil {
		return nil, err
	}
	return resp.Sources, nil
}

// GetCollectionSource reads one collection source by sending a GET to
// /v1/collections/sources/{id}. The source ID is escaped as one path segment.
func (c *APIClient) GetCollectionSource(ctx context.Context, sourceID string) (*CollectionSource, error) {
	if sourceID == "" {
		return nil, ParamError{Param: "sourceID"}
	}

	var resp struct {
		Source CollectionSource `json:"source"`
	}
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/collections/sources/%s", sourceID), &resp); err != nil {
		return nil, err
	}
	return &resp.Source, nil
}

// setCursorPage sets the cursor and limit query parameters when they are set.
func setCursorPage(q url.Values, cursor string, limit int) {
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	if limit != 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
}

// decodeCollectionRows decodes the JSON Lines body of a whole-collection read
// into rows. It reads one JSON value after another, so a body holding a
// single row, or no trailing newline, decodes too. A null value, which is how
// the API answers for an empty collection, is skipped.
func decodeCollectionRows(body []byte) ([]map[string]any, error) {
	rows := []map[string]any{}
	dec := json.NewDecoder(bytes.NewReader(body))
	for {
		var row map[string]any
		err := dec.Decode(&row)
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		if row != nil {
			rows = append(rows, row)
		}
	}
}
