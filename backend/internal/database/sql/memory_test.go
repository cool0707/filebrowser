package sql

import (
	"testing"

	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

func TestPlanMemory(t *testing.T) {
	tests := []struct {
		desc               string
		availableMB, dbMB  int64
		loaded             bool
		wantCacheMB        int64
		wantSearchInMemory bool
	}{
		{"new database", 1000, 0, false, 250, true},
		{"a million items on a normal server", 8000, 350, false, 1912, true},
		{"a million items in a small container", 400, 350, false, 100, false},
		{"not loaded just above the limit", 600, 350, false, 150, false},
		{"kept above that limit once loaded", 600, 350, true, 62, true},
		{"dropped when memory runs out", 400, 350, true, 100, false},
		{"hardly any memory", 10, 350, false, 8, false},
	}
	for _, tt := range tests {
		got := planMemory(tt.availableMB*megabyte, tt.dbMB*megabyte, tt.loaded)
		if got.cacheBytes/megabyte != tt.wantCacheMB || got.searchInMemory != tt.wantSearchInMemory {
			t.Errorf("%s: got a cache of %d MB, search in memory %v, want %d MB, %v", tt.desc,
				got.cacheBytes/megabyte, got.searchInMemory, tt.wantCacheMB, tt.wantSearchInMemory)
		}
	}
}

func TestCacheSizeReachesSQLite(t *testing.T) {
	for _, journalMode := range []string{"OFF", "WAL"} {
		t.Run(journalMode, func(t *testing.T) {
			defer pushTestIndexConfig(t, t.TempDir(), testIndexSQLConfig(settings.IndexStartupIntegrityOff))()
			db, _, err := NewIndexDB("cache_size", journalMode, 1000, 32, false)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			connections := db.db.Stats().MaxOpenConnections
			for range connections {
				conn, err := db.db.Conn(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				defer conn.Close()
				var size int
				if err := conn.QueryRowContext(t.Context(), "PRAGMA cache_size").Scan(&size); err != nil {
					t.Fatal(err)
				}
				if want := -32 * 1024 / connections; size != want { // negative: KiB
					t.Errorf("cache_size = %d, want %d", size, want)
				}
			}
		})
	}
}

func TestSearchIndexIsDroppedAndReloaded(t *testing.T) {
	db := newSearchTestDB(t, "search_reload")
	insertTestFiles(t, db, "s1", "/a.txt", "/b.txt")
	db.setSearchInMemory(false)
	if db.search.Load() != nil {
		t.Fatal("the search index is still in memory")
	}
	insertTestFiles(t, db, "s1", "/ab.txt")
	if err := db.DeleteItem("s1", "/a.txt", false); err != nil {
		t.Fatal(err)
	}
	db.setSearchInMemory(true)
	expectPaths(t, "writes made meanwhile", searchTerm(t, db, map[string]string{"s1": "/"}, "b"), "s1:/b.txt", "s1:/ab.txt")
}
