package indexing

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

// newWalkTestIndex returns an index that reads its source, unlike a mock.
func newWalkTestIndex(t *testing.T, name string) *Index {
	t.Helper()
	idx := newRestoreTestIndex(t, name, nil, nil)
	idx.mock = false
	return idx
}

func writeTestFile(t *testing.T, idx *Index, path, content string) {
	t.Helper()
	path = filepath.Join(idx.Path, path)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// makeTestTree writes folders of different sizes and depths, with files that must be
// opened to tell their type.
func makeTestTree(t *testing.T, idx *Index) {
	t.Helper()
	for i := range 12 {
		for j := range i * 5 {
			writeTestFile(t, idx, fmt.Sprintf("top/d%d/e%d/f%d.txt", i, j%3, j), "text")
			writeTestFile(t, idx, fmt.Sprintf("top/d%d/unknown%d.zzz", i, j), "%PDF-1.4 "+fmt.Sprint(j))
		}
	}
	writeTestFile(t, idx, "top/picture.jpg", "x")
}

// indexedRows returns a line for each indexed item below /top/.
func indexedRows(t *testing.T, idx *Index) []string {
	t.Helper()
	rows, err := idx.db.Query("SELECT path, size, mod_time, type, has_preview FROM index_items WHERE path >= '/top/' AND path < '/top0' ORDER BY path")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var path, fileType string
		var size, modTime int64
		var preview bool
		if err := rows.Scan(&path, &size, &modTime, &fileType, &preview); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, fmt.Sprintln(path, size, modTime, fileType, preview))
	}
	return lines
}

func topScanner(idx *Index) *Scanner {
	s := &Scanner{scanPath: "/top/", idx: idx}
	idx.scanners = map[string]*Scanner{"/top/": s}
	return s
}

// makeStale makes the indexed rows look as if they came from an earlier scan.
func makeStale(t *testing.T, idx *Index) {
	t.Helper()
	if _, err := idx.db.Exec("UPDATE index_items SET last_updated = 1"); err != nil {
		t.Fatal(err)
	}
}

func TestWalkIndexesTheSameAsASequentialScan(t *testing.T) {
	idx := newWalkTestIndex(t, "walk_same")
	makeTestTree(t, idx)

	s := topScanner(idx)
	s.prepareScanState()
	if _, _, err := idx.indexDirectory("/top/", Options{Recursive: true, IsRoutineScan: true}, s); err != nil {
		t.Fatal(err)
	}
	s.flushBatch()
	want := indexedRows(t, idx)
	if len(want) < 600 {
		t.Fatalf("only %d items are indexed", len(want))
	}

	if err := idx.db.DeleteItem(idx.Name, "/top/", true); err != nil {
		t.Fatal(err)
	}
	s = topScanner(idx)
	s.executeScan()
	if got := indexedRows(t, idx); !slices.Equal(got, want) {
		t.Errorf("the scans disagree: %d and %d items", len(got), len(want))
	}
	if s.lastScanned.IsZero() {
		t.Error("the scan is not marked as finished")
	}
}

func TestFullScanOpensOnlyChangedFiles(t *testing.T) {
	idx := newWalkTestIndex(t, "walk_reuse")
	writeTestFile(t, idx, "top/same.zzz", "%PDF-1.4")
	writeTestFile(t, idx, "top/changed.zzz", "%PDF-1.4")
	topScanner(idx).executeScan()

	// A type that only the index knows shows which of the files were opened again.
	if _, err := idx.db.Exec("UPDATE index_items SET type = 'indexed' WHERE is_dir = 0"); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, idx, "top/changed.zzz", "%PDF-1.4 and more")
	if err := os.Chtimes(filepath.Join(idx.Path, "top/changed.zzz"), time.Time{}, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	topScanner(idx).executeScan()
	for path, want := range map[string]string{"/top/same.zzz": "indexed", "/top/changed.zzz": "application/pdf"} {
		if item, ok := idx.GetReducedMetadata(path, false); !ok || item.Type != want {
			t.Errorf("%s: got %+v, want the type %s", path, item, want)
		}
	}
}

func TestStoppedScanDeletesNothingAndRunsAgain(t *testing.T) {
	idx := newWalkTestIndex(t, "walk_stop")
	makeTestTree(t, idx)
	topScanner(idx).executeScan()
	want := indexedRows(t, idx)
	makeStale(t, idx)

	s := topScanner(idx)
	idx.stopScheduler()
	s.executeScan()
	if got := indexedRows(t, idx); !slices.Equal(got, want) {
		t.Errorf("%d of %d items are left", len(got), len(want))
	}
	if !s.lastScanned.IsZero() || !idx.needsAdaptiveBootstrap() {
		t.Error("the stopped scan counts as finished")
	}
}

func TestOfflineSourceDeletesNothing(t *testing.T) {
	idx := newWalkTestIndex(t, "walk_offline")
	makeTestTree(t, idx)
	s := topScanner(idx)
	s.executeScan()
	want := indexedRows(t, idx)
	makeStale(t, idx)
	if err := os.Rename(idx.Path, idx.Path+"-offline"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(idx.Path + "-offline") })

	for _, scan := range []string{"quick", "full"} {
		s.executeScan()
		if got := indexedRows(t, idx); !slices.Equal(got, want) {
			t.Errorf("%s scan: %d of %d items are left", scan, len(got), len(want))
		}
		if idx.scanners["/top/"] == nil {
			t.Fatalf("%s scan: the scanner is gone", scan)
		}
		if s.fullScanCounter != 0 {
			t.Errorf("%s scan: the next one is not a full scan", scan)
		}
	}
	root := &Scanner{scanPath: "/", idx: idx}
	root.checkForNewChildDirectories()
	if idx.scanners["/top/"] == nil {
		t.Error("the root scan removed the scanner")
	}
}

func TestUnreadableDirectoryKeepsItsItems(t *testing.T) {
	idx := newWalkTestIndex(t, "walk_unreadable")
	writeTestFile(t, idx, "top/bad/sub/file.txt", "x")
	writeTestFile(t, idx, "top/gone/file.txt", "x")
	topScanner(idx).executeScan()
	makeStale(t, idx)
	if err := os.RemoveAll(filepath.Join(idx.Path, "top/gone")); err != nil {
		t.Fatal(err)
	}

	s := topScanner(idx)
	s.scanStartTime = time.Now().Unix()
	s.directoryFailed("/top/bad/", errors.New("input/output error"))
	s.directoryFailed("/top/gone/", os.ErrNotExist)
	s.purgeStaleEntries(false, false)
	if s.aborted() {
		t.Error("one unreadable directory ends the scan")
	}
	for path, want := range map[string]bool{"/top/bad/sub/file.txt": true, "/top/gone/file.txt": false} {
		if _, ok := idx.GetReducedMetadata(path, false); ok != want {
			t.Errorf("%s: indexed %v, want %v", path, ok, want)
		}
	}
}

func TestSerialPassSkipsFinishedScanners(t *testing.T) {
	idx := newWalkTestIndex(t, "walk_resume")
	writeTestFile(t, idx, "a/file.txt", "x")
	writeTestFile(t, idx, "b/file.txt", "x")
	idx.setupMultiScannerEx(false, false)
	finished := time.Now().Add(-time.Minute)
	idx.scanners["/a/"].lastScanned = finished

	idx.runSerialScanPass(false)
	if got := idx.scanners["/a/"].lastScanned; !got.Equal(finished) {
		t.Error("a finished folder was scanned again")
	}
	if idx.scanners["/b/"].lastScanned.IsZero() {
		t.Error("the missing folder was not scanned")
	}
}

func TestWaitUntilReachable(t *testing.T) {
	defer func(d time.Duration) { reachableRetry = d }(reachableRetry)
	reachableRetry = time.Millisecond
	path := filepath.Join(t.TempDir(), "share")
	idx := &Index{Source: settings.Source{Name: "wait", Path: path}, schedulerStop: make(chan struct{})}
	time.AfterFunc(20*time.Millisecond, func() { _ = os.Mkdir(path, 0o755) })
	if !idx.waitUntilReachable() {
		t.Error("gave up on the source")
	}
	_ = os.Remove(path)
	time.AfterFunc(20*time.Millisecond, idx.stopScheduler)
	if idx.waitUntilReachable() {
		t.Error("the source is gone")
	}
}

// What was read ahead during a short outage must not look deleted once it is over.
func TestWalkReadsAgainAfterAnOutage(t *testing.T) {
	idx := newWalkTestIndex(t, "walk_outage")
	writeTestFile(t, idx, "top/sub/file.zzz", "%PDF-1.4")
	source, away := filepath.Join(idx.Path, "top"), filepath.Join(idx.Path, "away")
	if err := os.Rename(source, away); err != nil {
		t.Fatal(err)
	}
	w := newWalk(idx, Options{Recursive: true, IsRoutineScan: true}, idx.schedulerStop)
	defer w.close()
	w.mu.Lock()
	dir := w.addDirLocked("/top/sub/", nil, nil)
	w.finishLocked(dir)
	err := dir.listing.err
	w.mu.Unlock()
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("got %v during the outage", err)
	}
	if err := os.Rename(away, source); err != nil {
		t.Fatal(err)
	}

	listing := w.take("/top/sub/")
	if listing.err != nil || len(listing.files) != 1 || listing.known["file.zzz"] == nil {
		t.Errorf("got %+v", listing)
	}

	s := topScanner(idx)
	s.directoryFailed("/top/sub/", os.ErrNotExist)
	if !s.offline {
		t.Error("a directory that is back counts as deleted")
	}
}
