package web

import (
	"archive/zip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gtsteffaniak/filebrowser/backend/internal/archiveview"
	"github.com/gtsteffaniak/filebrowser/backend/internal/database/users"
)

func writeZipOf(t *testing.T, path string, files ...string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for _, name := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write([]byte("<b>content</b>")); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}

func archiveViewRequest(t *testing.T, fn handleFunc, d *Context, params map[string]string) (*httptest.ResponseRecorder, int, error) {
	t.Helper()
	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	rec := httptest.NewRecorder()
	status, err := fn(rec, httptest.NewRequest(http.MethodGet, "/api/resources/view/archive?"+q.Encode(), nil), d)
	if err == nil && status == 0 {
		status = rec.Code
	}
	return rec, status, err
}

func TestArchiveViewHandlers(t *testing.T) {
	root, user := setupUploadHTTPTest(t)
	writeZipOf(t, filepath.Join(root, "a.zip"), "docs/page.html", "b.txt")
	if err := os.WriteFile(filepath.Join(root, "plain.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	setPerms := func(view, download bool) {
		perms := users.SourceFilePermissions{View: view, Download: download, Modify: true}
		user.BackendScopes[0].Permissions = perms
		user.BackendSourcePermissions[root] = perms
	}
	setPerms(true, true)
	d := &Context{User: user}

	rec, status, err := archiveViewRequest(t, archiveListHandler, d, map[string]string{"source": "uploads", "path": "/a.zip"})
	if err != nil || status != http.StatusOK {
		t.Fatalf("list: %d, %v", status, err)
	}
	var listing archiveview.Listing
	if err := json.Unmarshal(rec.Body.Bytes(), &listing); err != nil {
		t.Fatal(err)
	}
	if len(listing.Entries) != 2 || listing.Entries[0].Path != "docs/page.html" {
		t.Fatalf("listing: %+v", listing)
	}

	file := map[string]string{"source": "uploads", "path": "/a.zip", "entry": "0"}
	rec, status, err = archiveViewRequest(t, archiveFileHandler, d, file)
	if err != nil || status != http.StatusOK || rec.Body.String() != "<b>content</b>" {
		t.Fatalf("download: %d, %v, %q", status, err, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Disposition"); !strings.HasPrefix(got, `attachment; filename="page.html"`) {
		t.Errorf("disposition: %s", got)
	}

	// HTML from an archive must never run in the page's origin
	file["inline"] = "true"
	rec, _, err = archiveViewRequest(t, archiveFileHandler, d, file)
	if err != nil {
		t.Fatal(err)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/plain" {
		t.Errorf("inline html type: %s", ct)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("Content-Security-Policy") != "script-src 'none'" {
		t.Errorf("inline headers: %v", rec.Header())
	}

	for name, tc := range map[string]struct {
		fn     handleFunc
		params map[string]string
		want   int
	}{
		"not an archive": {archiveListHandler, map[string]string{"source": "uploads", "path": "/plain.txt"}, http.StatusUnsupportedMediaType},
		"folder":         {archiveListHandler, map[string]string{"source": "uploads", "path": "/"}, http.StatusUnsupportedMediaType},
		"missing":        {archiveListHandler, map[string]string{"source": "uploads", "path": "/no.zip"}, http.StatusNotFound},
		"no path":        {archiveListHandler, map[string]string{"source": "uploads"}, http.StatusBadRequest},
		"other source":   {archiveListHandler, map[string]string{"source": "nope", "path": "/a.zip"}, http.StatusForbidden},
		"bad entry":      {archiveFileHandler, map[string]string{"source": "uploads", "path": "/a.zip", "entry": "-1"}, http.StatusBadRequest},
		"missing entry":  {archiveFileHandler, map[string]string{"source": "uploads", "path": "/a.zip", "entry": "9"}, http.StatusNotFound},
	} {
		if _, status, err := archiveViewRequest(t, tc.fn, d, tc.params); err == nil || status != tc.want {
			t.Errorf("%s: got %d (%v), want %d", name, status, err, tc.want)
		}
	}

	setPerms(false, true)
	if _, status, _ := archiveViewRequest(t, archiveListHandler, d, file); status != http.StatusForbidden {
		t.Errorf("list without view permission: %d", status)
	}
	setPerms(true, false)
	if _, status, _ := archiveViewRequest(t, archiveFileHandler, d, file); status != http.StatusForbidden {
		t.Errorf("file without download permission: %d", status)
	}
}

func TestPublicArchiveView(t *testing.T) {
	root, _, owner := setupShareArchiveDownloadTest(t)
	writeZipOf(t, filepath.Join(root, "shared", "a.zip"), "b.txt")
	writeZipOf(t, filepath.Join(root, "outside.zip"), "secret.txt")
	d := shareArchiveContext(owner, "/shared")
	d.Share.SourcePath = root

	rec, status, err := archiveViewRequest(t, publicArchiveListHandler, d, map[string]string{"path": "/a.zip"})
	if err != nil || status != http.StatusOK || !strings.Contains(rec.Body.String(), "b.txt") {
		t.Fatalf("list: %d, %v, %s", status, err, rec.Body.String())
	}
	if _, status, err = archiveViewRequest(t, publicArchiveListHandler, d, map[string]string{"path": "/outside.zip"}); err == nil || status == http.StatusOK {
		t.Errorf("archive outside of the share: %d", status)
	}

	d.Share.DisableFileViewer = true
	if _, status, _ = archiveViewRequest(t, publicArchiveListHandler, d, map[string]string{"path": "/a.zip"}); status != http.StatusForbidden {
		t.Errorf("viewer disabled: %d", status)
	}
	d.Share.DisableFileViewer = false
	d.Share.DisableDownload = true
	if _, status, _ = archiveViewRequest(t, publicArchiveFileHandler, d, map[string]string{"path": "/a.zip", "entry": "0"}); status != http.StatusForbidden {
		t.Errorf("download disabled: %d", status)
	}
	d.Share.ShareType = "upload"
	for name, fn := range map[string]handleFunc{"list": publicArchiveListHandler, "file": publicArchiveFileHandler} {
		if _, _, err = archiveViewRequest(t, fn, d, map[string]string{"path": "/a.zip", "entry": "0"}); err == nil {
			t.Errorf("%s: allowed on an upload share", name)
		}
	}
}
