package sql

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"
	"unique"

	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing/iteminfo"
)

// searchIndex mirrors index_items in memory for searching. A substring search has no
// usable SQL index, so every query used to read the whole table through the single index
// database connection. SQLite stays the durable copy: the mirror is loaded from it on
// startup and every write to index_items updates both. The methods that write accept a nil
// receiver, which stands for searching the table because memory is short.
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

func newSearchEntry(parent string, item *SearchItem) searchEntry {
	e := searchEntry{leaf: item.Path[len(parent):], name: item.Name, folded: iteminfo.FoldName(item.Name)}
	e.update(item)
	return e
}

func (e *searchEntry) update(item *SearchItem) {
	e.size = item.Size
	e.created = item.CreatedTime
	e.modified = item.ModTime
	e.mimeType = unique.Make(item.Type)
	e.isDir = item.IsDir
	e.hasPreview = item.HasPreview
}

func (s *searchIndex) upsert(items []SearchItem) {
	if s == nil {
		return
	}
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
		added = append(added, newSearchEntry(parent, item))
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
	if s == nil {
		return
	}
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
	if s == nil {
		return
	}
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
	// Recent ignores names and returns the files that were added or changed last, without
	// hidden ones unless ShowHidden is set.
	Recent     bool
	ShowHidden bool
	// Limit caps the number of results; 0 means no limit.
	Limit int
	// OnProgress, when set, receives the best matches so far while a search takes longer
	// than an instant. It must not block, because the search may hold locks.
	OnProgress func([]SearchItem)
}

// When a search reports its first results, and how often it updates them.
var (
	firstProgress    = 30 * time.Millisecond
	progressInterval = 250 * time.Millisecond
)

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

// RecentTime tells when a file was added or changed, whichever came last: a copy often keeps
// the old modification time. Times in the future, from a wrong clock, do not count.
func RecentTime(modified, created, now int64) int64 {
	if modified > now {
		modified = 0
	}
	if created > now {
		created = 0
	}
	return max(modified, created)
}

func compareRecent(now int64) func(a, b searchCandidate) int {
	recent := func(e *searchEntry) int64 { return RecentTime(e.modified, e.created, now) }
	return func(a, b searchCandidate) int {
		// Not with cmp.Or: comparing the names takes most of the time and is rarely needed.
		if order := cmp.Compare(recent(b.entry), recent(a.entry)); order != 0 {
			return order
		}
		return compareRelevance(a, b)
	}
}

// isHiddenPath reports whether the file or a folder it is in, below the scope, starts with a dot.
func isHiddenPath(scope, parent, leaf string) bool {
	return strings.HasPrefix(leaf, ".") || strings.Contains("/"+strings.TrimPrefix(parent, scope), "/.")
}

// topCandidates keeps the first `limit` candidates in `compare` order without sorting
// (or holding on to) everything that matched.
type topCandidates struct {
	limit   int
	compare func(a, b searchCandidate) int
	items   []searchCandidate
	full    bool // items[:limit] is sorted and worse candidates can be skipped
}

func (t *topCandidates) accepts(c searchCandidate) bool {
	return !t.full || t.compare(c, t.items[t.limit-1]) < 0
}

func (t *topCandidates) add(c searchCandidate) {
	if !t.accepts(c) {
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

// searchRun collects the results of one search.
type searchRun struct {
	query   SearchQuery
	matcher *iteminfo.NameMatcher // nil to accept every name
	top     topCandidates
	// complete reads what the candidates lack before they are used; may be nil
	complete     func() error
	nextProgress time.Time
}

// newSearchRun returns nil for a query that asks for nothing.
func newSearchRun(q SearchQuery) *searchRun {
	run := &searchRun{
		query:        q,
		top:          topCandidates{limit: q.Limit, compare: compareRelevance},
		nextProgress: time.Now().Add(firstProgress),
	}
	if q.Largest {
		run.top.compare = compareSizeDesc
		return run
	}
	if q.Recent {
		run.top.compare = compareRecent(time.Now().Unix())
		return run
	}
	run.matcher = iteminfo.NewNameMatcher(q.Options, q.UseWildcard)
	if run.matcher == nil && !q.Options.HasFilters() {
		return nil
	}
	return run
}

func (r *searchRun) consider(source, parent string, depth int, e *searchEntry) {
	rank := 0
	if r.matcher != nil {
		var ok bool
		if rank, ok = r.matcher.Match(e.name, e.folded); !ok {
			return
		}
	}
	if !e.matchesFilters(&r.query) {
		return
	}
	c := searchCandidate{rank, depth, source, parent, e}
	// Few files get this far, so the paths of the others are not looked at.
	if r.query.Recent && !r.query.ShowHidden && r.top.accepts(c) && isHiddenPath(r.query.Scopes[source], parent, e.leaf) {
		return
	}
	r.top.add(c)
}

// reportProgress is called regularly during a search.
func (r *searchRun) reportProgress() error {
	if r.query.OnProgress == nil || len(r.top.items) == 0 || time.Now().Before(r.nextProgress) {
		return nil
	}
	items, err := r.results()
	if err != nil {
		return err
	}
	r.query.OnProgress(items)
	r.nextProgress = time.Now().Add(progressInterval)
	return nil
}

// results returns the best matches in order.
func (r *searchRun) results() ([]SearchItem, error) {
	r.top.sort()
	if r.complete != nil {
		if err := r.complete(); err != nil {
			return nil, err
		}
	}
	found := r.top.items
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
	return items, nil
}

func (s *searchIndex) search(ctx context.Context, run *searchRun) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	folders := 0
	for source, scope := range run.query.Scopes {
		for parent, dir := range s.sources[source] {
			if folders++; folders%256 == 0 {
				if err := cmp.Or(ctx.Err(), run.reportProgress()); err != nil {
					return err
				}
			}
			inScope := strings.HasPrefix(parent, scope)
			if !inScope && !strings.HasPrefix(scope, parent) {
				continue
			}
			if run.matcher != nil && !run.matcher.MatchesAny(dir.folded) {
				continue
			}
			depth := strings.Count(parent, "/")
			for i := range dir.entries {
				e := &dir.entries[i]
				// Above the scope only the scope folder itself can match.
				if inScope || scope == parent+e.leaf {
					run.consider(source, parent, depth, e)
				}
			}
		}
	}
	return nil
}

func (e *searchEntry) matchesFilters(q *SearchQuery) bool {
	if q.Largest {
		// Folders are only listed when asked for; other type filters do not apply.
		return e.isDir == q.Options.Conditions["dir"] &&
			(q.Options.LargerThan == 0 || e.size > int64(q.Options.LargerThan)*1024*1024) &&
			q.Options.MatchesModified(e.modified)
	}
	if q.Recent {
		return !e.isDir
	}
	return q.Options.MatchesFilters(e.name, e.mimeType.Value(), e.size, e.modified)
}

const selectSearchItems = `
	SELECT source, path, name, size, created_time, mod_time, type, is_dir, has_preview
	FROM index_items`

func scanSearchItem(rows *sql.Rows) (item SearchItem, err error) {
	err = rows.Scan(&item.Source, &item.Path, &item.Name, &item.Size, &item.CreatedTime,
		&item.ModTime, &item.Type, &item.IsDir, &item.HasPreview)
	return item, err
}

// loadSearchIndex builds the in-memory search index from the table.
func (db *IndexDB) loadSearchIndex() error {
	// Held throughout, so that no write is missed between reading a row and storing the index.
	db.mu.Lock()
	defer db.mu.Unlock()
	rows, err := db.db.Query(selectSearchItems)
	if err != nil {
		return err
	}
	defer rows.Close()

	index := newSearchIndex()
	const batchSize = 5000
	batch := make([]SearchItem, 0, batchSize)
	for rows.Next() {
		item, err := scanSearchItem(rows)
		if err != nil {
			return err
		}
		if batch = append(batch, item); len(batch) == batchSize {
			index.upsert(batch)
			batch = batch[:0]
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	index.upsert(batch)
	db.search.Store(index)
	return nil
}

// Search returns the items matching the query, best matches first.
func (db *IndexDB) Search(ctx context.Context, q SearchQuery) ([]SearchItem, error) {
	run := newSearchRun(q)
	if run == nil {
		return nil, nil
	}
	err := ctx.Err()
	if err != nil {
		return nil, err
	}
	if index := db.search.Load(); index != nil {
		err = index.search(ctx, run)
	} else {
		err = db.searchTable(ctx, run)
	}
	if err != nil {
		return nil, err
	}
	return run.results()
}

// searchTable reads the items from the database instead of the in-memory index, which
// needs next to no memory.
func (db *IndexDB) searchTable(ctx context.Context, run *searchRun) error {
	search := db.searchTableSource
	if run.matcher != nil && !run.query.Options.HasFilters() {
		search = db.searchTablePaths
		run.complete = func() error { return db.completeCandidates(run) }
	}
	for source, scope := range run.query.Scopes {
		if err := search(ctx, run, source, scope); err != nil {
			return err
		}
	}
	return nil
}

// searchTablePaths matches the names at the end of the paths. That reads only the primary
// key index and passes paths to Go in blocks, because most of the time a search spends on
// the table goes into handing over rows that do not match. The candidates only have names.
func (db *IndexDB) searchTablePaths(ctx context.Context, run *searchRun, source, scope string) error {
	const blockSize = 2000
	const separator = "\x00" // cannot be part of a path
	from, end := scope, getNextPathPrefix(scope)
	if scope == "/" {
		// The source root is named after the source folder, which its path does not tell.
		root, err := db.GetItem(source, "/")
		if err == nil {
			item := newSearchItem(source, "/", root)
			e := newSearchEntry("", &item)
			run.consider(source, "", 0, &e)
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		from += separator
	}
	var names strings.Builder
	for {
		if err := run.reportProgress(); err != nil {
			return err
		}
		var block, last sql.NullString
		if err := db.queryRowContext(ctx, `
			SELECT group_concat(path, char(0)), max(path) FROM (
				SELECT path FROM index_items WHERE source = ? AND path >= ? AND path < ? ORDER BY path LIMIT ?
			)`, source, from, end, blockSize).Scan(&block, &last); err != nil {
			return err
		}
		if !last.Valid {
			return nil
		}
		from = last.String + separator
		paths := strings.Split(block.String, separator)
		names.Reset()
		for _, path := range paths {
			names.WriteString(baseName(path))
			names.WriteString(separator)
		}
		// Folded together because one large string takes much less time than many small ones.
		folded := iteminfo.FoldName(names.String())
		if !run.matcher.MatchesAny(folded) {
			continue
		}
		for _, path := range paths {
			var foldedName string
			foldedName, folded, _ = strings.Cut(folded, separator)
			rank, ok := run.matcher.Match(baseName(path), foldedName)
			if !ok {
				continue
			}
			path = strings.Clone(path) // so that a match does not keep its block alive
			parent := getParentPath(path)
			e := &searchEntry{leaf: path[len(parent):], name: baseName(path), folded: strings.Clone(foldedName)}
			run.top.add(searchCandidate{rank, strings.Count(parent, "/"), source, parent, e})
		}
	}
}

func baseName(path string) string {
	return strings.TrimSuffix(path[len(getParentPath(path)):], "/")
}

// completeCandidates reads the remaining columns of the best candidates. Items deleted
// since they were found are dropped.
func (db *IndexDB) completeCandidates(run *searchRun) error {
	paths := make(map[string][]string)
	for _, c := range run.top.items {
		paths[c.source] = append(paths[c.source], c.parent+c.entry.leaf)
	}
	found := make(map[string]map[string]*iteminfo.FileInfo)
	for source, sourcePaths := range paths {
		found[source] = make(map[string]*iteminfo.FileInfo)
		for chunk := range slices.Chunk(sourcePaths, 1000) {
			infos, err := db.GetItemsByPaths(source, chunk)
			if err != nil {
				return err
			}
			maps.Copy(found[source], infos)
		}
	}
	run.top.items = slices.DeleteFunc(run.top.items, func(c searchCandidate) bool {
		path := c.parent + c.entry.leaf
		info := found[c.source][path]
		if info == nil {
			return true
		}
		item := newSearchItem(c.source, path, info)
		c.entry.update(&item)
		return false
	})
	run.top.full = false // there may be room again
	return nil
}

// searchTableSource reads all columns, for searches that filter by more than the name.
func (db *IndexDB) searchTableSource(ctx context.Context, run *searchRun, source, scope string) error {
	rows, err := db.QueryContext(ctx, selectSearchItems+` WHERE source = ? AND path >= ? AND path < ?`,
		source, scope, getNextPathPrefix(scope))
	if err != nil {
		return err
	}
	defer rows.Close()
	for count := 1; rows.Next(); count++ {
		if count%256 == 0 {
			if err := run.reportProgress(); err != nil {
				return err
			}
		}
		item, err := scanSearchItem(rows)
		if err != nil {
			return err
		}
		parent := getParentPath(item.Path)
		e := newSearchEntry(parent, &item)
		run.consider(source, parent, strings.Count(parent, "/"), &e)
	}
	return rows.Err()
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
		db.search.Load().remove(source, paths)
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
