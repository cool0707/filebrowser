package web

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gtsteffaniak/filebrowser/backend/internal/serverlog"
)

// settingsLogsHandler returns the log lines kept in memory, or only those after an id.
func settingsLogsHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	var after int64
	if value := r.URL.Query().Get("after"); value != "" {
		var err error
		if after, err = strconv.ParseInt(value, 10, 64); err != nil {
			return http.StatusBadRequest, fmt.Errorf("invalid after: %w", err)
		}
	}
	return RenderJSON(w, r, serverlog.Since(after))
}
