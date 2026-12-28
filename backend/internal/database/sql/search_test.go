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

func searchPaths(db *IndexDB, q SearchQuery) []string {
	paths := []string{}
	for _, item := range db.Search(context.Background(), q) {
		paths = append(paths, item.Source+":"+item.Path)
	}
	return paths
}

func searchTerm(db *IndexDB, scopes map[string]string, term string) []string {
	return searchPaths(db, SearchQuery{Options: iteminfo.ParseSearch(term), Scopes: scopes})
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

	expectPaths(t, "best match first, then closest to the root", searchTerm(db, map[string]string{"s1": "/"}, "report"),
		"s1:/docs/old/report", "s1:/report-a.txt", "s1:/docs/report.pdf", "s1:/docs2/report2.txt", "s1:/docs/my report.txt")
	expectPaths(t, "scope", searchTerm(db, map[string]string{"s1": "/docs/"}, "report"),
		"s1:/docs/old/report", "s1:/docs/report.pdf", "s1:/docs/my report.txt")
	expectPaths(t, "scope folder itself, but not its siblings", searchTerm(db, map[string]string{"s1": "/docs/"}, "docs"), "s1:/docs/")
	expectPaths(t, "scope per source", searchTerm(db, map[string]string{"s1": "/docs/old/", "s2": "/a/"}, "report"),
		"s1:/docs/old/report", "s2:/a/report-other.txt")
	expectPaths(t, "unknown source", searchTerm(db, map[string]string{"s3": "/"}, "report"))
	expectPaths(t, "nothing to search for", searchTerm(db, map[string]string{"s1": "/"}, ""))
	expectPaths(t, "filter only", searchTerm(db, map[string]string{"s1": "/"}, "type:folder"),
		"s1:/docs/", "s1:/docs/old/")
}

func TestSearchShortTerms(t *testing.T) {
	db := newSearchTestDB(t, "search_short")
	insertTestFiles(t, db, "s1", "/請求書.pdf", "/見積書.pdf", "/ab.txt", "/xaby.txt")
	scopes := map[string]string{"s1": "/"}
	expectPaths(t, "one character", searchTerm(db, scopes, "書"), "s1:/見積書.pdf", "s1:/請求書.pdf")
	expectPaths(t, "two characters", searchTerm(db, scopes, "請求"), "s1:/請求書.pdf")
	expectPaths(t, "two letters", searchTerm(db, scopes, "AB"), "s1:/ab.txt", "s1:/xaby.txt")
}

func TestSearchLimitKeepsBestMatches(t *testing.T) {
	db := newSearchTestDB(t, "search_limit")
	paths := []string{"/z/z/z/a"}
	for i := range 500 {
		paths = append(paths, fmt.Sprintf("/x%03da.txt", i))
	}
	insertTestFiles(t, db, "s1", paths...)
	got := searchPaths(db, SearchQuery{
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
	expectPaths(t, "files only", searchPaths(db, q), "s1:/d/b.bin", "s1:/c.bin")
	q.Options = iteminfo.ParseSearch("type:folder")
	expectPaths(t, "folders", searchPaths(db, q), "s1:/", "s1:/d/")

	if _, err := db.UpdateFolderSizesIfChanged("s1", map[string]uint64{"/d/": 1000}); err != nil {
		t.Fatal(err)
	}
	expectPaths(t, "after a folder size update", searchPaths(db, q), "s1:/d/", "s1:/")
}

func TestSearchCanceled(t *testing.T) {
	db := newSearchTestDB(t, "search_canceled")
	insertTestFiles(t, db, "s1", "/a.txt")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	q := SearchQuery{Options: iteminfo.ParseSearch("a"), Scopes: map[string]string{"s1": "/"}}
	if got := db.Search(ctx, q); len(got) != 0 {
		t.Errorf("a canceled search returned %v", got)
	}
}

// The index is only correct while it holds exactly what the table holds, whatever
// sequence of writes got it there.
func TestSearchIndexMirrorsTable(t *testing.T) {
	db := newSearchTestDB(t, "search_mirror")
	check := func(step string) {
		t.Helper()
		rows, err := db.Query(`SELECT source, path, name, size, created_time, mod_time, type, is_dir, has_preview FROM index_items`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		table := map[string]SearchItem{}
		for rows.Next() {
			var i SearchItem
			if err := rows.Scan(&i.Source, &i.Path, &i.Name, &i.Size, &i.CreatedTime, &i.ModTime, &i.Type, &i.IsDir, &i.HasPreview); err != nil {
				t.Fatal(err)
			}
			table[i.Source+":"+i.Path] = i
		}
		// A date filter that everything passes lists the whole index.
		found := db.Search(context.Background(), SearchQuery{
			Options: iteminfo.SearchOptions{ModifiedNewerThan: 1},
			Scopes:  map[string]string{"s1": "/", "s2": "/"},
		})
		if len(found) != len(table) {
			t.Fatalf("%s: index has %d items, table has %d", step, len(found), len(table))
		}
		for _, item := range found {
			if want := table[item.Source+":"+item.Path]; item != want {
				t.Fatalf("%s: index has %+v, table has %+v", step, item, want)
			}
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
	expectPaths(t, "search", searchTerm(db, map[string]string{"s1": "/"}, "a"), "s1:/a.txt", "s1:/ab.txt")
}
