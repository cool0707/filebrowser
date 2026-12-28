package indexing

import (
	"context"
	"time"

	dbsql "github.com/gtsteffaniak/filebrowser/backend/internal/database/sql"
	"github.com/gtsteffaniak/filebrowser/backend/internal/utils"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing/iteminfo"
	"github.com/gtsteffaniak/go-logger/logger"
)

var DefaultSearchResults = 100

// MaxSearchResultsLimit is the hard upper bound for a requested search limit,
// regardless of server.searchResultsLimit.
const MaxSearchResultsLimit = 5000

type SearchResult struct {
	Path       string `json:"path"`
	Type       string `json:"type"`
	Size       int64  `json:"size"`
	Modified   string `json:"modified,omitempty"`
	Created    string `json:"created,omitempty"`
	HasPreview bool   `json:"hasPreview"`
	Source     string `json:"source"`
}

// Search parses query and delegates to SearchParsed (legacy / tests).
func (idx *Index) Search(ctx context.Context, search string, scope string, largest bool, limit int, olderThanUnix, newerThanUnix int64, useWildcard bool) []*SearchResult {
	return idx.SearchParsed(ctx, iteminfo.ParseSearch(search), scope, largest, limit, olderThanUnix, newerThanUnix, useWildcard)
}

// SearchParsed searches one source using pre-built options (e.g. repeated HTTP term parameters plus filter prefix).
func (idx *Index) SearchParsed(ctx context.Context, opts iteminfo.SearchOptions, scope string, largest bool, limit int, olderThanUnix, newerThanUnix int64, useWildcard bool) []*SearchResult {
	return searchIndexDB(ctx, idx.db, opts, map[string]string{idx.Name: scope}, largest, limit, olderThanUnix, newerThanUnix, useWildcard, nil)
}

// SearchMultiSourcesParsed searches multiple sources using pre-built options. The limit
// applies to all sources together. onProgress may be nil, see SearchQuery.OnProgress.
func SearchMultiSourcesParsed(ctx context.Context, opts iteminfo.SearchOptions, sources []string, sourceScopes map[string]string, largest bool, limit int, olderThanUnix, newerThanUnix int64, useWildcard bool, onProgress func([]*SearchResult)) []*SearchResult {
	scopes := make(map[string]string, len(sources))
	for _, source := range sources {
		scopes[source] = sourceScopes[source]
	}
	return searchIndexDB(ctx, GetIndexDB(), opts, scopes, largest, limit, olderThanUnix, newerThanUnix, useWildcard, onProgress)
}

func searchIndexDB(ctx context.Context, db *dbsql.IndexDB, opts iteminfo.SearchOptions, scopes map[string]string, largest bool, limit int, olderThanUnix, newerThanUnix int64, useWildcard bool, onProgress func([]*SearchResult)) []*SearchResult {
	if db == nil {
		return []*SearchResult{}
	}
	for source, scope := range scopes {
		scopes[source] = utils.AddTrailingSlashIfNotExists(scope)
	}
	if olderThanUnix > 0 {
		opts.ModifiedOlderThan = olderThanUnix
	}
	if newerThanUnix > 0 {
		opts.ModifiedNewerThan = newerThanUnix
	}

	query := dbsql.SearchQuery{
		Options:     opts,
		Scopes:      scopes,
		UseWildcard: useWildcard,
		Largest:     largest,
		Limit:       limit,
	}
	if onProgress != nil {
		query.OnProgress = func(items []dbsql.SearchItem) { onProgress(newSearchResults(items)) }
	}
	items, err := db.Search(ctx, query)
	if err != nil {
		if ctx.Err() == nil {
			logger.Errorf("search failed: %v", err)
		}
		return []*SearchResult{}
	}
	return newSearchResults(items)
}

func newSearchResults(items []dbsql.SearchItem) []*SearchResult {
	results := make([]*SearchResult, len(items))
	for i, item := range items {
		result := &SearchResult{
			Path:       item.Path,
			Type:       item.Type,
			Size:       item.Size,
			Modified:   time.Unix(item.ModTime, 0).Format(time.RFC3339),
			HasPreview: item.HasPreview,
			Source:     item.Source,
		}
		if item.IsDir {
			result.Type = "directory"
		}
		if item.CreatedTime > 0 {
			result.Created = time.Unix(item.CreatedTime, 0).Format(time.RFC3339)
		}
		results[i] = result
	}
	return results
}

// RecentFile is a file with the time it was added or changed, whichever came last.
type RecentFile struct {
	*SearchResult
	Changed string `json:"changed"`
}

// RecentFiles returns the files that were added or changed last, newest first. scopes maps
// each source to the folder to look in.
func RecentFiles(ctx context.Context, scopes map[string]string, showHidden bool, limit int) ([]*RecentFile, error) {
	db := GetIndexDB()
	if db == nil {
		return nil, nil
	}
	query := dbsql.SearchQuery{Scopes: make(map[string]string, len(scopes)), Recent: true, ShowHidden: showHidden, Limit: limit}
	for source, scope := range scopes {
		query.Scopes[source] = utils.AddTrailingSlashIfNotExists(scope)
	}
	items, err := db.Search(ctx, query)
	if err != nil {
		return nil, err
	}
	now := time.Now().Unix()
	files := make([]*RecentFile, len(items))
	for i, result := range newSearchResults(items) {
		changed := dbsql.RecentTime(items[i].ModTime, items[i].CreatedTime, now)
		files[i] = &RecentFile{SearchResult: result, Changed: time.Unix(changed, 0).Format(time.RFC3339)}
	}
	return files, nil
}
