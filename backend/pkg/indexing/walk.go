package indexing

import (
	"container/heap"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/gtsteffaniak/filebrowser/backend/internal/utils"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing/iteminfo"
)

const (
	// walkWorkers is how many filesystem requests a scan has in flight. Nearly all of the
	// time a scan takes on a network share is spent waiting for answers.
	walkWorkers = 16
	// walkMaxHeld stops the workers while this many entries wait to be processed.
	walkMaxHeld = 50000
	// walkProbeChunk is how many files one worker opens before it looks for more urgent work.
	walkProbeChunk = 16
)

var (
	errScanStopped   = errors.New("scan stopped")
	errSourceOffline = errors.New("the source is not available")
)

// dirListing is everything a scan needs from the filesystem for one directory.
type dirListing struct {
	name  string // real path
	stat  os.FileInfo
	files []os.FileInfo
	// known has the type and preview flag of the files that have to be opened to tell
	// them, by name.
	known map[string]*iteminfo.ItemInfo
	err   error
}

// walk reads directories ahead of a recursive scan. The scan itself stays sequential and
// visits everything in the same order as without a walk; it only finds the listings
// already there when it asks for them with take.
type walk struct {
	idx  *Index
	opts Options

	mu      sync.Mutex
	changed *sync.Cond
	queue   walkQueue
	dirs    map[string]*walkDir // read ahead, by index path
	held    int                 // entries of the listings in dirs
	stopped bool
	done    chan struct{}
	workers sync.WaitGroup
}

type walkDir struct {
	path    string
	order   []int // position in the order of the scan: the entry number on each level
	listing dirListing
	tasks   []*walkTask
	pending int // tasks that have not finished
}

type walkTask struct {
	dir     *walkDir
	run     func()
	claimed bool
}

// walkQueue is a heap with the task that the scan needs first on top.
type walkQueue []*walkTask

func (q walkQueue) Len() int           { return len(q) }
func (q walkQueue) Less(i, j int) bool { return slices.Compare(q[i].dir.order, q[j].dir.order) < 0 }
func (q walkQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *walkQueue) Push(task any)     { *q = append(*q, task.(*walkTask)) } //nolint:errcheck // only holds walk tasks
func (q *walkQueue) Pop() any {
	last := len(*q) - 1
	task := (*q)[last]
	(*q)[last] = nil
	*q = (*q)[:last]
	return task
}

// newWalk starts the workers. They end with close, or when stop is closed.
func newWalk(idx *Index, opts Options, stop <-chan struct{}) *walk {
	w := &walk{idx: idx, opts: opts, dirs: make(map[string]*walkDir), done: make(chan struct{})}
	w.changed = sync.NewCond(&w.mu)
	for range walkWorkers {
		w.workers.Go(w.work)
	}
	go func() {
		select {
		case <-stop:
			w.stop()
		case <-w.done:
		}
	}()
	return w
}

func (w *walk) stop() {
	w.mu.Lock()
	w.stopped = true
	w.mu.Unlock()
	w.changed.Broadcast()
}

func (w *walk) close() {
	close(w.done)
	w.stop()
	w.workers.Wait()
}

func (w *walk) work() {
	w.mu.Lock()
	defer w.mu.Unlock()
	for {
		for !w.stopped && (len(w.queue) == 0 || w.held >= walkMaxHeld) {
			w.changed.Wait()
		}
		if w.stopped {
			return
		}
		if task := heap.Pop(&w.queue).(*walkTask); !task.claimed { //nolint:errcheck // only holds walk tasks
			w.runLocked(task)
		}
	}
}

// runLocked runs a task without holding the lock.
func (w *walk) runLocked(task *walkTask) {
	task.claimed = true
	w.mu.Unlock()
	err := task.safeRun()
	w.mu.Lock()
	if err != nil {
		task.dir.listing.err = err
	}
	task.dir.pending--
	w.changed.Broadcast()
}

// safeRun turns a panic into an error, so that one directory cannot end the server.
func (t *walkTask) safeRun() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic while reading %s: %v", t.dir.path, r)
		}
	}()
	t.run()
	return nil
}

func (w *walk) addTaskLocked(dir *walkDir, run func()) {
	task := &walkTask{dir: dir, run: run}
	dir.tasks = append(dir.tasks, task)
	dir.pending++
	heap.Push(&w.queue, task)
}

func (w *walk) addDirLocked(path string, order []int, stat os.FileInfo) *walkDir {
	dir := &walkDir{path: path, order: order, listing: dirListing{stat: stat}}
	w.dirs[path] = dir
	w.addTaskLocked(dir, func() { w.list(dir) })
	return dir
}

// take returns the listing of a directory, and reads it if no worker has started to.
func (w *walk) take(path string) dirListing {
	w.mu.Lock()
	defer w.mu.Unlock()
	dir := w.dirs[path]
	if dir == nil {
		dir = w.addDirLocked(path, nil, nil)
		w.changed.Broadcast()
	}
	w.finishLocked(dir)
	if err := dir.listing.err; err != nil && !errors.Is(err, os.ErrPermission) && !w.stopped {
		// It may have been read ahead during an outage that is over by now.
		dir.listing = dirListing{}
		w.addTaskLocked(dir, func() { w.list(dir) })
		w.finishLocked(dir)
	}
	if w.stopped {
		return dirListing{err: errScanStopped}
	}
	delete(w.dirs, path)
	w.held -= len(dir.listing.files)
	w.changed.Broadcast()
	return dir.listing
}

// finishLocked runs the tasks of a directory that no worker has started and waits for the
// others.
func (w *walk) finishLocked(dir *walkDir) {
	for dir.pending > 0 && !w.stopped {
		if i := slices.IndexFunc(dir.tasks, func(t *walkTask) bool { return !t.claimed }); i >= 0 {
			w.runLocked(dir.tasks[i])
		} else {
			w.changed.Wait()
		}
	}
}

// list reads a directory and queues its subdirectories and the files that must be opened.
func (w *walk) list(dir *walkDir) {
	listing := w.idx.readListing(dir.path, dir.listing.stat)
	type subdir struct {
		path  string
		order []int
		stat  os.FileInfo
	}
	var subdirs []subdir
	var probe []os.FileInfo
	if listing.err == nil {
		walkSubdirs := !w.idx.IsNeverWatchPath(dir.path)
		for i, file := range listing.files {
			entry := w.idx.checkEntry(file, dir.path, w.opts)
			switch {
			case entry.skip:
			case !entry.isDir:
				if iteminfo.NeedsContent(file.Name()) {
					probe = append(probe, file)
				}
			case walkSubdirs && !omitList[file.Name()]:
				subdirs = append(subdirs, subdir{entry.path, append(slices.Clone(dir.order), i), file})
			}
		}
		if len(probe) > 0 {
			listing.known = make(map[string]*iteminfo.ItemInfo, len(probe))
			probe = w.reuseIndexed(dir.path, probe, listing.known)
		}
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	dir.listing = listing
	w.held += len(listing.files)
	for chunk := range slices.Chunk(probe, walkProbeChunk) {
		w.addTaskLocked(dir, func() { w.probe(dir, chunk) })
	}
	for _, sub := range subdirs {
		w.addDirLocked(sub.path, sub.order, sub.stat)
	}
	w.changed.Broadcast()
}

// reuseIndexed fills in known for the files that have not changed since they were indexed
// and returns the others. This also spares a scan that was interrupted to open them again.
func (w *walk) reuseIndexed(dirPath string, files []os.FileInfo, known map[string]*iteminfo.ItemInfo) []os.FileInfo {
	children, err := w.idx.db.GetDirectoryChildren(w.idx.Name, dirPath)
	if err != nil || len(children) == 0 {
		return files
	}
	indexed := make(map[string]*iteminfo.ItemInfo, len(children))
	for _, child := range children {
		indexed[child.Name] = &child.ItemInfo
	}
	var changed []os.FileInfo
	for _, file := range files {
		item := indexed[file.Name()]
		if item == nil || item.Type == "" || item.Type == "directory" ||
			item.ModTime.Unix() != file.ModTime().Unix() || item.Size != w.fileSize(file, dirPath) {
			changed = append(changed, file)
			continue
		}
		known[file.Name()] = item
	}
	return changed
}

// probe opens files to find out their type and whether they have a preview.
func (w *walk) probe(dir *walkDir, files []os.FileInfo) {
	items := make([]*iteminfo.ItemInfo, len(files))
	unknown := false
	for i, file := range files {
		realPath := utils.JoinPathAsUnix(w.idx.Path, dir.path, file.Name())
		item := &iteminfo.ItemInfo{Name: file.Name(), Size: w.fileSize(file, dir.path), ModTime: file.ModTime()}
		item.DetectType(realPath, false)
		setFilePreviewFlags(item, realPath)
		items[i] = item
		unknown = unknown || item.Type == "blob" || !item.HasPreview
	}
	// A file that cannot be opened looks like one of an unknown type, and that would be
	// kept until the file changes.
	offline := unknown && !w.idx.reachable()
	w.mu.Lock()
	defer w.mu.Unlock()
	if offline {
		dir.listing.err = errSourceOffline
		return
	}
	for _, item := range items {
		dir.listing.known[item.Name] = item
	}
}

// fileSize is the size that the scan stores for a file.
func (w *walk) fileSize(file os.FileInfo, dirPath string) int64 {
	return FileDiskUsage(file, utils.JoinPathAsUnix(w.idx.Path, dirPath, file.Name()), w.idx.Config.UseLogicalSize)
}

// readListing reads a directory. stat is what its parent lists for it, if known.
func (idx *Index) readListing(indexPath string, stat os.FileInfo) dirListing {
	listing := dirListing{name: utils.JoinUnderSourceRoot(idx.Path, indexPath), stat: stat}
	dir, err := os.Open(listing.name)
	if err != nil {
		listing.err = err // must have been deleted
		return listing
	}
	defer dir.Close()
	if listing.stat == nil {
		if listing.stat, listing.err = dir.Stat(); listing.err != nil {
			return listing
		}
	}
	listing.files, listing.err = readDirFileInfos(dir)
	return listing
}

// dirEntry is how the index rules treat an entry of a directory.
type dirEntry struct {
	path      string // index path
	isDir     bool
	indexable bool
	skip      bool
}

// checkEntry applies the index rules to an entry of the directory indexPath ("/a/b/").
func (idx *Index) checkEntry(file os.FileInfo, indexPath string, opts Options) dirEntry {
	name := file.Name()
	entry := dirEntry{path: indexPath + name, isDir: iteminfo.IsDirectory(file)}
	// Add trailing slash for directories to match normalized folder paths
	if entry.isDir {
		entry.path += "/"
	}
	hidden := IsHiddenFromInfo(file, utils.JoinPathAsUnix(idx.Path, indexPath, name))
	isSymlink := file.Mode()&os.ModeSymlink != 0

	if hidden && !opts.ShowHidden || indexPath == "/" && !idx.shouldInclude(name) {
		entry.skip = true
		return entry
	}
	isSkipped := idx.ShouldSkip(entry.isDir, entry.path, hidden, isSymlink, opts.IsRoutineScan)
	entry.skip = isSkipped
	if opts.CheckViewable {
		entry.skip = isSkipped && !idx.IsViewable(entry.isDir, entry.path, isSymlink, hidden)
	}
	entry.indexable = !hidden && !isSkipped
	return entry
}

// reachable reports whether the source itself can be accessed. A network share that is
// offline makes everything on it look deleted, on Windows even with a "not found" error.
func (idx *Index) reachable() bool {
	if idx.mock {
		return true
	}
	_, err := os.Stat(strings.TrimRight(idx.Path, "/") + "/")
	return err == nil
}

// isPathGone reports whether err means that the directory was deleted, and not that the
// source is or was offline.
func (idx *Index) isPathGone(realPath string, err error) bool {
	if !errors.Is(err, os.ErrNotExist) || !idx.reachable() {
		return false
	}
	_, err = os.Stat(realPath)
	return errors.Is(err, os.ErrNotExist) && idx.reachable()
}
