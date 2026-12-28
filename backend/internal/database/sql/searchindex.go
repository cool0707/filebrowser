package sql

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"
	"unique"

	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing/iteminfo"
)

// searchIndex mirrors index_items in memory for searching. A substring search has no
// usable SQL index, so every query used to read the whole table through the single index
// database connection. SQLite stays the durable copy: the mirror is loaded from it on
// startup and every write to index_items updates both.
type searchIndex struct {
	mu sync.RWMutex
	// source -> parent path ("/a/b/", "" for the source root itself) -> children
	sources map[string]map[string]*searchDir
}

type searchDir struct {
	entries []searchEntry // sorted by leaf
	// folded holds the folded names of all entries, one per line. The strings of the
	// entries point into it and into one other string, which keeps the memory that a
	// search walks through small and contiguous.
	folded string
}

type searchEntry struct {
	leaf       string // path below the parent, with a trailing slash for directories
	name       string
	folded     string // name in the form iteminfo.FoldName produces
	size       int64
	created    int64
	modified   int64
	mimeType   unique.Handle[string]
	isDir      bool
	hasPreview bool
}

func newSearchIndex() *searchIndex {
	return &searchIndex{sources: make(map[string]map[string]*searchDir)}
}

func compareLeaf(a, b searchEntry) int { return strings.Compare(a.leaf, b.leaf) }

func (e *searchEntry) update(item *SearchItem) {
	e.size = item.Size
	e.created = item.CreatedTime
	e.modified = item.ModTime
	e.mimeType = unique.Make(item.Type)
	e.isDir = item.IsDir
	e.hasPreview = item.HasPreview
}

func (s *searchIndex) upsert(items []SearchItem) {
	type dirKey struct{ source, parent string }
	groups := make(map[dirKey][]*SearchItem)
	for i := range items {
		parent := getParentPath(items[i].Path)
		key := dirKey{items[i].Source, parent}
		groups[key] = append(groups[key], &items[i])
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for key, dirItems := range groups {
		dirs := s.sources[key.source]
		if dirs == nil {
			dirs = make(map[string]*searchDir)
			s.sources[key.source] = dirs
		}
		dir := dirs[key.parent]
		if dir == nil {
			dir = &searchDir{}
			dirs[strings.Clone(key.parent)] = dir
		}
		dir.upsert(key.parent, dirItems)
	}
}

func (d *searchDir) upsert(parent string, items []*SearchItem) {
	var added []searchEntry
	for _, item := range items {
		e := searchEntry{leaf: item.Path[len(parent):], name: item.Name}
		i, found := slices.BinarySearchFunc(d.entries, e, compareLeaf)
		if found && d.entries[i].name == e.name {
			d.entries[i].update(item)
			continue
		}
		e.folded = iteminfo.FoldName(e.name)
		e.update(item)
		added = append(added, e)
	}
	if len(added) == 0 {
		return
	}
	entries := make([]searchEntry, 0, len(d.entries)+len(added))
	entries = append(append(entries, d.entries...), added...)
	slices.SortStableFunc(entries, compareLeaf)
	// The last version of a path wins, as with the SQL upsert.
	kept := entries[:0]
	for i, e := range entries {
		if i+1 == len(entries) || entries[i+1].leaf != e.leaf {
			kept = append(kept, e)
		}
	}
	clear(entries[len(kept):])
	d.entries = kept
	d.pack()
}

// pack copies the strings of the entries into two strings for the whole folder. It also
// releases the strings they came from, such as the full paths of added items.
func (d *searchDir) pack() {
	var leaves, folded strings.Builder
	leavesSize, foldedSize := 0, 0
	for i := range d.entries {
		leavesSize += len(d.entries[i].leaf)
		foldedSize += len(d.entries[i].folded) + 1
	}
	leaves.Grow(leavesSize)
	folded.Grow(foldedSize)
	for i := range d.entries {
		leaves.WriteString(d.entries[i].leaf)
		folded.WriteString(d.entries[i].folded)
		folded.WriteByte('\n')
	}
	restLeaves, restFolded := leaves.String(), folded.String()
	d.folded = restFolded
	for i := range d.entries {
		e := &d.entries[i]
		e.leaf, restLeaves = restLeaves[:len(e.leaf)], restLeaves[len(e.leaf):]
		e.folded, restFolded = restFolded[:len(e.folded)], restFolded[len(e.folded)+1:]
		if name := strings.TrimSuffix(e.leaf, "/"); name == e.name {
			e.name = name
		} else { // the source root: path "/", named after the source folder
			e.name = strings.Clone(e.name)
		}
	}
}

func (s *searchIndex) remove(source string, paths []string) {
	byParent := make(map[string]map[string]struct{})
	for _, path := range paths {
		parent := getParentPath(path)
		if byParent[parent] == nil {
			byParent[parent] = make(map[string]struct{})
		}
		byParent[parent][path[len(parent):]] = struct{}{}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	dirs := s.sources[source]
	for parent, leaves := range byParent {
		dir := dirs[parent]
		if dir == nil {
			continue
		}
		dir.entries = slices.DeleteFunc(dir.entries, func(e searchEntry) bool {
			_, gone := leaves[e.leaf]
			return gone
		})
		if len(dir.entries) == 0 {
			delete(dirs, parent)
		} else {
			dir.pack()
		}
	}
}

func (s *searchIndex) setFolderSizes(source string, sizes map[string]uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for path, size := range sizes {
		parent := getParentPath(path)
		dir := s.sources[source][parent]
		if dir == nil {
			continue
		}
		i, found := slices.BinarySearchFunc(dir.entries, searchEntry{leaf: path[len(parent):]}, compareLeaf)
		if found && dir.entries[i].isDir {
			dir.entries[i].size = int64(size)
		}
	}
}

// SearchItem is an indexed file or folder.
type SearchItem struct {
	Source      string
	Path        string
	Name        string
	Size        int64
	CreatedTime int64
	ModTime     int64
	Type        string
	IsDir       bool
	HasPreview  bool
}

// SearchQuery selects items from the index.
type SearchQuery struct {
	Options iteminfo.SearchOptions
	// Scopes maps each source to search to the folder to search below ("/a/b/").
	Scopes      map[string]string
	UseWildcard bool
	// Largest ignores names and returns the largest items first.
	Largest bool
	// Limit caps the number of results; 0 means no limit.
	Limit int
}

type searchCandidate struct {
	rank   int
	depth  int
	source string
	parent string
	entry  *searchEntry
}

// compareRelevance orders better name matches first, then items closer to the root.
func compareRelevance(a, b searchCandidate) int {
	return cmp.Or(
		cmp.Compare(a.rank, b.rank),
		cmp.Compare(a.depth, b.depth),
		strings.Compare(a.entry.folded, b.entry.folded),
		strings.Compare(a.parent, b.parent),
		strings.Compare(a.entry.leaf, b.entry.leaf),
		strings.Compare(a.source, b.source),
	)
}

func compareSizeDesc(a, b searchCandidate) int {
	return cmp.Or(cmp.Compare(b.entry.size, a.entry.size), compareRelevance(a, b))
}

// topCandidates keeps the first `limit` candidates in `compare` order without sorting
// (or holding on to) everything that matched.
type topCandidates struct {
	limit   int
	compare func(a, b searchCandidate) int
	items   []searchCandidate
	full    bool // items[:limit] is sorted and worse candidates can be skipped
}

func (t *topCandidates) add(c searchCandidate) {
	if t.full && t.compare(c, t.items[t.limit-1]) >= 0 {
		return
	}
	t.items = append(t.items, c)
	if t.limit > 0 && len(t.items) >= 2*t.limit {
		t.sort()
	}
}

func (t *topCandidates) sort() []searchCandidate {
	slices.SortFunc(t.items, t.compare)
	if t.limit > 0 && len(t.items) >= t.limit {
		t.items = t.items[:t.limit]
		t.full = true
	}
	return t.items
}

// search returns the best matches in order. It returns nothing once ctx is done.
func (s *searchIndex) search(ctx context.Context, q SearchQuery) []SearchItem {
	matcher := iteminfo.NewNameMatcher(q.Options, q.UseWildcard)
	if matcher == nil && !q.Largest && !q.Options.HasFilters() {
		return nil
	}
	top := topCandidates{limit: q.Limit, compare: compareRelevance}
	if q.Largest {
		matcher = nil
		top.compare = compareSizeDesc
	}

	s.mu.RLock()
	defer s.mu.RUnlock()
	for source, scope := range q.Scopes {
		for parent, dir := range s.sources[source] {
			if ctx.Err() != nil {
				return nil
			}
			inScope := strings.HasPrefix(parent, scope)
			if !inScope && !strings.HasPrefix(scope, parent) {
				continue
			}
			if matcher != nil && !matcher.MatchesAny(dir.folded) {
				continue
			}
			depth := strings.Count(parent, "/")
			for i := range dir.entries {
				e := &dir.entries[i]
				// Above the scope only the scope folder itself can match.
				if !inScope && scope != parent+e.leaf {
					continue
				}
				rank := 0
				if matcher != nil {
					var ok bool
					if rank, ok = matcher.Match(e.name, e.folded); !ok {
						continue
					}
				}
				if !e.matchesFilters(&q) {
					continue
				}
				top.add(searchCandidate{rank, depth, source, parent, e})
			}
		}
	}

	found := top.sort()
	items := make([]SearchItem, len(found))
	for i, c := range found {
		items[i] = SearchItem{
			Source:      c.source,
			Path:        c.parent + c.entry.leaf,
			Name:        c.entry.name,
			Size:        c.entry.size,
			CreatedTime: c.entry.created,
			ModTime:     c.entry.modified,
			Type:        c.entry.mimeType.Value(),
			IsDir:       c.entry.isDir,
			HasPreview:  c.entry.hasPreview,
		}
	}
	return items
}

func (e *searchEntry) matchesFilters(q *SearchQuery) bool {
	if q.Largest {
		// Folders are only listed when asked for; other type filters do not apply.
		return e.isDir == q.Options.Conditions["dir"] &&
			(q.Options.LargerThan == 0 || e.size > int64(q.Options.LargerThan)*1024*1024) &&
			q.Options.MatchesModified(e.modified)
	}
	return q.Options.MatchesFilters(e.name, e.mimeType.Value(), e.size, e.modified)
}

// loadSearchIndex fills the in-memory search index from the table.
func (db *IndexDB) loadSearchIndex() error {
	rows, err := db.Query(`
	SELECT source, path, name, size, created_time, mod_time, type, is_dir, has_preview
	FROM index_items`)
	if err != nil {
		return err
	}
	defer rows.Close()

	const batchSize = 5000
	batch := make([]SearchItem, 0, batchSize)
	for rows.Next() {
		var item SearchItem
		if err := rows.Scan(&item.Source, &item.Path, &item.Name, &item.Size, &item.CreatedTime,
			&item.ModTime, &item.Type, &item.IsDir, &item.HasPreview); err != nil {
			return err
		}
		if batch = append(batch, item); len(batch) == batchSize {
			db.search.upsert(batch)
			batch = batch[:0]
		}
	}
	db.search.upsert(batch)
	return rows.Err()
}

// Search returns the items matching the query, best matches first.
func (db *IndexDB) Search(ctx context.Context, q SearchQuery) []SearchItem {
	return db.search.search(ctx, q)
}

// deleteItems runs a DELETE on index_items and drops the deleted rows from the search
// index. It returns how many rows were deleted.
func (db *IndexDB) deleteItems(query string, args ...interface{}) (int, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	rows, err := db.db.Query(query+" RETURNING source, path", args...)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	deleted := make(map[string][]string)
	count := 0
	for rows.Next() {
		var source, path string
		if err := rows.Scan(&source, &path); err != nil {
			return 0, err
		}
		deleted[source] = append(deleted[source], path)
		count++
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for source, paths := range deleted {
		db.search.remove(source, paths)
	}
	return count, nil
}

// dropLegacySearchIndex removes the FTS5 table and triggers that the former
// indexSqlConfig.fts5 option created; they would only slow down indexing.
func (db *IndexDB) dropLegacySearchIndex() error {
	_, err := db.Exec(`
	DROP TRIGGER IF EXISTS index_items_fts_ai;
	DROP TRIGGER IF EXISTS index_items_fts_ad;
	DROP TRIGGER IF EXISTS index_items_fts_au;
	DROP TABLE IF EXISTS index_items_fts;
	`)
	return err
}
