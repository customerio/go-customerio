package customerio_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const (
	testAssetFile   = `{"id":12,"name":"banner.png","parent_folder_id":3,"path":"https://example.com/images/banner.png","size":2048,"created":1773856017,"updated":1773856018}`
	testAssetFolder = `{"id":3,"name":"Banners","parent_folder_id":null,"created":1773856010,"updated":1773856011}`
)

func checkTestAssetFile(t *testing.T, a *customerio.AssetFile) {
	t.Helper()
	if a == nil {
		t.Fatal("expected a file")
	}
	if a.ID != 12 || a.Name != "banner.png" || a.Path != "https://example.com/images/banner.png" || a.Size != 2048 || a.Created != 1773856017 || a.Updated != 1773856018 {
		t.Errorf("unexpected file: %#v", a)
	}
	if a.ParentFolderID == nil || *a.ParentFolderID != 3 {
		t.Errorf("expected parent folder 3, got %v", a.ParentFolderID)
	}
}

func checkTestAssetFolder(t *testing.T, f *customerio.AssetFolder) {
	t.Helper()
	if f == nil {
		t.Fatal("expected a folder")
	}
	if f.ID != 3 || f.Name != "Banners" || f.Created != 1773856010 || f.Updated != 1773856011 {
		t.Errorf("unexpected folder: %#v", f)
	}
	if f.ParentFolderID != nil {
		t.Errorf("expected no parent folder, got %d", *f.ParentFolderID)
	}
}

// expectAssetCall checks the method, path and auth header of an asset call.
func expectAssetCall(t *testing.T, req *http.Request, method, path string) {
	t.Helper()
	if req.Method != method {
		t.Errorf("expected %s, got %s", method, req.Method)
	}
	if req.URL.EscapedPath() != path {
		t.Errorf("expected %s, got %s", path, req.URL.EscapedPath())
	}
	if got := req.Header.Get("Authorization"); got != "Bearer myKey" {
		t.Errorf("expected Authorization %q, got %q", "Bearer myKey", got)
	}
}

func TestAssetsRejectInvalidParams(t *testing.T) {
	api, srv := importServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()

	for _, id := range []int{0, -1} {
		_, err := api.GetAsset(ctx, id)
		checkParamError(t, err, "assetID")
		checkParamError(t, api.UpdateAsset(ctx, id, &customerio.UpdateAssetRequest{Name: "a.png"}), "assetID")
		checkParamError(t, api.DeleteAsset(ctx, id), "assetID")
		_, err = api.GetAssetFolder(ctx, id)
		checkParamError(t, err, "folderID")
		checkParamError(t, api.UpdateAssetFolder(ctx, id, &customerio.UpdateAssetFolderRequest{Name: "a"}), "folderID")
		checkParamError(t, api.DeleteAssetFolder(ctx, id), "folderID")
	}

	file, err := api.CreateAsset(ctx, nil)
	checkParamError(t, err, "req")
	if file != nil {
		t.Errorf("expected no file, got %#v", file)
	}
	_, err = api.CreateAsset(ctx, &customerio.CreateAssetRequest{Filename: "a.png"})
	checkParamError(t, err, "Data")
	_, err = api.CreateAsset(ctx, &customerio.CreateAssetRequest{Data: strings.NewReader("x")})
	checkParamError(t, err, "Filename")

	checkParamError(t, api.UpdateAsset(ctx, 12, nil), "req")
	checkParamError(t, api.UpdateAsset(ctx, 12, &customerio.UpdateAssetRequest{}), "req")
	checkParamError(t, api.UpdateAssetFolder(ctx, 3, nil), "req")
	checkParamError(t, api.UpdateAssetFolder(ctx, 3, &customerio.UpdateAssetFolderRequest{}), "req")

	folder, err := api.CreateAssetFolder(ctx, nil)
	checkParamError(t, err, "req")
	if folder != nil {
		t.Errorf("expected no folder, got %#v", folder)
	}
	for _, blank := range []string{"", "  "} {
		_, err = api.CreateAssetFolder(ctx, &customerio.CreateAssetFolderRequest{Name: blank})
		checkParamError(t, err, "Name")
	}
}

func TestListAssets(t *testing.T) {
	cases := []struct {
		name  string
		opts  customerio.AssetListOptions
		query url.Values
	}{
		{"defaults", customerio.AssetListOptions{}, nil},
		{"all options", customerio.AssetListOptions{ParentFolderID: 3, DirectDescendantsOnly: true, Page: 2, Limit: 50}, url.Values{
			"parent_folder_id":        {"3"},
			"direct_descendants_only": {"true"},
			"page":                    {"2"},
			"limit":                   {"50"},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api, srv := broadcastReadServer(t, http.StatusOK, `{"assets":[`+testAssetFile+`],"meta":{"pagination":{"page":2,"limit":50,"total":51},"filters":{"parent_folder_id":3,"direct_descendants_only":true}}}`, func(req *http.Request) {
				expectBroadcastGet(t, req, "/v1/assets", tc.query)
			})
			defer srv.Close()

			page, err := api.ListAssets(context.Background(), tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if len(page.Assets) != 1 {
				t.Fatalf("expected 1 file, got %d", len(page.Assets))
			}
			checkTestAssetFile(t, &page.Assets[0])
			if page.Meta.Pagination != (customerio.AssetPagination{Page: 2, Limit: 50, Total: 51}) {
				t.Errorf("unexpected pagination: %#v", page.Meta.Pagination)
			}
			f := page.Meta.Filters
			if f.ParentFolderID == nil || *f.ParentFolderID != 3 || !f.DirectDescendantsOnly {
				t.Errorf("unexpected filters: %#v", f)
			}
		})
	}
}

func TestListAssetFolders(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"folders":[`+testAssetFolder+`],"meta":{"pagination":{"page":1,"limit":1000,"total":1},"filters":{"parent_folder_id":null,"direct_descendants_only":false}}}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/assets/folders", url.Values{"limit": {"10"}})
	})
	defer srv.Close()

	page, err := api.ListAssetFolders(context.Background(), customerio.AssetListOptions{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Folders) != 1 {
		t.Fatalf("expected 1 folder, got %d", len(page.Folders))
	}
	checkTestAssetFolder(t, &page.Folders[0])
	if page.Meta.Pagination.Total != 1 || page.Meta.Filters.ParentFolderID != nil || page.Meta.Filters.DirectDescendantsOnly {
		t.Errorf("unexpected meta: %#v", page.Meta)
	}
}

func TestGetAsset(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"asset":`+testAssetFile+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/assets/files/12", nil)
	})
	defer srv.Close()

	file, err := api.GetAsset(context.Background(), 12)
	if err != nil {
		t.Fatal(err)
	}
	checkTestAssetFile(t, file)
}

func TestGetAssetFolder(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{"folder":`+testAssetFolder+`}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/assets/folders/3", nil)
	})
	defer srv.Close()

	folder, err := api.GetAssetFolder(context.Background(), 3)
	if err != nil {
		t.Fatal(err)
	}
	checkTestAssetFolder(t, folder)
}

func TestAssetReadErrors(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"errors":[{"detail":"asset not found"}]}`, nil)
	defer srv.Close()
	ctx := context.Background()

	file, err := api.GetAsset(ctx, 99)
	checkStatusError(t, err, http.StatusNotFound)
	if file != nil {
		t.Errorf("expected no file, got %#v", file)
	}
	folder, err := api.GetAssetFolder(ctx, 99)
	checkStatusError(t, err, http.StatusNotFound)
	if folder != nil {
		t.Errorf("expected no folder, got %#v", folder)
	}
	_, err = api.ListAssets(ctx, customerio.AssetListOptions{ParentFolderID: 99})
	checkStatusError(t, err, http.StatusNotFound)
	_, err = api.ListAssetFolders(ctx, customerio.AssetListOptions{ParentFolderID: 99})
	checkStatusError(t, err, http.StatusNotFound)
}

// assetUpload is what the test server read from a CreateAsset request.
type assetUpload struct {
	filename    string
	contentType string
	data        string
	fields      map[string]string
}

// readAssetUpload parses a multipart/form-data upload.
func readAssetUpload(t *testing.T, req *http.Request, body []byte) assetUpload {
	t.Helper()
	mediaType, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" {
		t.Fatalf("expected multipart/form-data, got %q (%v)", req.Header.Get("Content-Type"), err)
	}
	got := assetUpload{fields: map[string]string{}}
	r := multipart.NewReader(bytes.NewReader(body), params["boundary"])
	for {
		part, err := r.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(part)
		if err != nil {
			t.Fatal(err)
		}
		if part.FormName() == "file" {
			got.filename = part.FileName()
			got.contentType = part.Header.Get("Content-Type")
			got.data = string(b)
			continue
		}
		got.fields[part.FormName()] = string(b)
	}
	return got
}

func TestCreateAsset(t *testing.T) {
	cases := []struct {
		name string
		req  customerio.CreateAssetRequest
		want assetUpload
	}{
		{
			"type from extension",
			customerio.CreateAssetRequest{Filename: "Banner.PNG"},
			assetUpload{filename: "Banner.PNG", contentType: "image/png", fields: map[string]string{}},
		},
		{
			"every field",
			customerio.CreateAssetRequest{Filename: "scan.bin", ContentType: "application/pdf", Name: "Price list", ParentFolderID: 3},
			assetUpload{filename: "scan.bin", contentType: "application/pdf", fields: map[string]string{"name": "Price list", "parent_folder_id": "3"}},
		},
		{
			"unknown extension",
			customerio.CreateAssetRequest{Filename: "notes"},
			assetUpload{filename: "notes", fields: map[string]string{}},
		},
		{
			"quoted filename",
			customerio.CreateAssetRequest{Filename: `a "b".jpeg`},
			assetUpload{filename: `a "b".jpeg`, contentType: "image/jpeg", fields: map[string]string{}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api, srv := importServer(t, http.StatusOK, `{"asset":`+testAssetFile+`}`, func(req *http.Request, body []byte) {
				expectAssetCall(t, req, "POST", "/v1/assets/files")
				if got := req.Header.Get("User-Agent"); got != customerio.DefaultUserAgent {
					t.Errorf("expected User-Agent %q, got %q", customerio.DefaultUserAgent, got)
				}
				got := readAssetUpload(t, req, body)
				if got.filename != tc.want.filename || got.contentType != tc.want.contentType || got.data != "file bytes" {
					t.Errorf("unexpected file part: %#v", got)
				}
				if len(got.fields) != len(tc.want.fields) {
					t.Errorf("expected fields %v, got %v", tc.want.fields, got.fields)
				}
				for k, v := range tc.want.fields {
					if got.fields[k] != v {
						t.Errorf("expected %s %q, got %q", k, v, got.fields[k])
					}
				}
			})
			defer srv.Close()

			req := tc.req
			req.Data = strings.NewReader("file bytes")
			file, err := api.CreateAsset(context.Background(), &req)
			if err != nil {
				t.Fatal(err)
			}
			checkTestAssetFile(t, file)
		})
	}
}

func TestCreateAssetErrors(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusConflict, http.StatusCreated} {
		api, srv := importServer(t, status, `{"errors":[{"detail":"refused"}]}`, nil)

		file, err := api.CreateAsset(context.Background(), &customerio.CreateAssetRequest{Data: strings.NewReader("x"), Filename: "a.png"})
		checkStatusError(t, err, status)
		if file != nil {
			t.Errorf("expected no file, got %#v", file)
		}
		srv.Close()
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func TestCreateAssetReadError(t *testing.T) {
	api, srv := importServerNeverCalled(t)
	defer srv.Close()

	_, err := api.CreateAsset(context.Background(), &customerio.CreateAssetRequest{Data: errReader{}, Filename: "a.png"})
	if err == nil || err.Error() != "read failed" {
		t.Errorf("expected the read error, got %v", err)
	}
}

func TestCreateAssetFolder(t *testing.T) {
	cases := []struct {
		name string
		req  customerio.CreateAssetFolderRequest
		want string
	}{
		{"root", customerio.CreateAssetFolderRequest{Name: "Banners"}, `{"name":"Banners"}`},
		{"in a folder", customerio.CreateAssetFolderRequest{Name: "Banners", ParentFolderID: 7}, `{"name":"Banners","parent_folder_id":7}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api, srv := importServer(t, http.StatusOK, `{"folder":`+testAssetFolder+`}`, func(req *http.Request, body []byte) {
				expectAssetCall(t, req, "POST", "/v1/assets/folders")
				expectJSONBody(t, req, body, tc.want)
			})
			defer srv.Close()

			req := tc.req
			folder, err := api.CreateAssetFolder(context.Background(), &req)
			if err != nil {
				t.Fatal(err)
			}
			checkTestAssetFolder(t, folder)
		})
	}
}

func TestCreateAssetFolderConflict(t *testing.T) {
	api, srv := importServer(t, http.StatusConflict, `{"errors":[{"detail":"exists"}]}`, nil)
	defer srv.Close()

	folder, err := api.CreateAssetFolder(context.Background(), &customerio.CreateAssetFolderRequest{Name: "Banners"})
	checkStatusError(t, err, http.StatusConflict)
	if folder != nil {
		t.Errorf("expected no folder, got %#v", folder)
	}
}

func TestUpdateAssetAndFolder(t *testing.T) {
	root, folder := 0, 7
	cases := []struct {
		name   string
		update string
		parent *int
		want   string
	}{
		{"rename", "logo.png", nil, `{"name":"logo.png"}`},
		{"move to root", "", &root, `{"parent_folder_id":null}`},
		{"rename and move", "logo.png", &folder, `{"name":"logo.png","parent_folder_id":7}`},
	}
	for _, tc := range cases {
		t.Run("file "+tc.name, func(t *testing.T) {
			api, srv := importServer(t, http.StatusNoContent, ``, func(req *http.Request, body []byte) {
				expectAssetCall(t, req, "PUT", "/v1/assets/files/12")
				expectJSONBody(t, req, body, tc.want)
			})
			defer srv.Close()

			if err := api.UpdateAsset(context.Background(), 12, &customerio.UpdateAssetRequest{Name: tc.update, ParentFolderID: tc.parent}); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("folder "+tc.name, func(t *testing.T) {
			api, srv := importServer(t, http.StatusNoContent, ``, func(req *http.Request, body []byte) {
				expectAssetCall(t, req, "PUT", "/v1/assets/folders/3")
				expectJSONBody(t, req, body, tc.want)
			})
			defer srv.Close()

			if err := api.UpdateAssetFolder(context.Background(), 3, &customerio.UpdateAssetFolderRequest{Name: tc.update, ParentFolderID: tc.parent}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDeleteAssetAndFolder(t *testing.T) {
	for _, status := range []int{http.StatusNoContent, http.StatusOK} {
		api, srv := importServer(t, status, `null`, func(req *http.Request, body []byte) {
			if req.URL.Path == "/v1/assets/files/12" {
				expectAssetCall(t, req, "DELETE", "/v1/assets/files/12")
			} else {
				expectAssetCall(t, req, "DELETE", "/v1/assets/folders/3")
			}
			expectNoBody(t, req, body)
		})

		if err := api.DeleteAsset(context.Background(), 12); err != nil {
			t.Errorf("status %d: %v", status, err)
		}
		if err := api.DeleteAssetFolder(context.Background(), 3); err != nil {
			t.Errorf("status %d: %v", status, err)
		}
		srv.Close()
	}
}

func TestAssetWriteErrors(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"errors":[{"detail":"in use"}]}`, nil)
	defer srv.Close()
	ctx := context.Background()
	name := &customerio.UpdateAssetRequest{Name: "a.png"}

	checkStatusError(t, api.UpdateAsset(ctx, 12, name), http.StatusBadRequest)
	checkStatusError(t, api.UpdateAssetFolder(ctx, 3, &customerio.UpdateAssetFolderRequest{Name: "a"}), http.StatusBadRequest)
	checkStatusError(t, api.DeleteAsset(ctx, 12), http.StatusBadRequest)
	checkStatusError(t, api.DeleteAssetFolder(ctx, 3), http.StatusBadRequest)
}
