package web

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gtsteffaniak/filebrowser/backend/internal/database/share"
	"github.com/gtsteffaniak/filebrowser/backend/internal/database/users"
	"github.com/gtsteffaniak/filebrowser/backend/internal/memo"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing/iteminfo"
)

const memoImage = "img-20261230-0123abcd.png"

func memoRequest(t *testing.T, fn handleFunc, d *Context, path string, body *memoSaveRequest, images map[string][]byte, extra ...string) (*httptest.ResponseRecorder, int, error) {
	t.Helper()
	q := url.Values{"source": {"uploads"}, "path": {path}}
	for i := 0; i+1 < len(extra); i += 2 {
		q.Set(extra[i], extra[i+1])
	}
	req := httptest.NewRequest(http.MethodGet, "/api/resources/memo?"+q.Encode(), nil)
	if body != nil {
		var form bytes.Buffer
		mw := multipart.NewWriter(&form)
		data, _ := json.Marshal(body)
		_ = mw.WriteField("memo", string(data))
		for name, content := range images {
			w, _ := mw.CreateFormFile("asset", name)
			_, _ = w.Write(content)
		}
		mw.Close()
		req = httptest.NewRequest(http.MethodPut, "/api/resources/memo?"+q.Encode(), &form)
		req.Header.Set("Content-Type", mw.FormDataContentType())
	}
	rec := httptest.NewRecorder()
	status, err := fn(rec, req, d)
	return rec, status, err
}

func TestMemoHandlers(t *testing.T) {
	root, user := setupUploadHTTPTest(t)
	setPerms := func(p users.SourceFilePermissions) {
		user.BackendScopes[0].Permissions = p
		user.BackendSourcePermissions[root] = p
	}
	setPerms(users.SourceFilePermissions{View: true, Create: true, Modify: true})
	d := &Context{User: user}
	png := append([]byte("\x89PNG\r\n\x1a\n"), 1, 2, 3)

	create := &memoSaveRequest{Text: "a ![](assets/" + memoImage + ")"}
	rec, status, err := memoRequest(t, memoCreateHandler, d, "/a.textpack", create, map[string][]byte{memoImage: png})
	if err != nil || status != http.StatusOK {
		t.Fatalf("create: %d %v", status, err)
	}
	var saved memoSaveResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &saved)
	if _, status, _ = memoRequest(t, memoCreateHandler, d, "/a.textpack", create, nil); status != http.StatusConflict {
		t.Fatalf("second create: %d", status)
	}

	rec, _, err = memoRequest(t, memoGetHandler, d, "/a.textpack", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got memo.Memo
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if got.Text != create.Text || got.Revision != saved.Revision || len(got.Assets) != 1 {
		t.Fatalf("get: %+v", got)
	}

	rec, _, err = memoRequest(t, memoAssetHandler, d, "/a.textpack", nil, nil, "name", memoImage)
	if err != nil || !bytes.Equal(rec.Body.Bytes(), png) || rec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("asset: %v %v", err, rec.Header())
	}
	if _, status, _ = memoRequest(t, memoAssetHandler, d, "/a.textpack", nil, nil, "name", "x.svg"); status != http.StatusUnsupportedMediaType {
		t.Fatalf("svg: %d", status)
	}

	change := &memoSaveRequest{Text: "b", Revision: saved.Revision, Remove: []string{memoImage}}
	if _, status, err = memoRequest(t, memoPutHandler, d, "/a.textpack", change, nil); err != nil || status != http.StatusOK {
		t.Fatalf("put: %d %v", status, err)
	}
	before, _ := os.ReadFile(filepath.Join(root, "a.textpack"))
	change.Text = "lost update"
	if _, status, _ = memoRequest(t, memoPutHandler, d, "/a.textpack", change, nil); status != http.StatusConflict {
		t.Fatalf("stale revision: %d", status)
	}
	after, _ := os.ReadFile(filepath.Join(root, "a.textpack"))
	if !bytes.Equal(before, after) {
		t.Fatal("a refused save changed the file")
	}

	if _, status, _ = memoRequest(t, memoCreateHandler, d, "/b.txt", create, nil); status != http.StatusUnsupportedMediaType {
		t.Fatalf("other extension: %d", status)
	}
	if _, status, _ = memoRequest(t, memoPutHandler, d, "/none.textpack", change, nil); status != http.StatusNotFound {
		t.Fatalf("missing: %d", status)
	}
	if err = os.WriteFile(filepath.Join(root, "broken.textpack"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, status, _ = memoRequest(t, memoGetHandler, d, "/broken.textpack", nil, nil); status != http.StatusUnprocessableEntity {
		t.Fatalf("damaged: %d", status)
	}

	setPerms(users.SourceFilePermissions{Download: true, Configured: true})
	for name, fn := range map[string]handleFunc{"get": memoGetHandler, "asset": memoAssetHandler} {
		if _, status, _ = memoRequest(t, fn, d, "/a.textpack", nil, nil, "name", memoImage); status != http.StatusForbidden {
			t.Errorf("%s without view: %d", name, status)
		}
	}
	for name, fn := range map[string]handleFunc{"create": memoCreateHandler, "put": memoPutHandler} {
		if _, status, _ = memoRequest(t, fn, d, "/a.textpack", change, nil); status != http.StatusForbidden {
			t.Errorf("%s without permission: %d", name, status)
		}
	}
}

func TestMemoTypeMatchesIndex(t *testing.T) {
	var item iteminfo.ItemInfo
	item.Name = "a.TEXTPACK"
	item.DetectType("/none/a.TEXTPACK", false)
	if item.Type != memo.MimeType {
		t.Fatalf("type is %q", item.Type)
	}
}

func TestMemoInShare(t *testing.T) {
	sourceRoot, _, owner := setupShareArchiveDownloadTest(t)
	realPath := filepath.Join(sourceRoot, "shared", "a.textpack")
	f, err := os.Create(realPath)
	if err != nil {
		t.Fatal(err)
	}
	if err = memo.Write(f, "", memo.Update{Text: "shared"}); err != nil {
		t.Fatal(err)
	}
	f.Close()

	read := func(editable share.ShareEditable, shareType string) (*httptest.ResponseRecorder, int) {
		d := publicMediaShareContext(owner, sourceRoot, editable)
		d.Share.ShareType = shareType
		d.FileInfo.RealPath = realPath
		d.FileInfo.Type = memo.MimeType
		rec, status, _ := memoRequest(t, memoGetHandler, d, "/a.textpack", nil, nil)
		return rec, status
	}
	if rec, _ := read(share.ShareEditable{}, ""); !strings.Contains(rec.Body.String(), "shared") {
		t.Fatalf("share: %s", rec.Body.String())
	}
	blocked := share.ShareEditable{DisableFileViewer: true}
	if _, status := read(blocked, ""); status != http.StatusForbidden {
		t.Fatalf("viewer disabled: %d", status)
	}
	if _, status := read(share.ShareEditable{}, "upload"); status != http.StatusNotFound {
		t.Fatalf("upload share: %d", status)
	}
	d := publicMediaShareContext(owner, sourceRoot, share.ShareEditable{})
	for name, fn := range map[string]handleFunc{"create": memoCreateHandler, "put": memoPutHandler} {
		if _, status, _ := memoRequest(t, fn, d, "/a.textpack", &memoSaveRequest{}, nil); status != http.StatusForbidden {
			t.Errorf("%s in a read-only share: %d", name, status)
		}
	}
}

func TestShouldRecordMemoChange(t *testing.T) {
	now := time.Now()
	if !shouldRecordMemoChange("k", now) || shouldRecordMemoChange("k", now.Add(time.Minute)) ||
		!shouldRecordMemoChange("k", now.Add(memoActivityInterval)) {
		t.Fatal("expected one entry per interval")
	}
}
