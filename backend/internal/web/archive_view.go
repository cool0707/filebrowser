package web

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gtsteffaniak/filebrowser/backend/internal/activity"
	"github.com/gtsteffaniak/filebrowser/backend/internal/archiveview"
	"github.com/gtsteffaniak/filebrowser/backend/internal/state"
	"github.com/gtsteffaniak/filebrowser/backend/internal/utils"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
	"github.com/gtsteffaniak/go-logger/logger"
	"golang.org/x/time/rate"
)

// archiveTarget is an archive file the request may read.
type archiveTarget struct {
	source     string
	scopedPath string
	realPath   string
	locale     string
}

// resolveArchive finds the archive of the "path" query parameter for a user or a share, with
// the same scope and access rules as downloading the file itself.
func resolveArchive(r *http.Request, d *Context) (*archiveTarget, int, error) {
	cleanPath, err := utils.SanitizePath(r.URL.Query().Get("path"))
	if err != nil {
		return nil, http.StatusBadRequest, fmt.Errorf("invalid file path: %v", err)
	}
	target := &archiveTarget{locale: d.User.Locale}
	var bound string
	if d.Share.Hash != "" {
		sourceInfo, ok := settings.Config.Server.SourceMap[d.Share.SourcePath]
		if !ok {
			return nil, http.StatusInternalServerError, fmt.Errorf("source not found for share")
		}
		if d.Share.Path == "" {
			return nil, http.StatusForbidden, fmt.Errorf("share has no path scope")
		}
		target.source = sourceInfo.Name
		bound = d.Share.Path
		if target.locale == "" && d.ShareUser != nil {
			target.locale = d.ShareUser.Locale
		}
	} else {
		target.source = r.URL.Query().Get("source")
		bound, err = d.User.GetScopeForSourceName(target.source)
		if err != nil || bound == "" {
			return nil, http.StatusForbidden, fmt.Errorf("user has no access to source: %s", target.source)
		}
	}
	idx := indexing.GetIndex(target.source)
	if idx == nil {
		return nil, http.StatusNotFound, fmt.Errorf("source %s is not available", target.source)
	}
	target.scopedPath = utils.JoinScopedIndexPath(bound, cleanPath)
	permUser := accessCheckUsername(d)
	if !state.AccessPermitted(idx.Path, utils.IndexPathFromNormalized(target.scopedPath, true), permUser) {
		return nil, http.StatusForbidden, fmt.Errorf("access denied to archive")
	}
	realPath, isDir, err := idx.GetRealPathScoped(bound, target.scopedPath)
	if err != nil {
		return nil, realPathErrStatus(err), fmt.Errorf("archive not found")
	}
	if !state.AccessPermittedAtRealPath(idx, permUser, realPath, isDir) {
		return nil, http.StatusForbidden, fmt.Errorf("access denied to archive")
	}
	if isDir || !archiveview.Supported(realPath) {
		return nil, http.StatusUnsupportedMediaType, archiveview.ErrUnsupported
	}
	target.realPath = realPath
	return target, 0, nil
}

func archiveViewError(target *archiveTarget, err error) (int, error) {
	switch {
	case errors.Is(err, archiveview.ErrEncrypted):
		return http.StatusLocked, archiveview.ErrEncrypted
	case errors.Is(err, archiveview.ErrNotFound):
		return http.StatusNotFound, archiveview.ErrNotFound
	}
	logger.Debugf("could not read archive %s: %v", target.scopedPath, err)
	return http.StatusUnprocessableEntity, fmt.Errorf("the archive could not be read")
}

// archiveListHandler lists what is inside an archive.
// @Summary List the contents of an archive
// @Description Returns the files and folders inside a zip, 7z, rar or tar (gz, bz2, xz) archive without extracting it. At most 50000 entries are returned.
// @Tags Resources
// @Produce json
// @Param source query string true "Source name"
// @Param path query string true "Path of the archive"
// @Success 200 {object} archiveview.Listing "Contents of the archive"
// @Failure 403 {object} map[string]string "Access denied"
// @Failure 404 {object} map[string]string "Archive not found"
// @Failure 415 {object} map[string]string "Not a supported archive"
// @Failure 422 {object} map[string]string "The archive is damaged"
// @Failure 423 {object} map[string]string "The archive is password protected"
// @Router /api/resources/view/archive [get]
func archiveListHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	perms, err := effectiveFilePerms(d, r.URL.Query().Get("source"))
	if err != nil {
		return http.StatusForbidden, err
	}
	if !perms.View {
		return http.StatusForbidden, fmt.Errorf("user is not allowed to view files in this source")
	}
	return serveArchiveList(w, r, d)
}

// publicArchiveListHandler lists what is inside an archive of a share.
// @Summary List the contents of an archive in a public share
// @Description Same as the authenticated endpoint, for an archive inside a share. Not available when the share has the file viewer disabled.
// @Tags Resources
// @Produce json
// @Param hash query string true "Share hash"
// @Param path query string true "Path of the archive within the share"
// @Success 200 {object} archiveview.Listing "Contents of the archive"
// @Failure 403 {object} map[string]string "Access denied, or the file viewer is disabled for this share"
// @Failure 404 {object} map[string]string "Archive not found"
// @Failure 415 {object} map[string]string "Not a supported archive"
// @Failure 422 {object} map[string]string "The archive is damaged"
// @Failure 423 {object} map[string]string "The archive is password protected"
// @Router /public/api/resources/view/archive [get]
func publicArchiveListHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	if d.Share.ShareType == "upload" {
		return uploadShareReadNotFound()
	}
	if d.Share.DisableFileViewer {
		return http.StatusForbidden, fmt.Errorf("file viewer is disabled for this share")
	}
	return serveArchiveList(w, r, d)
}

func serveArchiveList(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	target, status, err := resolveArchive(r, d)
	if err != nil {
		return status, err
	}
	listing, err := archiveview.List(r.Context(), target.realPath, target.locale)
	if err != nil {
		return archiveViewError(target, err)
	}
	w.Header().Set("Cache-Control", "private, no-cache")
	return RenderJSON(w, r, listing)
}

// archiveFileHandler sends one file of an archive.
// @Summary Download one file from inside an archive
// @Description Returns the content of a single file of an archive without extracting the rest. With inline=true, types that are not safe to show are sent as plain text. Range requests are not supported.
// @Tags Resources
// @Produce octet-stream
// @Param source query string true "Source name"
// @Param path query string true "Path of the archive"
// @Param entry query int true "Index of the file, from the listing of the archive"
// @Param inline query bool false "Show the file instead of saving it"
// @Success 200 {file} file "Content of the file"
// @Failure 400 {object} map[string]string "Invalid entry"
// @Failure 403 {object} map[string]string "Access denied"
// @Failure 404 {object} map[string]string "Archive or file not found"
// @Failure 422 {object} map[string]string "The file is damaged"
// @Failure 423 {object} map[string]string "The file is password protected"
// @Router /api/resources/download/archive [get]
func archiveFileHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	perms, err := effectiveFilePerms(d, r.URL.Query().Get("source"))
	if err != nil {
		return http.StatusForbidden, err
	}
	if !perms.Download {
		return http.StatusForbidden, fmt.Errorf("user is not allowed to download")
	}
	_, status, err := serveArchiveFile(w, r, d)
	return status, err
}

// publicArchiveFileHandler sends one file of an archive in a share.
// @Summary Download one file from inside an archive in a public share
// @Description Same as the authenticated endpoint, for an archive inside a share. Follows the download rules and limits of the share.
// @Tags Resources
// @Produce octet-stream
// @Param hash query string true "Share hash"
// @Param path query string true "Path of the archive within the share"
// @Param entry query int true "Index of the file, from the listing of the archive"
// @Param inline query bool false "Show the file instead of saving it"
// @Success 200 {file} file "Content of the file"
// @Failure 400 {object} map[string]string "Invalid entry"
// @Failure 403 {object} map[string]string "Access denied, or download limit reached"
// @Failure 404 {object} map[string]string "Archive or file not found"
// @Failure 422 {object} map[string]string "The file is damaged"
// @Failure 423 {object} map[string]string "The file is password protected"
// @Router /public/api/resources/download/archive [get]
func publicArchiveFileHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	if status, err := publicShareDownloadGate(d); err != nil {
		return status, err
	}
	inline := r.URL.Query().Get("inline") == "true"
	if inline && d.Share.DisableFileViewer {
		return http.StatusForbidden, fmt.Errorf("file viewer is disabled for this share")
	}
	complete, status, err := serveArchiveFile(w, r, d)
	if complete && !inline {
		if recErr := state.IncrementShareDownloadCount(d.Share.Hash, d.User.Username); recErr != nil {
			logger.Errorf("failed to increment share download count for %s: %v", d.Share.Hash, recErr)
		}
	}
	return status, err
}

// archiveFileContentType is the type a file of an archive is sent with. Only types that cannot
// run scripts in the page are kept for viewing.
func archiveFileContentType(name string, inline bool) string {
	contentType := mime.TypeByExtension(strings.ToLower(path.Ext(name)))
	if !inline {
		if contentType == "" {
			return "application/octet-stream"
		}
		return contentType
	}
	for _, prefix := range []string{"image/", "audio/", "video/", "application/pdf"} {
		if strings.HasPrefix(contentType, prefix) {
			return contentType
		}
	}
	return "text/plain" // no charset: the page finds out itself
}

// serveArchiveFile reports whether the whole file was sent.
func serveArchiveFile(w http.ResponseWriter, r *http.Request, d *Context) (complete bool, status int, err error) {
	index, err := strconv.Atoi(r.URL.Query().Get("entry"))
	if err != nil || index < 0 {
		return false, http.StatusBadRequest, fmt.Errorf("invalid archive entry")
	}
	target, status, err := resolveArchive(r, d)
	if err != nil {
		return false, status, err
	}
	inline := r.URL.Query().Get("inline") == "true"
	started := false
	var sendErr error
	var entry archiveview.Entry
	err = archiveview.Read(r.Context(), target.realPath, target.locale, index, func(e archiveview.Entry, content io.Reader) error {
		entry = e
		buffered := bufio.NewReaderSize(content, 1<<16)
		// A damaged or protected file fails here, while an error can still be answered
		if _, peekErr := buffered.Peek(1); peekErr != nil && peekErr != io.EOF {
			return peekErr
		}
		name := path.Base(e.Path)
		SetContentDisposition(w, r, name, false)
		w.Header().Set("Content-Type", archiveFileContentType(name, inline))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "private, no-cache")
		w.Header().Set("Accept-Ranges", "none")
		if e.Size >= 0 {
			w.Header().Set("Content-Length", strconv.FormatInt(e.Size, 10))
		}
		started = true
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodHead {
			return nil
		}
		var out io.Reader = buffered
		if d.Share.Hash != "" && d.Share.MaxBandwidth > 0 {
			limit := d.Share.MaxBandwidth * 1024
			out = NewThrottledReadSeeker(struct {
				io.Reader
				io.Seeker
			}{Reader: buffered}, rate.Limit(limit), limit, r.Context())
		}
		_, sendErr = io.Copy(w, out)
		return sendErr
	})
	if !started {
		if err == nil {
			err = archiveview.ErrNotFound
		}
		status, err = archiveViewError(target, err)
		return false, status, err
	}
	if err != nil {
		if !isClientDisconnect(r, err) {
			logger.Errorf("could not send %s from archive %s: %v", entry.Path, target.scopedPath, err)
		}
		// Cut the connection, or the part that was sent could pass for the whole file
		panic(http.ErrAbortHandler)
	}
	if !inline && r.Method != http.MethodHead {
		archives := ResolveDisplayFileList(d, target.source, []string{target.scopedPath})
		activity.RecordDownload(r, toActor(d), target.source, []string{filepath.ToSlash(path.Join(archives[0], entry.Path))})
		return true, 0, nil
	}
	return false, 0, nil
}
