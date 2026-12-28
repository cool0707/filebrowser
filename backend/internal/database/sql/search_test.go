package sql

import (
	"context"
	"fmt"
	"math/rand"
	"slices"
	"testing"
	"time"

	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing/iteminfo"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

func newSearchTestDB(t *testing.T, name string) *IndexDB {
	t.Helper()
	pop := pushTestIndexConfig(t, t.TempDir(), testIndexSQLConfig(settings.IndexStartupIntegrityOff))
	t.Cleanup(pop)
	return openSearchTestDB(t, name)
}

func openSearchTestDB(t *testing.T, name string) *IndexDB {
	t.Helper()
	db, _, err := NewIndexDB(name, "OFF", 1000, 32, false)
	if err != nil {
		t.Fatalf("NewIndexDB: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func testFile(path string) *iteminfo.FileInfo {
	parent := getParentPath(path)
	info := &iteminfo.FileInfo{Path: path, ItemInfo: iteminfo.ItemInfo{
		Name: path[len(parent):], Type: "text/plain", ModTime: time.Unix(1, 0),
	}}
	if path[len(path)-1] == '/' {
		info.Name = info.Name[:len(info.Name)-1]
		info.Type = "directory"
	}
	return info
}

func insertTestFiles(t *testing.T, db *IndexDB, source string, paths ...string) {
	t.Helper()
	items := make([]*iteminfo.FileInfo, len(paths))
	for i, path := range paths {
		items[i] = testFile(path)
	}
	if err := db.BulkInsertItems(source, items); err != nil {
		t.Fatalf("BulkInsertItems: %v", err)
	}
}

// searchBoth searches the in-memory index and the table, which must agree.
func searchBoth(t *testing.T, db *IndexDB, q SearchQuery) []SearchItem {
	t.Helper()
	index := db.search.Load()
	if index == nil {
		t.Fatal("the search index is not in memory")
	}
	inMemory, err := db.Search(context.Background(), q)
	if err != nil {
		t.Fatal(err)
	}
	db.search.Store(nil)
	inTable, err := db.Search(context.Background(), q)
	db.search.Store(index)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(inMemory, inTable) {
		t.Errorf("the index and the table disagree: %+v and %+v", inMemory, inTable)
	}
	return inMemory
}

func searchPaths(t *testing.T, db *IndexDB, q SearchQuery) []string {
	t.Helper()
	paths := []string{}
	for _, item := range searchBoth(t, db, q) {
		paths = append(paths, item.Source+":"+item.Path)
	}
	return paths
}

func searchTerm(t *testing.T, db *IndexDB, scopes map[string]string, term string) []string {
	t.Helper()
	return searchPaths(t, db, SearchQuery{Options: iteminfo.ParseSearch(term), Scopes: scopes})
}

func expectPaths(t *testing.T, desc string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s: got %q, want %q", desc, got, want)
	}
}

func TestSearchScopesAndOrder(t *testing.T) {
	db := newSearchTestDB(t, "search_scopes")
	insertTestFiles(t, db, "s1", "/docs/", "/docs/old/", "/docs/old/report", "/docs/my report.txt",
		"/docs/report.pdf", "/report-a.txt", "/docs2/report2.txt")
	insertTestFiles(t, db, "s2", "/a/report-other.txt")

	expectPaths(t, "best match first, then closest to the root", searchTerm(t, db, map[string]string{"s1": "/"}, "report"),
		"s1:/docs/old/report", "s1:/report-a.txt", "s1:/docs/report.pdf", "s1:/docs2/report2.txt", "s1:/docs/my report.txt")
	expectPaths(t, "scope", searchTerm(t, db, map[string]string{"s1": "/docs/"}, "report"),
		"s1:/docs/old/report", "s1:/docs/report.pdf", "s1:/docs/my report.txt")
	expectPaths(t, "scope folder itself, but not its siblings", searchTerm(t, db, map[string]string{"s1": "/docs/"}, "docs"), "s1:/docs/")
	expectPaths(t, "scope per source", searchTerm(t, db, map[string]string{"s1": "/docs/old/", "s2": "/a/"}, "report"),
		"s1:/docs/old/report", "s2:/a/report-other.txt")
	expectPaths(t, "unknown source", searchTerm(t, db, map[string]string{"s3": "/"}, "report"))
	expectPaths(t, "nothing to search for", searchTerm(t, db, map[string]string{"s1": "/"}, ""))
	expectPaths(t, "filter only", searchTerm(t, db, map[string]string{"s1": "/"}, "type:folder"),
		"s1:/docs/", "s1:/docs/old/")
}

func TestSearchShortTerms(t *testing.T) {
	db := newSearchTestDB(t, "search_short")
	insertTestFiles(t, db, "s1", "/請求書.pdf", "/見積書.pdf", "/ab.txt", "/xaby.txt")
	scopes := map[string]string{"s1": "/"}
	expectPaths(t, "one character", searchTerm(t, db, scopes, "書"), "s1:/見積書.pdf", "s1:/請求書.pdf")
	expectPaths(t, "two characters", searchTerm(t, db, scopes, "請求"), "s1:/請求書.pdf")
	expectPaths(t, "two letters", searchTerm(t, db, scopes, "AB"), "s1:/ab.txt", "s1:/xaby.txt")
}

func TestSearchLimitKeepsBestMatches(t *testing.T) {
	db := newSearchTestDB(t, "search_limit")
	paths := []string{"/z/z/z/a"}
	for i := range 500 {
		paths = append(paths, fmt.Sprintf("/x%03da.txt", i))
	}
	insertTestFiles(t, db, "s1", paths...)
	got := searchPaths(t, db, SearchQuery{
		Options: iteminfo.ParseSearch("a"), Scopes: map[string]string{"s1": "/"}, Limit: 3,
	})
	expectPaths(t, "limit", got, "s1:/z/z/z/a", "s1:/x000a.txt", "s1:/x001a.txt")
}

func TestSearchLargest(t *testing.T) {
	db := newSearchTestDB(t, "search_largest")
	for path, size := range map[string]int64{"/": 900, "/d/": 600, "/d/a.bin": 100, "/d/b.bin": 300, "/c.bin": 200} {
		info := testFile(path)
		info.Size = size
		if err := db.InsertItem("s1", path, info); err != nil {
			t.Fatal(err)
		}
	}
	q := SearchQuery{Options: iteminfo.ParseSearch(""), Scopes: map[string]string{"s1": "/"}, Largest: true, Limit: 2}
	expectPaths(t, "files only", searchPaths(t, db, q), "s1:/d/b.bin", "s1:/c.bin")
	q.Options = iteminfo.ParseSearch("type:folder")
	expectPaths(t, "folders", searchPaths(t, db, q), "s1:/", "s1:/d/")

	if _, err := db.UpdateFolderSizesIfChanged("s1", map[string]uint64{"/d/": 1000}); err != nil {
		t.Fatal(err)
	}
	expectPaths(t, "after a folder size update", searchPaths(t, db, q), "s1:/d/", "s1:/")
}

func TestSearchCanceled(t *testing.T) {
	db := newSearchTestDB(t, "search_canceled")
	insertTestFiles(t, db, "s1", "/a.txt")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	q := SearchQuery{Options: iteminfo.ParseSearch("a"), Scopes: map[string]string{"s1": "/"}}
	if got, err := db.Search(ctx, q); err == nil {
		t.Errorf("a canceled search returned %v", got)
	}
}

// The index is only correct while it holds exactly what the table holds, whatever
// sequence of writes got it there.
func TestSearchIndexMirrorsTable(t *testing.T) {
	db := newSearchTestDB(t, "search_mirror")
	check := func(step string) {
		t.Helper()
		// A date filter that everything passes lists the whole index.
		searchBoth(t, db, SearchQuery{
			Options: iteminfo.SearchOptions{ModifiedNewerThan: 1},
			Scopes:  map[string]string{"s1": "/", "s2": "/"},
		})
		if t.Failed() {
			t.Fatalf("after %s", step)
		}
	}

	r := rand.New(rand.NewSource(1))
	randomPath := func() string {
		path := "/"
		for range r.Intn(3) {
			path += fmt.Sprintf("d%d/", r.Intn(4))
		}
		if r.Intn(4) > 0 {
			path += fmt.Sprintf("File %d.txt", r.Intn(20))
		}
		return path
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for round := range 150 {
		source := []string{"s1", "s2"}[r.Intn(2)]
		var items []*iteminfo.FileInfo
		for range r.Intn(40) {
			info := testFile(randomPath())
			if info.Path == "/" {
				info.Name = "root of " + source
			}
			info.Size = int64(r.Intn(1000))
			info.HasPreview = r.Intn(2) == 0
			items = append(items, info)
		}
		must(db.BulkInsertItems(source, items))
		if len(items) > 0 {
			must(db.InsertItem(source, items[0].Path, items[0]))
		}
		check(fmt.Sprintf("round %d insert", round))

		// Pretend that some rows were not seen by the latest scan.
		_, err := db.Exec(`UPDATE index_items SET last_updated = CASE WHEN rowid % 3 = 0 THEN 10 ELSE last_updated END`)
		must(err)
		switch r.Intn(7) {
		case 0:
			must(db.DeleteItem(source, randomPath(), false))
		case 1:
			must(db.DeleteItem(source, fmt.Sprintf("/d%d/", r.Intn(4)), true))
		case 2:
			_, err = db.DeleteStaleEntries(source, "/d1/", 100, false)
		case 3:
			_, err = db.DeleteStaleFolders(source, "/", 100, true)
		case 4:
			_, err = db.DeleteStaleFilesInDirs(source, []string{"/", "/d2/"}, 100)
		case 5:
			_, err = db.DeleteStaleItemsOlderThan(time.Hour)
		case 6:
			_, err = db.UpdateFolderSizesIfChanged(source, map[string]uint64{"/d1/": uint64(round), "/d2/d1/": 7, "/File 1.txt": 5})
		}
		must(err)
		check(fmt.Sprintf("round %d", round))
	}

	must(db.Close())
	db = openSearchTestDB(t, "search_mirror")
	check("reopened")
}

func TestNewIndexDBDropsLegacyFTSIndex(t *testing.T) {
	db := newSearchTestDB(t, "search_legacy")
	insertTestFiles(t, db, "s1", "/a.txt")
	// The objects that indexSqlConfig.fts5 used to create.
	if _, err := db.Exec(`
	ALTER TABLE index_items ADD COLUMN spath TEXT GENERATED ALWAYS AS (source || ':' || path) VIRTUAL;
	CREATE VIRTUAL TABLE index_items_fts USING fts5(name, spath, content='index_items', content_rowid='rowid', tokenize='trigram', detail=none);
	CREATE TRIGGER index_items_fts_ai AFTER INSERT ON index_items BEGIN
		INSERT INTO index_items_fts(rowid, name, spath) VALUES (new.rowid, new.name, new.spath);
	END;`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db = openSearchTestDB(t, "search_legacy")
	var leftovers int
	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE name LIKE 'index_items_fts%'`).Scan(&leftovers); err != nil {
		t.Fatal(err)
	}
	if leftovers != 0 {
		t.Errorf("%d FTS objects are left", leftovers)
	}
	insertTestFiles(t, db, "s1", "/ab.txt")
	expectPaths(t, "search", searchTerm(t, db, map[string]string{"s1": "/"}, "a"), "s1:/a.txt", "s1:/ab.txt")
}

func TestSearchReportsProgress(t *testing.T) {
	defer func(delay, interval time.Duration) { firstProgress, progressInterval = delay, interval }(firstProgress, progressInterval)
	firstProgress, progressInterval = 0, 0
	db := newSearchTestDB(t, "search_progress")
	var paths []string
	for i := range 6000 {
		paths = append(paths, fmt.Sprintf("/d%04d/a%d.txt", i, i%7))
	}
	insertTestFiles(t, db, "s1", paths...)

	check := func(desc, term string) {
		t.Helper()
		var reports [][]SearchItem
		final, err := db.Search(context.Background(), SearchQuery{
			Options: iteminfo.ParseSearch(term), Scopes: map[string]string{"s1": "/"}, Limit: 10,
			OnProgress: func(items []SearchItem) { reports = append(reports, items) },
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(reports) == 0 || len(final) != 10 {
			t.Fatalf("%s: got %d reports and %d results", desc, len(reports), len(final))
		}
		for _, item := range reports[0] {
			if item.Type != "text/plain" || item.ModTime != 1 {
				t.Fatalf("%s: incomplete item reported: %+v", desc, item)
			}
		}
		// Reporting must not change what is found in the end.
		silent, err := db.Search(context.Background(), SearchQuery{
			Options: iteminfo.ParseSearch(term), Scopes: map[string]string{"s1": "/"}, Limit: 10,
		})
		if err != nil || !slices.Equal(silent, final) {
			t.Fatalf("%s: got %v with progress and %v without (%v)", desc, final, silent, err)
		}
	}
	check("memory", "a")
	inMemory := db.search.Swap(nil)
	defer db.search.Store(inMemory)
	check("table", "a")
	check("table with a filter", "a type:file")
}

func TestReadsDoNotWaitForWritesInWALMode(t *testing.T) {
	defer pushTestIndexConfig(t, t.TempDir(), testIndexSQLConfig(settings.IndexStartupIntegrityOff))()
	db, _, err := NewIndexDB("wal_reads", "WAL", 1000, 32, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	insertTestFiles(t, db, "src", "/a.txt")

	// The state in the middle of BulkInsertItems.
	db.mu.Lock()
	defer db.mu.Unlock()
	tx, err := db.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec("DELETE FROM index_items"); err != nil {
		t.Fatal(err)
	}

	found := make(chan bool, 1)
	go func() {
		item, err := db.GetItem("src", "/a.txt")
		found <- err == nil && item != nil
	}()
	select {
	case ok := <-found:
		if !ok {
			t.Error("the committed item was not found")
		}
	case <-time.After(5 * time.Second):
		t.Error("reading waits for the write")
	}
}

func TestSearchRecent(t *testing.T) {
	db := newSearchTestDB(t, "search_recent")
	now := time.Now().Unix()
	insert := func(path string, modified, created int64) {
		t.Helper()
		info := testFile(path)
		info.ModTime = time.Unix(modified, 0)
		if created > 0 {
			at := time.Unix(created, 0)
			info.Created = &at
		}
		if err := db.InsertItem("s1", path, info); err != nil {
			t.Fatal(err)
		}
	}
	insert("/docs/", now, 0)
	insert("/docs/changed", now-10, now-500)
	insert("/docs/old copied now", now-9000, now-5)
	insert("/docs/old", now-9000, now-9000)
	insert("/docs/wrong clock", now+90000, now-20)
	insert("/docs/.hidden", now-1, 0)
	insert("/.git/objects/a", now-1, 0)
	insert("/other", now-30, 0)

	q := SearchQuery{Scopes: map[string]string{"s1": "/"}, Recent: true, Limit: 4}
	expectPaths(t, "newest first", searchPaths(t, db, q),
		"s1:/docs/old copied now", "s1:/docs/changed", "s1:/docs/wrong clock", "s1:/other")
	q.Scopes = map[string]string{"s1": "/docs/"}
	expectPaths(t, "scope", searchPaths(t, db, q),
		"s1:/docs/old copied now", "s1:/docs/changed", "s1:/docs/wrong clock", "s1:/docs/old")
	q.Scopes = map[string]string{"s1": "/.git/"}
	expectPaths(t, "a scope that is hidden itself", searchPaths(t, db, q), "s1:/.git/objects/a")
	q = SearchQuery{Scopes: map[string]string{"s1": "/"}, Recent: true, ShowHidden: true, Limit: 2}
	expectPaths(t, "with hidden files", searchPaths(t, db, q), "s1:/docs/.hidden", "s1:/.git/objects/a")
}

func BenchmarkSearchRecent(b *testing.B) {
	index := newSearchIndex()
	items := make([]SearchItem, 0, 1_000_000)
	for i := range cap(items) {
		path := fmt.Sprintf("/user%d/folder%d/some file name %d.jpg", i%50, i/500, i)
		items = append(items, SearchItem{Source: "s1", Path: path, Name: baseName(path), Type: "image/jpeg",
			ModTime: rand.Int63n(1e9), CreatedTime: rand.Int63n(1e9)})
	}
	index.upsert(items)
	for b.Loop() {
		if err := index.search(b.Context(), newSearchRun(SearchQuery{Scopes: map[string]string{"s1": "/"}, Recent: true, Limit: 200})); err != nil {
			b.Fatal(err)
		}
	}
}
