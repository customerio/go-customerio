package customerio

import (
	"context"
	"encoding/json"
)

// CreateCollectionRequest describes a collection to create with
// CreateCollection. Name is required. Send the rows as Data or as a URL to
// download them from, not both; with neither, the collection is created
// empty. Fields left at their zero value are not sent.
type CreateCollectionRequest struct {
	// Name is the required name of the collection, which is how Liquid
	// refers to it.
	Name string `json:"name"`
	// Data holds the rows of the collection, each a JSON object.
	Data []map[string]any `json:"data,omitempty"`
	// URL is a CSV or JSON file of rows to load into the collection. The
	// format is taken from the Content-Type the URL returns, or from the file
	// extension. CSV needs a header row, and every CSV value is read as a
	// string.
	URL string `json:"url,omitempty"`
	// KeyField is the attribute that holds each row's unique key, like
	// "sku". A collection needs one to write, delete or read rows by key.
	// Each row needs a unique, non-empty string or number in it.
	KeyField string `json:"key_field,omitempty"`
	// DeleteField is an attribute that marks a row for deletion, like
	// "deleted". A row that sets it to true (or the text "true", "1" or
	// "yes") is left out of the collection, and in a write or a synced file
	// deletes the row with its key. It can't be the same as KeyField.
	DeleteField string `json:"delete_field,omitempty"`
}

// UpdateCollectionRequest holds the changes UpdateCollection makes to a
// collection. Set any of them; fields left at their zero value are not sent.
// Data and URL replace every row of the collection, and can't both be set.
type UpdateCollectionRequest struct {
	// Name renames the collection. Liquid in active messages that refers to
	// the old name then reads no data.
	Name string `json:"name,omitempty"`
	// Data replaces the collection's rows, each a JSON object.
	Data []map[string]any `json:"data,omitempty"`
	// URL is a CSV or JSON file of rows that replaces the collection's rows,
	// read as CreateCollectionRequest.URL is.
	URL string `json:"url,omitempty"`
	// KeyField sets the attribute that holds each row's unique key. A
	// pointer to an empty string removes it. Nil is not sent.
	KeyField *string `json:"key_field,omitempty"`
	// DeleteField sets the attribute that marks a row for deletion; setting
	// it deletes the rows it already marks. It can't be the same as the key
	// field. A pointer to an empty string removes it. Nil is not sent.
	DeleteField *string `json:"delete_field,omitempty"`
}

// SubmitCollectionWriteRequest holds the rows SubmitCollectionWrite writes to
// a collection by key. Send them one way: Data, a file at a URL, or a file in
// a collection source with SourceID and Path. Fields left at their zero value
// are not sent.
type SubmitCollectionWriteRequest struct {
	// Data holds the rows to write, each a JSON object holding the
	// collection's key field.
	Data []map[string]any `json:"data,omitempty"`
	// URL is the http or https URL of a CSV or JSON file of rows, like a
	// signed URL to a file in your own storage.
	URL string `json:"url,omitempty"`
	// SourceID identifies the collection source that holds the file. It goes
	// with Path.
	SourceID string `json:"source_id,omitempty"`
	// Path is the file's path relative to the source's prefix, like
	// "daily/products.csv", with forward slashes. It goes with SourceID.
	Path string `json:"path,omitempty"`
}

// SetCollectionSyncRequest describes the sync SetCollectionSync gives a
// collection. SourceID is required; the other fields are not sent when left
// at their zero value.
type SetCollectionSyncRequest struct {
	// SourceID identifies the collection source to read files from.
	SourceID string `json:"source_id"`
	// Prefix is the folder to watch, relative to the source's own prefix,
	// like "daily/". Empty watches every file the source can read.
	Prefix string `json:"prefix,omitempty"`
	// PollHours is how often the folder is checked for new or changed files,
	// in hours, from 1 to 24. Zero is not sent, and the API uses 1.
	PollHours int `json:"poll_hours,omitempty"`
}

// CreateCollectionSourceRequest describes a cloud storage bucket to connect
// with CreateCollectionSource. Name, Provider and Credentials are required.
// The API also needs Bucket for "s3" and "gcs", and Region for "s3". Fields
// left at their zero value are not sent.
type CreateCollectionSourceRequest struct {
	// Name is the required name that helps you recognize the source.
	Name string `json:"name"`
	// Provider is the storage service: "s3", "gcs" or "azure".
	Provider string `json:"provider,omitempty"`
	// Bucket is the S3 or Cloud Storage bucket. An "azure" source takes its
	// container from Credentials.SASURL and sends no Bucket.
	Bucket string `json:"bucket,omitempty"`
	// Prefix is a folder in the bucket, like "imports". When set, only files
	// under it are read, and a write's Path is relative to it.
	Prefix string `json:"prefix,omitempty"`
	// Region is the AWS region of an S3 bucket, like "us-east-1".
	Region string `json:"region,omitempty"`
	// Credentials list and read the bucket. The API encrypts them and never
	// returns them.
	Credentials *CollectionSourceCredentials `json:"credentials,omitempty"`
}

// CollectionSourceCredentials are the credentials of a collection source.
// Set the ones its provider needs; the others are not sent.
type CollectionSourceCredentials struct {
	// AccessKeyID is, for "s3", the access key ID of an AWS user that can
	// list and read the bucket.
	AccessKeyID string `json:"access_key_id,omitempty"`
	// SecretAccessKey is, for "s3", the secret access key that goes with
	// AccessKeyID.
	SecretAccessKey string `json:"secret_access_key,omitempty"`
	// ServiceAccountKey is, for "gcs", the JSON key file Google issues for a
	// service account, as a string.
	ServiceAccountKey string `json:"service_account_key,omitempty"`
	// SASURL is, for "azure", a SAS URL for the container on
	// blob.core.windows.net that grants read and list (sp=rl).
	SASURL string `json:"sas_url,omitempty"`
}

// CreateCollection creates a collection by sending a POST to
// /v1/collections, and returns it with its new ID. A create from a URL that
// doesn't finish in time is queued: the API then answers 202 with the
// collection and the write, which GetCollectionWrite reads. The write is nil
// when the API doesn't return one.
func (c *APIClient) CreateCollection(ctx context.Context, req *CreateCollectionRequest) (*Collection, *CollectionWrite, error) {
	if req == nil {
		return nil, nil, ParamError{Param: "req"}
	}
	if req.Name == "" {
		return nil, nil, ParamError{Param: "Name"}
	}

	return c.sendCollectionChange(ctx, "POST", "/v1/collections", req)
}

// UpdateCollection renames a collection, replaces its rows, or changes its
// key field or delete field, by sending a PUT to /v1/collections/{id}, and
// returns the collection.
//
// A change of the key field or the delete field is queued: the API answers
// 202 with the collection as it was before the change and the write, which
// GetCollectionWrite reads to see when the change is done. Sent as they
// already are, the API answers 200 and queues nothing. The write is nil when
// the API doesn't return one.
func (c *APIClient) UpdateCollection(ctx context.Context, collectionID int, req *UpdateCollectionRequest) (*Collection, *CollectionWrite, error) {
	if collectionID <= 0 {
		return nil, nil, ParamError{Param: "collectionID"}
	}
	if req == nil {
		return nil, nil, ParamError{Param: "req"}
	}

	return c.sendCollectionChange(ctx, "PUT", formatPath("/v1/collections/%d", collectionID), req)
}

// DeleteCollection deletes a collection and its rows by sending a DELETE to
// /v1/collections/{id}. The API answers 422 while an automation or broadcast
// queries the collection, an archived one included.
func (c *APIClient) DeleteCollection(ctx context.Context, collectionID int) error {
	if collectionID <= 0 {
		return ParamError{Param: "collectionID"}
	}

	return c.sendBroadcastRequest(ctx, "DELETE", formatPath("/v1/collections/%d", collectionID), nil, nil)
}

// UpdateCollectionContent replaces every row of a collection with rows by
// sending a PUT to /v1/collections/{id}/content, with the rows as a JSON
// array, and returns the collection with its new schema. Include every row
// to keep. An empty, non-nil rows sends [] and leaves the collection with no
// rows; a nil rows returns a ParamError without sending a request.
//
// A replace that doesn't finish in time is queued: the API then answers 202
// with the collection and the write, which GetCollectionWrite reads. The
// write is nil when the API doesn't return one.
func (c *APIClient) UpdateCollectionContent(ctx context.Context, collectionID int, rows []map[string]any) (*Collection, *CollectionWrite, error) {
	if collectionID <= 0 {
		return nil, nil, ParamError{Param: "collectionID"}
	}
	if rows == nil {
		return nil, nil, ParamError{Param: "rows"}
	}

	return c.sendCollectionChange(ctx, "PUT", formatPath("/v1/collections/%d/content", collectionID), rows)
}

// SubmitCollectionWrite writes rows to a collection by key, without
// replacing the others, by sending a POST to /v1/collections/{id}/writes. A
// row whose key exists replaces that row, a new key adds a row, and a row
// that sets the collection's delete field to true deletes the row with its
// key. The collection needs a key field.
//
// The API queues the write and answers 202 with its ID and state; read the
// result with GetCollectionWrite. It answers 422 when it can't queue the
// write.
func (c *APIClient) SubmitCollectionWrite(ctx context.Context, collectionID int, req *SubmitCollectionWriteRequest) (*CollectionWrite, error) {
	if collectionID <= 0 {
		return nil, ParamError{Param: "collectionID"}
	}
	if req == nil {
		return nil, ParamError{Param: "req"}
	}

	body, err := c.broadcastResponseBody(ctx, "POST", formatPath("/v1/collections/%d/writes", collectionID), req, true, 0)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Write CollectionWrite `json:"write"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	return &resp.Write, nil
}

// SetCollectionSync makes a collection load each new or changed file in a
// folder of a collection source, by sending a PUT to
// /v1/collections/{id}/sync, and returns the sync. Rows are saved and
// deleted by key, as SubmitCollectionWrite does, so the collection needs a
// key field. A collection has one sync, and sending it again replaces it:
// changing only PollHours keeps its place, and a different source or Prefix
// starts it over from the first file. The API answers 422 when the
// collection has no key field or the source doesn't exist.
func (c *APIClient) SetCollectionSync(ctx context.Context, collectionID int, req *SetCollectionSyncRequest) (*CollectionSync, error) {
	if collectionID <= 0 {
		return nil, ParamError{Param: "collectionID"}
	}
	if req == nil {
		return nil, ParamError{Param: "req"}
	}
	if req.SourceID == "" {
		return nil, ParamError{Param: "SourceID"}
	}

	var resp struct {
		Sync CollectionSync `json:"sync"`
	}
	if err := c.sendBroadcastRequest(ctx, "PUT", formatPath("/v1/collections/%d/sync", collectionID), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Sync, nil
}

// PollCollectionSync checks a collection's sync folder for new or changed
// files now, instead of at the next scheduled check, by sending a POST with
// no body to /v1/collections/{id}/sync/poll. The API answers 202 without
// waiting for the check, and starts none when one is already running; read
// the result with GetCollectionSync. It answers 404 when the collection has
// no sync.
func (c *APIClient) PollCollectionSync(ctx context.Context, collectionID int) error {
	if collectionID <= 0 {
		return ParamError{Param: "collectionID"}
	}

	return c.sendBroadcastRequest(ctx, "POST", formatPath("/v1/collections/%d/sync/poll", collectionID), nil, nil)
}

// DeleteCollectionSync stops a collection's sync and deletes its rejected
// rows by sending a DELETE to /v1/collections/{id}/sync. The rows the sync
// already loaded stay in the collection. The API answers 404 when the
// collection has no sync.
func (c *APIClient) DeleteCollectionSync(ctx context.Context, collectionID int) error {
	if collectionID <= 0 {
		return ParamError{Param: "collectionID"}
	}

	return c.sendBroadcastRequest(ctx, "DELETE", formatPath("/v1/collections/%d/sync", collectionID), nil, nil)
}

// CreateCollectionSource connects a bucket in Amazon S3, Google Cloud
// Storage or Azure Blob Storage as a collection source by sending a POST to
// /v1/collections/sources, and returns the source, without its credentials.
// Before saving the source, the API lists the bucket under Prefix and reads
// the first file it finds, and answers 422 when it can't.
func (c *APIClient) CreateCollectionSource(ctx context.Context, req *CreateCollectionSourceRequest) (*CollectionSource, error) {
	if req == nil {
		return nil, ParamError{Param: "req"}
	}
	if req.Name == "" {
		return nil, ParamError{Param: "Name"}
	}
	// The API refuses a source without a provider ("provider must be s3, gcs
	// or azure") or without the credentials its provider needs.
	if req.Provider == "" {
		return nil, ParamError{Param: "provider"}
	}
	if req.Credentials == nil || *req.Credentials == (CollectionSourceCredentials{}) {
		return nil, ParamError{Param: "credentials"}
	}

	var resp struct {
		Source CollectionSource `json:"source"`
	}
	if err := c.sendBroadcastRequest(ctx, "POST", "/v1/collections/sources", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Source, nil
}

// CheckCollectionSource checks that a collection source's credentials can
// still read its bucket, with the check the API runs when the source is
// connected, by sending a POST with no body to
// /v1/collections/sources/{id}/check. It returns nil when they can; the API
// answers 422 when they can't. The source ID is escaped as one path segment.
func (c *APIClient) CheckCollectionSource(ctx context.Context, sourceID string) error {
	if sourceID == "" {
		return ParamError{Param: "sourceID"}
	}

	return c.sendBroadcastRequest(ctx, "POST", formatPath("/v1/collections/sources/%s/check", sourceID), nil, nil)
}

// DeleteCollectionSource disconnects a collection source by sending a DELETE
// to /v1/collections/sources/{id}. Collections written from it keep their
// rows; a write queued before the delete fails with the code
// "source-refused", and a sync that reads from it stops with the state
// "failed". The source ID is escaped as one path segment.
func (c *APIClient) DeleteCollectionSource(ctx context.Context, sourceID string) error {
	if sourceID == "" {
		return ParamError{Param: "sourceID"}
	}

	return c.sendBroadcastRequest(ctx, "DELETE", formatPath("/v1/collections/sources/%s", sourceID), nil, nil)
}

// sendCollectionChange sends a call that answers with a collection, and with
// the queued write on a 202, and decodes any 2xx answer. Any other status is
// a *CustomerIOError.
func (c *APIClient) sendCollectionChange(ctx context.Context, verb, requestPath string, payload any) (*Collection, *CollectionWrite, error) {
	body, err := c.broadcastResponseBody(ctx, verb, requestPath, payload, true, 0)
	if err != nil {
		return nil, nil, err
	}
	var resp struct {
		Collection Collection       `json:"collection"`
		Write      *CollectionWrite `json:"write"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, nil, err
	}
	return &resp.Collection, resp.Write, nil
}
