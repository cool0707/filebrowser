package web

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	libErrors "github.com/gtsteffaniak/filebrowser/backend/internal/errors"
	"github.com/gtsteffaniak/filebrowser/backend/internal/state"
	"github.com/gtsteffaniak/filebrowser/backend/internal/utils"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing/iteminfo"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
	"github.com/gtsteffaniak/go-logger/logger"
)

type prepSearchStatusError struct {
	status int
	err    error
}

func (e *prepSearchStatusError) Error() string { return e.err.Error() }

type searchOptions struct {
	parsed        iteminfo.SearchOptions
	sources       []string
	searchScope   string
	combinedPath  map[string]string // source -> combinedPath
	largest       bool
	useWildcard   bool
	olderThanUnix int64 // optional; 0 = unset. Modified time must be strictly before this Unix second.
	newerThanUnix int64 // optional; 0 = unset. Modified time must be >= this Unix second.
}

// scopedSourcePath is one repeated "scope" query value using "sourceName:relativePath"
// (split on the first ':'). Path is relative within the user's scope for that source; an
// empty path after ':' means "/" . Example: scope=mydisk:/photos&scope=backup:/archive
type scopedSourcePath struct {
	source  string
	relPath string
}

// searchHandler handles search requests for files based on the provided query.
//
// Per-source search scope:
//
//	Repeated query parameter "scope" with the value "sourceName:relativePath",
//	split on the first colon. Encode the whole value with normal query string rules (e.g. %3A for ':').
//	Examples:
//	  ?scope=mydisk:/&scope=backup:/Photos
//	Duplicate source names: the last repeated scope for that source wins.
//
// When scope is omitted, each listed source is searched from the root of the user's scope.
//
// Query parameters:
// - query: Structured filter prefix, or full search string when "terms" parameters are not used
// - terms: Repeated query parameter; each value is one literal search term. OR-combined by default; use termJoin=and for AND.
// - termJoin: Optional; "and" requires every term to match; any other value keeps OR semantics (default).
// - sources: Comma-separated list of source names when not using repeated scope=source:path params
// - scope: Repeated "sourceName:relativePath" per source
// - olderThan: Optional Unix time in seconds; only items modified strictly before this instant
// - newerThan: Optional Unix time in seconds; only items modified on or after this instant
// - useWildcard: Optional; when true, file names are matched with GLOB patterns (wildcards) instead of substring search
//
// @Summary Search Files
// @Description Searches for files matching the provided query. Returns file paths and metadata based on the user's session and scope. Supports searching across multiple sources when using the 'sources' parameter.
// @Tags Tools
// @Accept json
// @Produce json
// @Param query query string false "Filter prefix or full search text; no minimum length is enforced (clients enforce minSearchLength)"
// @Param terms query []string false "Repeated: one literal search term per parameter; combined with OR unless termJoin=and"
// @Param sources query string false "Comma-separated source names when not using repeated scope=source:path"
// @Param scope query []string false "Repeated: 'sourceName:relativePath' per source"
// @Param olderThan query int false "Unix seconds; only results modified strictly before this time"
// @Param newerThan query int false "Unix seconds; only results modified on or after this time"
// @Param useWildcard query bool false "When true, match indexed file names with GLOB (wildcard patterns)"
// @Param limit query int false "Requested advanced search limit, capped by server.searchResultsLimit (default 1000) and a hard max of 5000; omitted for quick search (100)"
// @Param stream query bool false "When true, respond with one JSON array per line (application/x-ndjson): the matches found so far while the search runs, and the complete result as the last line"
// @Param termJoin query string false "Optional: 'and' to require all repeated 'terms' match; default is OR"
// @Success 200 {array} indexing.SearchResult "List of search results with source field populated"
// @Failure 400 {object} map[string]string "Bad Request"
// @Router /api/tools/search [get]
func searchHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	searchOptions, err := prepSearchOptions(r, d)
	if err != nil {
		var prepErr *prepSearchStatusError
		if errors.As(err, &prepErr) {
			return prepErr.status, prepErr.err
		}
		return http.StatusBadRequest, err
	}

	searchSize := indexing.DefaultSearchResults
	if searchOptions.largest {
		searchSize = 200
	} else if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		requested, err := strconv.Atoi(rawLimit)
		if err != nil || requested < 1 {
			return http.StatusBadRequest, fmt.Errorf("limit must be a positive integer")
		}
		searchSize = min(requested, settings.Config.Server.SearchResultsLimit, indexing.MaxSearchResultsLimit)
	}

	search := func(onProgress func([]*indexing.SearchResult)) []*indexing.SearchResult {
		return indexing.SearchMultiSourcesParsed(r.Context(), searchOptions.parsed, searchOptions.sources, searchOptions.combinedPath, searchOptions.largest, searchSize, searchOptions.olderThanUnix, searchOptions.newerThanUnix, searchOptions.useWildcard, onProgress)
	}
	if r.URL.Query().Get("stream") == "true" {
		return streamSearch(w, r, search, func(results []*indexing.SearchResult) []*indexing.SearchResult {
			return visibleSearchResults(d, searchOptions, results)
		})
	}
	return RenderJSON(w, r, visibleSearchResults(d, searchOptions, search(nil)))
}

// streamSearch writes one JSON array per line. Each line replaces the one before; the last
// line is the complete result.
func streamSearch(w http.ResponseWriter, r *http.Request, search func(onProgress func([]*indexing.SearchResult)) []*indexing.SearchResult, visible func([]*indexing.SearchResult) []*indexing.SearchResult) (int, error) {
	w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no") // reverse proxies must pass lines on at once
	var out io.Writer = w
	var compressed *gzip.Writer
	if acceptsGzip(r) {
		w.Header().Set("Content-Encoding", "gzip")
		compressed = gzip.NewWriter(w)
		out = compressed
	}
	flusher, canFlush := w.(http.Flusher)

	// Written by another goroutine, so that a slow client never holds up the search.
	lines := make(chan []*indexing.SearchResult, 1)
	written := make(chan error, 1)
	go func() {
		encoder := json.NewEncoder(out)
		var err error
		for results := range lines {
			if err != nil {
				continue
			}
			if err = encoder.Encode(visible(results)); err != nil {
				continue
			}
			if compressed != nil {
				err = compressed.Flush()
			}
			if canFlush {
				flusher.Flush()
			}
		}
		if err == nil && compressed != nil {
			err = compressed.Close()
		}
		written <- err
	}()
	finish := sync.OnceValue(func() error {
		close(lines)
		return <-written
	})
	defer func() { _ = finish() }() // the writer must be done before the handler returns

	lines <- search(func(results []*indexing.SearchResult) {
		select {
		case lines <- results:
		default: // still busy with the previous one
		}
	})
	if err := finish(); err != nil {
		logger.Debugf("search response was not completed: %v", err)
	}
	return 0, nil
}

// visibleSearchResults drops the results the user must not see and makes the paths
// relative to the searched folder.
func visibleSearchResults(d *Context, options *searchOptions, results []*indexing.SearchResult) []*indexing.SearchResult {
	visible := make([]*indexing.SearchResult, 0, len(results))
	for _, result := range results {
		if showSearchResult(d, options.combinedPath, result) {
			visible = append(visible, result)
		}
	}
	return visible
}

// showSearchResult reports whether the user may see the result, and makes its path relative
// to the searched folder.
func showSearchResult(d *Context, combinedPath map[string]string, result *indexing.SearchResult) bool {
	index := indexing.GetIndex(result.Source)
	if index == nil {
		return false
	}
	isDir := result.Type == "directory"
	if !state.AccessPermitted(index.Path, utils.IndexPathFromNormalized(result.Path, isDir), d.User.Username) {
		return false // Silently skip this file/folder
	}
	if !isDir && d.User.HideFileExt != "" && utils.HideFileByExt(filepath.Base(result.Path), d.User.HideFileExt) {
		return false
	}
	// Modifying in place is safe, these are fresh allocations.
	result.Path = strings.TrimPrefix(result.Path, combinedPath[result.Source])
	if result.Path == "" {
		result.Path = "/"
	}
	return true
}

// parseRepeatedScopeParams interprets repeated "scope" query values as "sourceName:relativePath".
func parseRepeatedScopeParams(scopeQueryValues []string) ([]scopedSourcePath, error) {
	var clauses []scopedSourcePath
	for _, raw := range scopeQueryValues {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		idx := strings.IndexByte(raw, ':')
		if idx <= 0 {
			return nil, fmt.Errorf("invalid scope parameter %q: use scope=sourceName:relativePath", raw)
		}
		src := strings.TrimSpace(raw[:idx])
		if src == "" {
			return nil, fmt.Errorf("invalid scope parameter %q: empty source name before ':'", raw)
		}
		pathPart := strings.TrimSpace(raw[idx+1:])
		if pathPart == "" {
			pathPart = "/"
		}
		cleanPath, err := utils.SanitizePath(pathPart)
		if err != nil {
			return nil, fmt.Errorf("invalid path in scope parameter %q: %v", raw, err)
		}
		clauses = append(clauses, scopedSourcePath{source: src, relPath: cleanPath})
	}
	return clauses, nil
}

func prepSearchOptions(r *http.Request, d *Context) (*searchOptions, error) {
	query := r.URL.Query().Get("query")
	rawTerms := r.URL.Query()["terms"]
	termJoin := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("termJoin")))
	matchAllTerms := termJoin == "and"
	sourcesParam := r.URL.Query().Get("sources")
	scopeValues := r.URL.Query()["scope"]
	largest := r.URL.Query().Get("largest") == "true"
	wildRaw := strings.TrimSpace(r.URL.Query().Get("useWildcard"))
	useWildcard := strings.EqualFold(wildRaw, "true") || wildRaw == "1"
	olderThanUnix, err := parseOptionalUnixQueryParam("olderThan", r.URL.Query().Get("olderThan"))
	if err != nil {
		return nil, err
	}
	newerThanUnix, err := parseOptionalUnixQueryParam("newerThan", r.URL.Query().Get("newerThan"))
	if err != nil {
		return nil, err
	}

	scopedClauses, err := parseRepeatedScopeParams(scopeValues)
	if err != nil {
		return nil, err
	}

	normalizedTerms := make([]string, 0, len(rawTerms))
	for _, t := range rawTerms {
		t = strings.TrimSpace(t)
		if t != "" {
			normalizedTerms = append(normalizedTerms, t)
		}
	}

	parsed := iteminfo.BuildSearchOptionsFromQuery(query, normalizedTerms, matchAllTerms)

	var sources []string
	combinedPathMap := make(map[string]string)
	var searchScopeOut string

	if len(scopedClauses) > 0 {
		pathBySource := make(map[string]string)
		for _, c := range scopedClauses {
			if _, ok := pathBySource[c.source]; !ok {
				sources = append(sources, c.source)
			}
			pathBySource[c.source] = c.relPath
		}
		for _, source := range sources {
			index := indexing.GetIndex(source)
			if index == nil {
				return nil, fmt.Errorf("index not found for source %s", source)
			}
			userscope, err := d.User.GetScopeForSourceName(source)
			if err != nil {
				return nil, err
			}
			rel := strings.TrimPrefix(pathBySource[source], ".")
			combinedPathMap[source] = index.MakeIndexPath(filepath.Join(userscope, rel), true).String()
		}
	} else {
		if sourcesParam == "" {
			return nil, fmt.Errorf("'sources' or repeated scope=sourceName:path query parameters are required")
		}
		sources = strings.Split(sourcesParam, ",")
		for i := range sources {
			sources[i] = strings.TrimSpace(sources[i])
		}

		for _, source := range sources {
			index := indexing.GetIndex(source)
			if index == nil {
				return nil, fmt.Errorf("index not found for source %s", source)
			}
		}

		searchScopeOut = "/"

		if len(sources) > 1 {
			searchScopeOut = ""
		}

		for _, source := range sources {
			index := indexing.GetIndex(source)
			userscope, err := d.User.GetScopeForSourceName(source)
			if err != nil {
				return nil, err
			}
			combinedPathMap[source] = index.MakeIndexPath(filepath.Join(userscope, searchScopeOut), true).String()
		}
	}

	sources, combinedPathMap, filterErr := filterSearchSourcesByViewPermission(d, sources, combinedPathMap)
	if filterErr != nil {
		return nil, filterErr
	}

	return &searchOptions{
		parsed:        parsed,
		sources:       sources,
		searchScope:   searchScopeOut,
		combinedPath:  combinedPathMap,
		largest:       largest,
		useWildcard:   useWildcard,
		olderThanUnix: olderThanUnix,
		newerThanUnix: newerThanUnix,
	}, nil
}

func filterSearchSourcesByViewPermission(d *Context, sources []string, combinedPath map[string]string) ([]string, map[string]string, error) {
	filtered := make([]string, 0, len(sources))
	filteredCombined := make(map[string]string, len(sources))
	for _, source := range sources {
		filePerms, err := effectiveFilePerms(d, source)
		if err != nil {
			return nil, nil, &prepSearchStatusError{status: http.StatusForbidden, err: err}
		}
		if !filePerms.View {
			continue
		}
		filtered = append(filtered, source)
		filteredCombined[source] = combinedPath[source]
	}
	if len(filtered) == 0 {
		return nil, nil, &prepSearchStatusError{status: http.StatusForbidden, err: libErrors.ErrViewNotAllowedInSource}
	}
	return filtered, filteredCombined, nil
}

func parseOptionalUnixQueryParam(name, raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: must be a non-negative Unix timestamp in seconds", name)
	}
	if v > math.MaxInt64 {
		return 0, fmt.Errorf("invalid %s: value too large", name)
	}
	return int64(v), nil
}
