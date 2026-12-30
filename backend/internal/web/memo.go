package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/maphash"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gtsteffaniak/filebrowser/backend/internal/activity"
	"github.com/gtsteffaniak/filebrowser/backend/internal/adapters/fs/files"
	"github.com/gtsteffaniak/filebrowser/backend/internal/memo"
	"github.com/gtsteffaniak/filebrowser/backend/internal/state"
	"github.com/gtsteffaniak/filebrowser/backend/internal/utils"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing/iteminfo"
	"github.com/gtsteffaniak/go-logger/logger"
)

// memoSaveRequest is the "memo" field of the form that creates or saves a memo. New images
// are the files of the same form, in "asset" fields.
type memoSaveRequest struct {
	memo.Settings
	Text string `json:"text"`
	// Revision the change is based on. Not used when creating.
	Revision string `json:"revision"`
	// Remove names images that are no longer used.
	Remove []string `json:"remove"`
}

type memoSaveResponse struct {
	Revision string `json:"revision"`
}

// memoLocks make comparing the revision and replacing the file one step. Files share locks,
// which only means that some saves wait for each other.
var (
	memoLocks    [64]sync.Mutex
	memoLockSeed = maphash.MakeSeed()
)

func memoLock(realPath string) *sync.Mutex {
	return &memoLocks[maphash.String(memoLockSeed, realPath)%uint64(len(memoLocks))]
}

// memoActivity limits the activity log to one entry per user, memo and memoActivityInterval,
// since the editor saves while typing.
var memoActivity = struct {
	sync.Mutex
	last map[string]time.Time
}{last: map[string]time.Time{}}

const memoActivityInterval = 10 * time.Minute

func shouldRecordMemoChange(key string, now time.Time) bool {
	memoActivity.Lock()
	defer memoActivity.Unlock()
	if last, ok := memoActivity.last[key]; ok && now.Sub(last) < memoActivityInterval {
		return false
	}
	for k, last := range memoActivity.last {
		if now.Sub(last) >= memoActivityInterval {
			delete(memoActivity.last, k)
		}
	}
	memoActivity.last[key] = now
	return true
}

func memoError(err error) (int, error) {
	switch {
	case errors.Is(err, memo.ErrInvalid):
		return http.StatusUnprocessableEntity, memo.ErrInvalid
	case errors.Is(err, memo.ErrTooLarge):
		return http.StatusRequestEntityTooLarge, memo.ErrTooLarge
	case errors.Is(err, memo.ErrNotFound):
		return http.StatusNotFound, memo.ErrNotFound
	case errors.Is(err, memo.ErrBadAsset), errors.Is(err, memo.ErrBadSettings):
		return http.StatusBadRequest, err
	case errors.Is(err, os.ErrNotExist):
		return http.StatusNotFound, fmt.Errorf("file not found")
	}
	logger.Errorf("memo failed: %v", err)
	return http.StatusInternalServerError, fmt.Errorf("could not read or save the memo")
}

// memoFileInfo finds the memo of a request that reads it.
func memoFileInfo(r *http.Request, d *Context) (*iteminfo.ExtendedFileInfo, int, error) {
	info := &d.FileInfo
	if d.Share.Hash != "" {
		if d.Share.ShareType == "upload" {
			status, err := uploadShareReadNotFound()
			return nil, status, err
		}
		reachedDownloadsLimit := d.Share.DownloadsLimit > 0 && d.Share.Downloads >= d.Share.DownloadsLimit
		if d.Share.DisableFileViewer || reachedDownloadsLimit {
			return nil, http.StatusForbidden, fmt.Errorf("file viewer is disabled for this share")
		}
	} else {
		path, source := r.URL.Query().Get("path"), r.URL.Query().Get("source")
		if path == "" || source == "" {
			return nil, http.StatusBadRequest, fmt.Errorf("path and source are required")
		}
		perms, err := effectiveFilePerms(d, source)
		if err != nil {
			return nil, http.StatusForbidden, err
		}
		if !perms.View {
			return nil, http.StatusForbidden, fmt.Errorf("user is not allowed to view files in this source")
		}
		info, err = files.FileInfoFaster(utils.FileOptions{Path: path, Source: source, FollowSymlinks: true}, d.User)
		if err != nil {
			return nil, ErrToStatus(err), err
		}
	}
	if info.Type != memo.MimeType {
		return nil, http.StatusUnsupportedMediaType, fmt.Errorf("not a memo")
	}
	return info, 0, nil
}

// memoGetHandler returns a memo.
// @Summary Get a memo
// @Description Returns the text, settings and list of images of a memo (.textpack). The text is NOT sanitized: clients must sanitize what they render from it.
// @Tags Resources
// @Produce json
// @Param source query string true "Source name (or hash for a share)"
// @Param path query string true "Path of the memo"
// @Success 200 {object} memo.Memo "The memo"
// @Failure 403 {object} map[string]string "Access denied"
// @Failure 404 {object} map[string]string "Memo not found"
// @Failure 413 {object} map[string]string "The text is too long to open"
// @Failure 415 {object} map[string]string "Not a memo"
// @Failure 422 {object} map[string]string "The file is damaged"
// @Router /api/resources/memo [get]
// @Router /public/api/resources/memo [get]
func memoGetHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	info, status, err := memoFileInfo(r, d)
	if err != nil {
		return status, err
	}
	m, err := memo.Read(info.RealPath)
	if err != nil {
		return memoError(err)
	}
	w.Header().Set("Cache-Control", "private, no-store")
	return RenderJSON(w, r, m)
}

// memoAssetHandler returns an image of a memo.
// @Summary Get an image of a memo
// @Description Returns one image from inside a memo. Only png, jpg, gif, webp and avif are served.
// @Tags Resources
// @Produce octet-stream
// @Param source query string true "Source name (or hash for a share)"
// @Param path query string true "Path of the memo"
// @Param name query string true "Name of the image, from the memo"
// @Success 200 {file} file "The image"
// @Failure 403 {object} map[string]string "Access denied"
// @Failure 404 {object} map[string]string "Memo or image not found"
// @Failure 415 {object} map[string]string "Not a memo, or not an image that can be shown"
// @Router /api/resources/memo/asset [get]
// @Router /public/api/resources/memo/asset [get]
func memoAssetHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	info, status, err := memoFileInfo(r, d)
	if err != nil {
		return status, err
	}
	name := r.URL.Query().Get("name")
	contentType := memo.ImageType(name)
	if contentType == "" {
		return http.StatusUnsupportedMediaType, fmt.Errorf("not an image that can be shown")
	}
	data, err := memo.ReadAsset(info.RealPath, name)
	if err != nil {
		return memoError(err)
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// The name of an image added here never gets other content
	w.Header().Set("Cache-Control", "private, max-age=3600")
	if _, err := w.Write(data); err != nil {
		logger.Debugf("could not send memo image: %v", err)
	}
	return http.StatusOK, nil
}

// memoTarget is the memo a request writes.
type memoTarget struct {
	source, scopedPath, bound, realPath, logPath string
}

// resolveMemoTarget finds the memo a request writes, with the rules for writing any other file.
func resolveMemoTarget(r *http.Request, d *Context, create bool) (*memoTarget, int, error) {
	cleanPath, err := utils.SanitizePath(r.URL.Query().Get("path"))
	if err != nil {
		return nil, http.StatusBadRequest, err
	}
	if !memo.IsMemo(cleanPath) {
		return nil, http.StatusUnsupportedMediaType, fmt.Errorf("not a memo")
	}
	target := &memoTarget{source: r.URL.Query().Get("source")}
	if d.Share.Hash != "" {
		if d.Share.ShareType == "upload" {
			return nil, http.StatusForbidden, fmt.Errorf("memos are not available in this share")
		}
		target.source = d.Share.GetSourceName()
		target.bound = d.Share.Path
		if target.bound == "" {
			return nil, http.StatusForbidden, fmt.Errorf("share has no path scope")
		}
	} else if target.bound, err = d.User.GetScopeForSourceName(target.source); err != nil {
		return nil, http.StatusForbidden, err
	}
	perms, err := effectiveFilePerms(d, target.source)
	if err != nil {
		return nil, http.StatusForbidden, err
	}
	if create && !perms.Create || !create && !perms.Modify {
		return nil, http.StatusForbidden, fmt.Errorf("not allowed to change files here")
	}
	idx := indexing.GetIndex(target.source)
	if idx == nil {
		return nil, http.StatusNotFound, fmt.Errorf("source not found")
	}
	if idx.Config.ReadOnly {
		return nil, http.StatusForbidden, fmt.Errorf("source is read-only")
	}
	target.scopedPath = utils.JoinScopedIndexPath(target.bound, cleanPath)
	target.logPath = cleanPath
	if d.Share.Hash != "" {
		target.logPath = target.scopedPath
	}
	if !state.AccessPermitted(idx.Path, utils.IndexPathFromNormalized(target.scopedPath, true), accessCheckUsername(d)) {
		return nil, http.StatusForbidden, fmt.Errorf("access denied")
	}
	if target.realPath, err = idx.GetRealPathForMutation(target.bound, target.scopedPath); err != nil {
		status, pathErr := sanitizePutPathError(err)
		return nil, status, pathErr
	}
	return target, 0, nil
}

// parseMemoForm reads the form of a save. The caller closes the returned images.
func parseMemoForm(w http.ResponseWriter, r *http.Request) (*memoSaveRequest, []multipart.File, []memo.NewAsset, error) {
	r.Body = http.MaxBytesReader(w, r.Body, memo.MaxBundleBytes)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, nil, nil, memo.ErrTooLarge
		}
		return nil, nil, nil, fmt.Errorf("invalid form: %w", err)
	}
	var req memoSaveRequest
	if err := json.Unmarshal([]byte(r.FormValue("memo")), &req); err != nil {
		return nil, nil, nil, fmt.Errorf("invalid memo: %w", err)
	}
	var opened []multipart.File
	var assets []memo.NewAsset
	for _, header := range r.MultipartForm.File["asset"] {
		f, err := header.Open()
		if err != nil {
			closeAll(opened)
			return nil, nil, nil, err
		}
		opened = append(opened, f)
		assets = append(assets, memo.NewAsset{Name: header.Filename, Data: f})
	}
	return &req, opened, assets, nil
}

func closeAll(list []multipart.File) {
	for _, f := range list {
		f.Close()
	}
}

// memoCreateHandler creates a memo.
// @Summary Create a memo
// @Description Creates a memo (.textpack). The form has a "memo" field with JSON (text, hidden, color) and any number of images as "asset" files named img-YYYYMMDD-xxxxxxxx with the extension png, jpg, gif or webp.
// @Tags Resources
// @Accept multipart/form-data
// @Produce json
// @Param source query string true "Source name (or hash for a share)"
// @Param path query string true "Path of the new memo"
// @Param memo formData string true "Text and settings as JSON"
// @Param asset formData file false "Images"
// @Success 200 {object} memoSaveResponse "Revision of the new memo"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 403 {object} map[string]string "Access denied"
// @Failure 409 {object} map[string]string "A file with this name exists"
// @Failure 413 {object} map[string]string "Too large"
// @Failure 507 {object} map[string]string "Quota exceeded"
// @Router /api/resources/memo [post]
// @Router /public/api/resources/memo [post]
func memoCreateHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	return saveMemo(w, r, d, true)
}

// memoPutHandler saves a memo.
// @Summary Save a memo
// @Description Replaces the text and settings of a memo and adds images. Images it already has are kept and not sent again. The file is replaced as a whole, so an interrupted save leaves the old one. The form is that of creating a memo, with "revision" and "remove" in the JSON.
// @Tags Resources
// @Accept multipart/form-data
// @Produce json
// @Param source query string true "Source name (or hash for a share)"
// @Param path query string true "Path of the memo"
// @Param memo formData string true "Text, settings and revision as JSON"
// @Param asset formData file false "New images"
// @Success 200 {object} memoSaveResponse "New revision"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 403 {object} map[string]string "Access denied"
// @Failure 404 {object} map[string]string "Memo not found"
// @Failure 409 {object} map[string]string "The memo was changed since the given revision"
// @Failure 413 {object} map[string]string "Too large"
// @Failure 507 {object} map[string]string "Quota exceeded"
// @Router /api/resources/memo [put]
// @Router /public/api/resources/memo [put]
func memoPutHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	return saveMemo(w, r, d, false)
}

func saveMemo(w http.ResponseWriter, r *http.Request, d *Context, create bool) (int, error) {
	target, status, err := resolveMemoTarget(r, d, create)
	if err != nil {
		return status, err
	}
	req, opened, assets, err := parseMemoForm(w, r)
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll() //nolint:errcheck
	}
	if errors.Is(err, memo.ErrTooLarge) {
		return memoError(err)
	}
	if err != nil {
		return http.StatusBadRequest, err
	}
	defer closeAll(opened)

	lock := memoLock(target.realPath)
	lock.Lock()
	defer lock.Unlock()

	base := target.realPath
	if create {
		base = ""
		if _, statErr := os.Lstat(target.realPath); statErr == nil {
			return http.StatusConflict, fmt.Errorf("a file with this name exists")
		}
	} else {
		current, revErr := memo.Revision(target.realPath)
		if revErr != nil {
			return memoError(revErr)
		}
		if current != req.Revision {
			return http.StatusConflict, fmt.Errorf("the memo was changed in the meantime")
		}
	}

	// Built outside of the folder; putResourceWithQuota then puts it in place as a whole
	tmp, err := os.CreateTemp("", "memo-*")
	if err != nil {
		return memoError(err)
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if err = memo.Write(tmp, base, memo.Update{Settings: req.Settings, Text: req.Text, Assets: assets, Remove: req.Remove}); err != nil {
		return memoError(err)
	}
	size, err := tmp.Seek(0, io.SeekCurrent)
	if err != nil {
		return memoError(err)
	}
	if size > memo.MaxBundleBytes {
		return memoError(memo.ErrTooLarge)
	}
	if _, err = tmp.Seek(0, io.SeekStart); err != nil {
		return memoError(err)
	}
	put := r.Clone(r.Context())
	put.Body = tmp
	put.ContentLength = size
	put.Header.Set("X-File-Total-Size", strconv.FormatInt(size, 10))
	status, err = putResourceWithQuota(w, put, d, target.source, target.bound, target.scopedPath)
	if err != nil || status != http.StatusOK {
		return status, err
	}

	if create {
		activity.RecordUpload(r, toActor(d), target.source, target.logPath, false)
	} else if shouldRecordMemoChange(strings.Join([]string{d.User.Username, d.Share.Hash, target.realPath}, "\x00"), time.Now()) {
		activity.RecordFileModify(r, toActor(d), target.source, target.logPath)
	}
	revision, err := memo.Revision(target.realPath)
	if err != nil {
		return memoError(err)
	}
	return RenderJSON(w, r, memoSaveResponse{Revision: revision})
}
