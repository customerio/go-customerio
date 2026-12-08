package customerio

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path"
	"strconv"
	"strings"
)

// AssetFile is a file in the workspace's asset library, like an image used in
// emails. It is returned by ListAssets, GetAsset and CreateAsset.
type AssetFile struct {
	// ID identifies the file.
	ID int `json:"id"`
	// Name is the display name of the file.
	Name string `json:"name"`
	// ParentFolderID is the ID of the folder that holds the file. It is nil
	// when the file is at the root level.
	ParentFolderID *int `json:"parent_folder_id"`
	// Path is the URL or path where the file is hosted.
	Path string `json:"path"`
	// Size is the size of the file in bytes.
	Size int `json:"size"`
	// Created and Updated are unix timestamps in seconds.
	Created int64 `json:"created"`
	Updated int64 `json:"updated"`
}

// AssetFolder is a folder in the workspace's asset library. It is returned by
// ListAssetFolders, GetAssetFolder and CreateAssetFolder.
type AssetFolder struct {
	// ID identifies the folder.
	ID int `json:"id"`
	// Name is the display name of the folder, unique among the folders in
	// the same parent folder.
	Name string `json:"name"`
	// ParentFolderID is the ID of the folder that holds this one. It is nil
	// when the folder is at the root level.
	ParentFolderID *int `json:"parent_folder_id"`
	// Created and Updated are unix timestamps in seconds.
	Created int64 `json:"created"`
	Updated int64 `json:"updated"`
}

// AssetListOptions filters and pages ListAssets and ListAssetFolders. The zero
// value reads the first page of everything in the library, at the API's
// default page size of 1000. Fields left at their zero value are not sent.
type AssetListOptions struct {
	// ParentFolderID lists what is in this folder and its subfolders. Zero
	// targets the root level.
	ParentFolderID int
	// DirectDescendantsOnly lists only what is directly in the parent
	// folder (or at the root level), not in its subfolders.
	DirectDescendantsOnly bool
	// Page is the 1-based page to read.
	Page int
	// Limit is the most results on a page, from 1 to 10000.
	Limit int
}

func (o AssetListOptions) values() url.Values {
	q := url.Values{}
	if o.ParentFolderID != 0 {
		q.Set("parent_folder_id", strconv.Itoa(o.ParentFolderID))
	}
	if o.DirectDescendantsOnly {
		q.Set("direct_descendants_only", "true")
	}
	if o.Page != 0 {
		q.Set("page", strconv.Itoa(o.Page))
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	return q
}

// AssetListMeta describes a page of ListAssets or ListAssetFolders results.
type AssetListMeta struct {
	// Pagination holds the page, the page size and the total number of
	// results across all pages.
	Pagination AssetPagination `json:"pagination"`
	// Filters holds the filters the API applied.
	Filters AssetListFilters `json:"filters"`
}

// AssetPagination is the pagination of a page of asset list results.
type AssetPagination struct {
	// Page is the current page number.
	Page int `json:"page"`
	// Limit is the most results on a page.
	Limit int `json:"limit"`
	// Total is the number of matching results across all pages.
	Total int `json:"total"`
}

// AssetListFilters are the filters the API applied to an asset list.
type AssetListFilters struct {
	// ParentFolderID is the parent folder filter, or nil when the list was
	// not filtered by a parent folder.
	ParentFolderID *int `json:"parent_folder_id"`
	// DirectDescendantsOnly reports whether the list was limited to direct
	// children.
	DirectDescendantsOnly bool `json:"direct_descendants_only"`
}

// AssetPage is a page of files returned by ListAssets.
type AssetPage struct {
	// Assets are the files on this page.
	Assets []AssetFile `json:"assets"`
	// Meta holds the pagination and the filters applied.
	Meta AssetListMeta `json:"meta"`
}

// AssetFolderPage is a page of folders returned by ListAssetFolders.
type AssetFolderPage struct {
	// Folders are the folders on this page.
	Folders []AssetFolder `json:"folders"`
	// Meta holds the pagination and the filters applied.
	Meta AssetListMeta `json:"meta"`
}

// CreateAssetRequest is the file CreateAsset uploads. Data and Filename are
// required. The API accepts BMP, JPEG, PNG and GIF images and PDF files of up
// to 2 MB, and images of at most 4096px on a side.
type CreateAssetRequest struct {
	// Data is the content of the file. CreateAsset reads it to the end.
	Data io.Reader
	// Filename is the name of the uploaded file. It is also the asset's name
	// when Name is empty, and gives the content type when ContentType is
	// empty.
	Filename string
	// ContentType is the MIME type of the file, like "image/png". When empty,
	// it is taken from the extension of Filename (.bmp, .jpg, .jpeg, .png,
	// .gif or .pdf).
	ContentType string
	// Name is the asset's display name. When empty, the API uses Filename.
	Name string
	// ParentFolderID is the folder to put the file in. Zero puts it at the
	// root level.
	ParentFolderID int
}

// UpdateAssetRequest holds the changes UpdateAsset makes to a file. Set at
// least one of them. The content of the file can't be changed.
type UpdateAssetRequest struct {
	// Name is the file's new display name. Empty is not sent.
	Name string
	// ParentFolderID moves the file into this folder. A pointer to 0 moves it
	// to the root level, sent as null. Nil is not sent.
	ParentFolderID *int
}

// CreateAssetFolderRequest describes a folder to create with
// CreateAssetFolder. Name is required.
type CreateAssetFolderRequest struct {
	// Name is the required display name of the folder. It must be unique
	// among the folders in the same parent folder.
	Name string `json:"name"`
	// ParentFolderID is the folder to create the folder in. Zero creates it
	// at the root level, and is not sent.
	ParentFolderID int `json:"parent_folder_id,omitempty"`
}

// UpdateAssetFolderRequest holds the changes UpdateAssetFolder makes to a
// folder. Set at least one of them.
type UpdateAssetFolderRequest struct {
	// Name is the folder's new display name. Empty is not sent.
	Name string
	// ParentFolderID moves the folder into this folder, which can't be the
	// folder itself or one of its subfolders. A pointer to 0 moves it to the
	// root level, sent as null. Nil is not sent.
	ParentFolderID *int
}

// assetContentTypes maps the file extensions the asset library accepts to
// their MIME types.
var assetContentTypes = map[string]string{
	".bmp":  "image/bmp",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".pdf":  "application/pdf",
}

// ListAssets lists the files in the asset library, one page at a time, by
// sending a GET to /v1/assets. Increase opts.Page until a page has fewer
// than its limit of files, or use Meta.Pagination.Total.
func (c *APIClient) ListAssets(ctx context.Context, opts AssetListOptions) (*AssetPage, error) {
	var resp AssetPage
	if err := c.doBroadcastRequest(ctx, withQuery("/v1/assets", opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetAsset reads one file by sending a GET to /v1/assets/files/{id}. For a
// folder's ID the API answers with a 404, returned as a *CustomerIOError.
func (c *APIClient) GetAsset(ctx context.Context, assetID int) (*AssetFile, error) {
	if assetID <= 0 {
		return nil, ParamError{Param: "assetID"}
	}

	var resp assetFileEnvelope
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/assets/files/%d", assetID), &resp); err != nil {
		return nil, err
	}
	return &resp.Asset, nil
}

// CreateAsset uploads a file to the asset library by sending a
// multipart/form-data POST to /v1/assets/files, and returns the new file.
// If a file with that name is already in the folder, the API answers with a
// 409, returned as a *CustomerIOError.
func (c *APIClient) CreateAsset(ctx context.Context, req *CreateAssetRequest) (*AssetFile, error) {
	if req == nil {
		return nil, ParamError{Param: "req"}
	}
	if req.Data == nil {
		return nil, ParamError{Param: "Data"}
	}
	if req.Filename == "" {
		return nil, ParamError{Param: "Filename"}
	}

	body, contentType, err := req.form()
	if err != nil {
		return nil, err
	}

	respBody, statusCode, err := c.postMultipart(ctx, "/v1/assets/files", contentType, body)
	if err != nil {
		return nil, err
	}
	if statusCode != http.StatusOK {
		return nil, &CustomerIOError{
			status: statusCode,
			url:    c.URL + "/v1/assets/files",
			body:   respBody,
		}
	}

	var resp assetFileEnvelope
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, err
	}
	return &resp.Asset, nil
}

// UpdateAsset renames a file or moves it to another folder by sending a PUT
// to /v1/assets/files/{id}. The API answers with no body.
func (c *APIClient) UpdateAsset(ctx context.Context, assetID int, req *UpdateAssetRequest) error {
	if assetID <= 0 {
		return ParamError{Param: "assetID"}
	}
	if req == nil || (req.Name == "" && req.ParentFolderID == nil) {
		return ParamError{Param: "req"}
	}

	return c.sendBroadcastRequest(ctx, "PUT", formatPath("/v1/assets/files/%d", assetID), assetUpdateBody(req.Name, req.ParentFolderID), nil)
}

// DeleteAsset deletes a file from the asset library by sending a DELETE to
// /v1/assets/files/{id}. The API answers with no body. A file that is in use
// can't be deleted: the API answers with a 400, returned as a
// *CustomerIOError.
func (c *APIClient) DeleteAsset(ctx context.Context, assetID int) error {
	if assetID <= 0 {
		return ParamError{Param: "assetID"}
	}

	return c.sendBroadcastRequest(ctx, "DELETE", formatPath("/v1/assets/files/%d", assetID), nil, nil)
}

// ListAssetFolders lists the folders in the asset library, one page at a
// time, by sending a GET to /v1/assets/folders.
func (c *APIClient) ListAssetFolders(ctx context.Context, opts AssetListOptions) (*AssetFolderPage, error) {
	var resp AssetFolderPage
	if err := c.doBroadcastRequest(ctx, withQuery("/v1/assets/folders", opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetAssetFolder reads one folder by sending a GET to
// /v1/assets/folders/{id}.
func (c *APIClient) GetAssetFolder(ctx context.Context, folderID int) (*AssetFolder, error) {
	if folderID <= 0 {
		return nil, ParamError{Param: "folderID"}
	}

	var resp assetFolderEnvelope
	if err := c.doBroadcastRequest(ctx, formatPath("/v1/assets/folders/%d", folderID), &resp); err != nil {
		return nil, err
	}
	return &resp.Folder, nil
}

// CreateAssetFolder creates a folder in the asset library by sending a POST
// to /v1/assets/folders, and returns the new folder. If a folder with that
// name is already in the parent folder, the API answers with a 409, returned
// as a *CustomerIOError.
func (c *APIClient) CreateAssetFolder(ctx context.Context, req *CreateAssetFolderRequest) (*AssetFolder, error) {
	if req == nil {
		return nil, ParamError{Param: "req"}
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, ParamError{Param: "Name"}
	}

	var resp assetFolderEnvelope
	if err := c.sendBroadcastRequest(ctx, "POST", "/v1/assets/folders", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Folder, nil
}

// UpdateAssetFolder renames a folder or moves it into another folder by
// sending a PUT to /v1/assets/folders/{id}. The API answers with no body.
func (c *APIClient) UpdateAssetFolder(ctx context.Context, folderID int, req *UpdateAssetFolderRequest) error {
	if folderID <= 0 {
		return ParamError{Param: "folderID"}
	}
	if req == nil || (req.Name == "" && req.ParentFolderID == nil) {
		return ParamError{Param: "req"}
	}

	return c.sendBroadcastRequest(ctx, "PUT", formatPath("/v1/assets/folders/%d", folderID), assetUpdateBody(req.Name, req.ParentFolderID), nil)
}

// DeleteAssetFolder deletes a folder from the asset library by sending a
// DELETE to /v1/assets/folders/{id}. Only an empty folder can be deleted:
// for a folder that still holds files or folders the API answers with a 400,
// returned as a *CustomerIOError.
func (c *APIClient) DeleteAssetFolder(ctx context.Context, folderID int) error {
	if folderID <= 0 {
		return ParamError{Param: "folderID"}
	}

	return c.sendBroadcastRequest(ctx, "DELETE", formatPath("/v1/assets/folders/%d", folderID), nil, nil)
}

// assetFileEnvelope is the wire shape of a single file in a response.
type assetFileEnvelope struct {
	Asset AssetFile `json:"asset"`
}

// assetFolderEnvelope is the wire shape of a single folder in a response.
type assetFolderEnvelope struct {
	Folder AssetFolder `json:"folder"`
}

// assetUpdateBody is the JSON body of UpdateAsset and UpdateAssetFolder: an
// empty name is left out, a nil parent is left out, and a parent of 0 is sent
// as null, which moves the file or folder to the root level.
func assetUpdateBody(name string, parentFolderID *int) map[string]any {
	body := map[string]any{}
	if name != "" {
		body["name"] = name
	}
	if parentFolderID != nil {
		if *parentFolderID == 0 {
			body["parent_folder_id"] = nil
		} else {
			body["parent_folder_id"] = *parentFolderID
		}
	}
	return body
}

// quoteEscaper escapes a value for a quoted Content-Disposition parameter, as
// mime/multipart does.
var quoteEscaper = strings.NewReplacer("\\", "\\\\", `"`, "\\\"")

// form returns the multipart/form-data body of the upload and its content
// type, with the file part's Content-Type set from ContentType or the
// extension of Filename.
func (r *CreateAssetRequest) form() ([]byte, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, quoteEscaper.Replace(r.Filename)))
	contentType := r.ContentType
	if contentType == "" {
		contentType = assetContentTypes[strings.ToLower(path.Ext(r.Filename))]
	}
	if contentType != "" {
		header.Set("Content-Type", contentType)
	}
	part, err := w.CreatePart(header)
	if err != nil {
		return nil, "", err
	}
	if _, err := io.Copy(part, r.Data); err != nil {
		return nil, "", err
	}

	if r.Name != "" {
		if err := w.WriteField("name", r.Name); err != nil {
			return nil, "", err
		}
	}
	if r.ParentFolderID != 0 {
		if err := w.WriteField("parent_folder_id", strconv.Itoa(r.ParentFolderID)); err != nil {
			return nil, "", err
		}
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), w.FormDataContentType(), nil
}

// postMultipart sends a POST with a ready-made body and content type, with
// the client's auth and user agent, and returns the first 1 MiB of the
// response body, as doRequest does for JSON calls.
func (c *APIClient) postMultipart(ctx context.Context, requestPath, contentType string, body []byte) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", c.URL+requestPath, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("Authorization", "Bearer "+c.Key)

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, 0, err
	}
	return respBody, resp.StatusCode, nil
}
