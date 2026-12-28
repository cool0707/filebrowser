package web

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing"
)

const (
	recentFilesLimit = 200
	// recentFilesScanned bounds the files that are looked at for a user who may see few of them.
	recentFilesScanned = 50000
)

// recentHandler lists the files that were added or changed last.
//
// @Summary List recent files
// @Description Returns the files that were added or changed last in the sources and folders the user can see, newest first. The times come from the index, so changes made outside of FileBrowser appear after the next scan. They are the same for all users, this is not a history of what the user opened.
// @Tags Resources
// @Accept json
// @Produce json
// @Param source query string false "Only files of this source; all sources of the user when omitted"
// @Success 200 {array} indexing.RecentFile "Files, newest first"
// @Failure 400 {object} map[string]string "Bad Request"
// @Failure 403 {object} map[string]string "Forbidden"
// @Router /api/resources/recent [get]
func recentHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	sources := d.User.GetSourceNames()
	if source := r.URL.Query().Get("source"); source != "" {
		if !slices.Contains(sources, source) {
			return http.StatusForbidden, fmt.Errorf("source %q is not available", source)
		}
		sources = []string{source}
	}

	scopes := make(map[string]string, len(sources))
	for _, source := range sources {
		index := indexing.GetIndex(source)
		if index == nil {
			continue
		}
		perms, err := effectiveFilePerms(d, source)
		if err != nil {
			return http.StatusForbidden, err
		}
		if !perms.View {
			continue
		}
		scope, err := d.User.GetScopeForSourceName(source)
		if err != nil {
			return http.StatusForbidden, err
		}
		scopes[source] = index.MakeIndexPath(scope, true).String()
	}

	files, err := visibleRecentFiles(r, d, scopes)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return RenderJSON(w, r, files)
}

func visibleRecentFiles(r *http.Request, d *Context, scopes map[string]string) ([]*indexing.RecentFile, error) {
	// Access rules may hide any of the newest files, then more are needed.
	for limit := recentFilesLimit; ; limit = min(limit*4, recentFilesScanned) {
		files, err := indexing.RecentFiles(r.Context(), scopes, d.User.ShowHidden, limit)
		if err != nil {
			return nil, err
		}
		visible := make([]*indexing.RecentFile, 0, recentFilesLimit)
		for _, file := range files {
			if len(visible) < recentFilesLimit && showSearchResult(d, scopes, file.SearchResult) {
				visible = append(visible, file)
			}
		}
		if len(visible) == recentFilesLimit || len(files) < limit || limit == recentFilesScanned {
			return visible, nil
		}
	}
}
