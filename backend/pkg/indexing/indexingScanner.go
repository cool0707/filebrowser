package indexing

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	fberrors "github.com/gtsteffaniak/filebrowser/backend/internal/errors"
	"github.com/gtsteffaniak/filebrowser/backend/internal/utils"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing/iteminfo"
	"github.com/gtsteffaniak/go-logger/logger"
)

type Scanner struct {
	scanPath string

	// Adaptive scheduling (see Index.useAdaptiveScheduling)
	currentSchedule int
	calendarSlotSec int64     // UTC unix second in idx.scheduleSlots; 0 if not enrolled
	nextRun         time.Time // next slot time; zero if not scheduled / due immediately
	fullScanCounter int       // quick vs full cadence per folder
	filesChanged    bool

	// Stats (API and persistence)
	complexity    uint
	lastScanned   time.Time
	quickScanTime int
	fullScanTime  int
	numDirs       uint64
	numFiles      uint64
	statsMu       sync.RWMutex

	// Active scan session
	scanStartTime int64

	// Per-scanner state (not shared with other scanners)
	processedInodes map[uint64]struct{}  // Track inodes to detect hardlinks
	foundHardLinks  map[string]uint64    // Path -> size for hardlinks found
	batchItems      []*iteminfo.FileInfo // Accumulates items for bulk insert
	walk            *walk                // Reads ahead during a recursive scan, else nil
	offline         bool                 // The source went offline during the scan

	idx *Index
}

func (s *Scanner) withStatsLock(fn func()) {
	s.statsMu.Lock()
	defer s.statsMu.Unlock()
	fn()
}

func (s *Scanner) withStatsRLock(fn func()) {
	s.statsMu.RLock()
	defer s.statsMu.RUnlock()
	fn()
}

// executeScan runs one scan for this scanner (invoked only from the per-index scheduler).
func (s *Scanner) executeScan() {
	defer func() {
		if r := recover(); r != nil {
			logger.Errorf("[%s] Scanner panic recovered: %v", s.scanPath, r)
		}
		s.idx.mu.Lock()
		s.idx.activeScannerPath = ""
		batch := s.idx.schedulerBatch > 0
		s.idx.mu.Unlock()
		if !batch {
			err := s.idx.PostScan()
			if err != nil {
				logger.Errorf("Failed to post scan: %v", err)
			}
		}
	}()

	if s.scanPath != "/" && !s.directoryExists() {
		s.handlePathGone("pre-scan check")
		return
	}

	s.prepareScanState()
	s.offline = false

	s.idx.mu.Lock()
	s.idx.activeScannerPath = s.scanPath
	s.idx.mu.Unlock()

	// Cadence per scanner path: full when counter==0, then four quick scans, then wrap (5 runs per cycle).
	var pre int
	var quick bool
	s.withStatsLock(func() {
		pre = s.fullScanCounter
		quick = pre > 0 && pre < 5
		s.fullScanCounter++
		if s.fullScanCounter >= 5 {
			s.fullScanCounter = 0
		}
	})
	finished := s.runIndexing(quick)
	if s.stopped() {
		// Continue with the same kind of scan after the restart.
		s.withStatsLock(func() { s.fullScanCounter = pre })
		return
	}
	if !finished {
		// Only a full scan finds what is missing now.
		s.withStatsLock(func() { s.fullScanCounter = 0 })
	}
	if !finished && s.lastScanned.IsZero() {
		return // tried again soon, see needsAdaptiveBootstrap
	}
	s.updateSchedule()
}

// runIndexing performs the actual indexing work. It returns false when the scan could not
// be done at all or was stopped.
func (s *Scanner) runIndexing(quick bool) bool {
	if s.scanPath == "/" {
		return s.runRootScan(quick)
	}
	return s.runChildScan(quick)
}

// stopped reports whether the server is shutting down.
func (s *Scanner) stopped() bool {
	return s.idx.stopping()
}

// aborted reports whether the scan ends early, so that what it has collected is partial.
func (s *Scanner) aborted() bool {
	return s.stopped() || s.offline
}

// directoryFailed handles a directory that could not be read. When only that directory has
// a problem, the scan goes on and what is indexed below it stays. When the source is
// offline, the scan ends.
func (s *Scanner) directoryFailed(path string, err error) {
	switch {
	case errors.Is(err, errScanStopped):
		return
	case errors.Is(err, fberrors.ErrNotIndexed), errors.Is(err, os.ErrPermission):
		// Not part of the index: what is indexed below it is stale.
	case errors.Is(err, errSourceOffline), !s.idx.reachable(),
		errors.Is(err, os.ErrNotExist) && !s.idx.isPathGone(s.folderRealPath(path), err):
		// Trying all of the other directories could take very long.
		s.offline = true
	case !errors.Is(err, os.ErrNotExist):
		if keepErr := s.idx.db.KeepTree(s.idx.Name, path); keepErr != nil {
			logger.Errorf("[DB_MAINTENANCE] Failed to keep entries of %s: %v", path, keepErr)
		}
	}
	logger.Errorf("Failed to index directory %s: %v", path, err)
}

func (s *Scanner) runRootScan(quick bool) bool {
	startTime := time.Now()

	if quick {
		if !s.runQuickScanRoot() {
			return false
		}
		s.scanFinished(&s.quickScanTime, startTime)
	} else {
		if !s.runFullScanRoot() {
			return false
		}
		s.scanFinished(&s.fullScanTime, startTime)
		s.updateComplexity()
	}
	s.checkForNewChildDirectories()
	return true
}

// scanFinished stores when the scan ended and how long it took. This comes before
// anything saves the scanner, so that a restart does not repeat a finished scan.
func (s *Scanner) scanFinished(duration *int, startTime time.Time) {
	s.withStatsLock(func() {
		s.lastScanned = time.Now()
		*duration = int(time.Since(startTime).Seconds())
	})
}

func (s *Scanner) runFullScanRoot() bool {
	config := Options{
		Recursive:     false,
		IsRoutineScan: true,
	}

	// Reset counters and initialize state for full scan
	s.withStatsLock(func() {
		s.numDirs = 0
		s.numFiles = 0
	})
	s.scanStartTime = time.Now().Unix()
	s.idx.mu.Lock()
	if s.idx.scanSessionStartTime == 0 {
		s.idx.scanSessionStartTime = s.scanStartTime
	}
	s.idx.mu.Unlock()

	s.processedInodes = make(map[uint64]struct{})
	s.foundHardLinks = make(map[string]uint64)

	batchSize := s.idx.db.BatchSize
	s.batchItems = make([]*iteminfo.FileInfo, 0, batchSize)
	s.withStatsLock(func() {
		s.filesChanged = false
	})

	_, _, err := s.idx.indexDirectory("/", config, s)
	if err != nil {
		s.directoryFailed("/", err)
		if s.aborted() {
			s.flushBatch()
			return false
		}
	}

	s.flushBatch()
	s.purgeStaleEntries(true, false) // isRoot=true, isQuickScan=false
	s.syncStatsWithDB()

	s.resetHardlinkTracking()

	s.idx.mu.Lock()
	if s.idx.scanUpdatedPaths == nil {
		s.idx.scanUpdatedPaths = make(map[string]bool)
	} else {
		clear(s.idx.scanUpdatedPaths)
	}
	s.idx.mu.Unlock()
	return true
}

func (s *Scanner) runQuickScanRoot() bool {
	s.scanStartTime = time.Now().Unix()
	s.withStatsLock(func() {
		s.filesChanged = false
	})

	// Get root-level folders from folderSizes map
	s.idx.folderSizesMu.RLock()
	var foldersToCheck []string
	for path := range s.idx.folderSizes {
		// Root scanner: only check direct children (one slash after root, like "/subdir/")
		if strings.Count(path, "/") == 2 && path != "/" {
			foldersToCheck = append(foldersToCheck, path)
		}
	}
	s.idx.folderSizesMu.RUnlock()

	batchSize := s.idx.db.BatchSize
	s.batchItems = make([]*iteminfo.FileInfo, 0, batchSize)

	if !s.checkFolders(foldersToCheck) {
		return false
	}
	s.purgeStaleEntries(true, true) // isRoot=true, isQuickScan=true
	s.syncStatsWithDB()
	return true
}

// checkFolders checks the modtime of each folder and reads the changed ones. It returns
// false when the server is shutting down.
func (s *Scanner) checkFolders(paths []string) bool {
	slices.Sort(paths)
	infos := make([]os.FileInfo, 512)
	errs := make([]error, len(infos))
	for chunk := range slices.Chunk(paths, len(infos)) {
		// All of the waiting is for these requests, so they are sent together.
		var next atomic.Int64
		var workers sync.WaitGroup
		for range min(walkWorkers, len(chunk)) {
			workers.Go(func() {
				for i := int(next.Add(1)) - 1; i < len(chunk) && !s.stopped(); i = int(next.Add(1)) - 1 {
					infos[i], errs[i] = os.Stat(s.folderRealPath(chunk[i]))
				}
			})
		}
		workers.Wait()
		if slices.ContainsFunc(errs[:len(chunk)], func(err error) bool { return err != nil }) && !s.idx.reachable() {
			logger.Errorf("Scanner [%s] stopped: the source is not available", s.scanPath)
			s.offline = true
			s.flushBatch()
			return false
		}
		for i, path := range chunk {
			if s.stopped() {
				s.flushBatch()
				return false
			}
			_, _ = s.checkFolder(path, infos[i], errs[i])
			if s.offline {
				s.flushBatch()
				return false
			}
		}
	}
	s.flushBatch()
	return true
}

func (s *Scanner) folderRealPath(folderPath string) string {
	return strings.TrimSuffix(strings.TrimRight(s.idx.Path, "/")+folderPath, "/")
}

func (s *Scanner) runChildScan(quick bool) bool {
	startTime := time.Now()

	if quick {
		// Quick scan: iterate folderSizes, check modtimes only (257x faster!)
		if !s.runQuickScanChild() {
			return false
		}
		s.scanFinished(&s.quickScanTime, startTime)
	} else {
		// Full scan: walk filesystem recursively, read all directory contents
		if !s.runFullScanChild() {
			return false
		}
		s.scanFinished(&s.fullScanTime, startTime)
		s.updateComplexity()
	}
	return true
}

func (s *Scanner) runFullScanChild() bool {
	config := Options{
		Recursive:     true,
		IsRoutineScan: true,
	}

	// Reset counters and initialize state for full scan
	s.withStatsLock(func() {
		s.numDirs = 0
		s.numFiles = 0
	})
	s.scanStartTime = time.Now().Unix()
	s.idx.mu.Lock()
	if s.idx.scanSessionStartTime == 0 {
		s.idx.scanSessionStartTime = s.scanStartTime
	}
	s.idx.mu.Unlock()

	s.processedInodes = make(map[uint64]struct{})
	s.foundHardLinks = make(map[string]uint64)
	s.withStatsLock(func() {
		s.filesChanged = false
	})

	batchSize := s.idx.db.BatchSize
	s.batchItems = make([]*iteminfo.FileInfo, 0, batchSize)

	s.walk = newWalk(s.idx, config, s.idx.schedulerStop)
	_, _, err := s.idx.indexDirectory(s.scanPath, config, s)
	s.walk.close()
	s.walk = nil
	if err != nil {
		if s.idx.isPathGone(s.folderRealPath(s.scanPath), err) {
			s.handlePathGone("full scan")
			return true
		}
		s.directoryFailed(s.scanPath, err)
		if s.aborted() {
			s.flushBatch() // keep what was read, so that the next scan is faster
			return false
		}
	} else if config.Recursive && config.IsRoutineScan {
		s.idx.mu.Lock()
		s.idx.incrementScannerDirsUnlocked()
		s.idx.mu.Unlock()
	}

	s.flushBatch()
	s.purgeStaleEntries(false, false) // isRoot=false, isQuickScan=false
	s.syncStatsWithDB()

	if s.scanPath != "/" {
		if err := s.idx.SyncFolderSizesToDB(); err != nil {
			logger.Errorf("[%s] Failed to sync folder sizes: %v", s.scanPath, err)
		}
	}

	s.resetHardlinkTracking()

	s.idx.mu.Lock()
	for path := range s.idx.scanUpdatedPaths {
		if strings.HasPrefix(path, s.scanPath) {
			delete(s.idx.scanUpdatedPaths, path)
		}
	}
	s.idx.mu.Unlock()
	return true
}

func (s *Scanner) runQuickScanChild() bool {
	s.scanStartTime = time.Now().Unix()
	s.withStatsLock(func() {
		s.filesChanged = false
	})

	// Get folders in this scanner's scope from folderSizes map
	s.idx.folderSizesMu.RLock()
	var foldersToCheck []string
	// Scanner root must be modtime-checked: the loop below skips path == scanPath, but only
	// checkFolderModtime compares modtime to lastScanned and re-reads the directory for new children.
	foldersToCheck = append(foldersToCheck, s.scanPath)
	for path := range s.idx.folderSizes {
		// Child scanner: check all paths under its scope
		if strings.HasPrefix(path, s.scanPath) && path != s.scanPath {
			foldersToCheck = append(foldersToCheck, path)
		}
	}
	s.idx.folderSizesMu.RUnlock()

	batchSize := s.idx.db.BatchSize
	s.batchItems = make([]*iteminfo.FileInfo, 0, batchSize)

	if !s.checkFolders(foldersToCheck) {
		return false
	}
	s.purgeStaleEntries(false, true) // isRoot=false, isQuickScan=true
	s.syncStatsWithDB()
	return true
}

// checkForNewChildDirectories detects new top-level directories and creates scanners for them
// Also detects deleted directories and signals their scanners to stop
func (s *Scanner) checkForNewChildDirectories() {
	if s.scanPath != "/" {
		return
	}

	// Get current top-level directories from filesystem (already filtered by exclusion rules)
	currentDirs, err := s.getTopLevelDirs()
	if err != nil {
		return // keep the scanners, the source may only be offline
	}
	currentDirsMap := make(map[string]bool)
	for _, dir := range currentDirs {
		currentDirsMap[dir] = true
	}

	// Check which scanners already exist
	s.idx.mu.RLock()
	existingScanners := make(map[string]*Scanner)
	for path, scanner := range s.idx.scanners {
		if path != "/" { // Don't check root scanner
			existingScanners[path] = scanner
		}
	}
	s.idx.mu.RUnlock()

	for path := range existingScanners {
		if !currentDirsMap[path] {
			logger.Debugf("Directory [%s] no longer exists, removing scanner", path)
			s.idx.mu.Lock()
			delete(s.idx.scanners, path)
			s.idx.mu.Unlock()
		}
	}

	// Create scanner for any new directories (getTopLevelDirs already filtered excluded dirs)
	for _, dirPath := range currentDirs {
		_, exists := existingScanners[dirPath]
		if !exists && dirPath != "/" {
			logger.Debugf("Detected new directory, creating scanner: [%s]", dirPath)
			newScanner := s.idx.createScanner(dirPath)

			s.idx.mu.Lock()
			s.idx.scanners[dirPath] = newScanner
			s.idx.mu.Unlock()
		}
	}
}

// getTopLevelDirs returns a list of top-level directory paths in the root
func (s *Scanner) getTopLevelDirs() ([]string, error) {
	dirs := []string{}
	dir, err := os.Open(s.idx.Path)
	if err != nil {
		logger.Errorf("Failed to open root directory: %v", err)
		return dirs, err
	}
	defer dir.Close()

	files, err := dir.Readdir(-1)
	if err != nil {
		logger.Errorf("Failed to read root directory: %v", err)
		return dirs, err
	}

	for _, file := range files {
		baseName := file.Name()
		realPath := utils.JoinPathAsUnix(s.idx.Path, baseName)
		indexPath := "/" + baseName + "/"
		if !file.IsDir() {
			continue
		}
		if omitList[baseName] {
			logger.Debugf("Skipping scanner creation for omitted directory: %s", realPath)
			continue
		}
		if !s.idx.shouldInclude(baseName) {
			logger.Debugf("Skipping scanner creation for non-included directory: %s", realPath)
			continue
		}
		hidden := IsHiddenFromInfo(file, realPath)
		isSymlink := file.Mode()&os.ModeSymlink != 0
		if s.idx.ShouldSkip(true, indexPath, hidden, isSymlink, true) {
			logger.Debugf("Skipping scanner creation for excluded directory: %s", realPath)
			continue
		}
		dirs = append(dirs, indexPath)
	}

	return dirs, nil
}

// updateSchedule adjusts the scanner's schedule based on whether files changed (adaptive mode only).
func (s *Scanner) updateSchedule() {
	if !s.idx.useAdaptiveScheduling() {
		return
	}

	s.statsMu.Lock()

	// Adjust schedule based on file changes
	if s.filesChanged {
		logger.Debugf("Scanner [%s] detected changes, adjusting schedule", s.scanPath)
		// Floor at 40-minute tier (index 3)
		if s.currentSchedule > 3 {
			s.currentSchedule = 3
		} else if s.currentSchedule > 0 {
			s.currentSchedule--
		}
	} else {
		if s.currentSchedule < len(scanScheduleTiers)-1 {
			s.currentSchedule++
		}
	}

	minTier, maxTier := scheduleTierBoundsForComplexity(s.complexity)
	s.currentSchedule = utils.Clamp(s.currentSchedule, minTier, maxTier)
	// Next slot must use the tier *after* adjustment; using the pre-change interval ignored
	// speed-ups on filesChanged and could schedule the next run in the far future.
	intervalForNext := scanScheduleDuration(s.currentSchedule)
	lastScanned := s.lastScanned
	s.statsMu.Unlock()

	now := time.Now()
	nextRun := computeNextSlotTime(lastScanned, now, intervalForNext)

	s.statsMu.Lock()
	s.nextRun = nextRun
	s.statsMu.Unlock()

	s.idx.registerScannerNextRun(s, nextRun)
}

// updateComplexity calculates the complexity level (1-10) for this scanner's directory
// 0: unknown
func (s *Scanner) updateComplexity() {
	s.statsMu.Lock()
	s.complexity = calculateComplexity(s.fullScanTime, s.numDirs)
	s.statsMu.Unlock()

	// Persist after full scans — release statsMu before Save (same ordering as updateSchedule).
	if err := s.idx.Save(); err != nil {
		logger.Errorf("Failed to save index after complexity update: %v", err)
	}
}

// ensureScanUpdatedPaths initializes scan path tracking for the current scan session.
func (idx *Index) ensureScanUpdatedPaths() {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	if idx.scanUpdatedPaths == nil {
		idx.scanUpdatedPaths = make(map[string]bool)
	}
}

// prepareScanState initializes per-scan maps. Quick scans previously skipped this and could
// panic with "assignment to entry in nil map" when writing scanUpdatedPaths or hardlink tracking.
func (s *Scanner) prepareScanState() {
	s.idx.ensureScanUpdatedPaths()
	if s.processedInodes == nil {
		s.processedInodes = make(map[uint64]struct{})
	}
	if s.foundHardLinks == nil {
		s.foundHardLinks = make(map[string]uint64)
	}
}

func (s *Scanner) resetHardlinkTracking() {
	s.processedInodes = nil
	s.foundHardLinks = nil
}

// handlePathGone removes a child scanner whose root directory was deleted.
func (s *Scanner) handlePathGone(context string) {
	if s.scanPath == "/" {
		return
	}
	logger.Infof("Scanner [%s] stopping (%s): directory no longer exists", s.scanPath, context)
	s.removeSelf()
}

// directoryExists checks if the scanner's directory still exists
func (s *Scanner) directoryExists() bool {
	realPath := s.folderRealPath(s.scanPath)
	_, err := os.Stat(realPath)
	return err == nil || !s.idx.isPathGone(realPath, err)
}

// removeSelf removes this scanner from the index's scanner map
func (s *Scanner) removeSelf() {
	s.idx.scheduleSlotsMu.Lock()
	s.idx.removeScannerFromSlotLocked(s)
	s.idx.scheduleSlotsMu.Unlock()

	s.idx.mu.Lock()
	defer s.idx.mu.Unlock()

	delete(s.idx.scanners, s.scanPath)
	logger.Infof("Removed scanner [%s] from active scanners", s.scanPath)
}

func (s *Scanner) syncStatsWithDB() {
	var dirs, files uint64
	var err error

	if s.scanPath == "/" {
		// Root scanner never counts directories (those are handled by child scanners)
		dirs = 0
		files, err = s.idx.db.GetDirectFileCount(s.idx.Name, "/")
	} else {
		// Child scanner: count directories and files recursively
		dirs, files, err = s.idx.db.GetRecursiveCount(s.idx.Name, s.scanPath)
	}

	if err != nil {
		logger.Errorf("Failed to get count for %s: %v", s.scanPath, err)
		return
	}

	s.withStatsLock(func() {
		s.numDirs = dirs
		s.numFiles = files
	})
}

// checkFolderModtime checks if a folder's modtime changed since last scan
// Returns (changed, error) where changed=true if modtime is after lastScanned, false otherwise
func (s *Scanner) checkFolderModtime(folderPath string) (bool, error) {
	info, err := os.Stat(s.folderRealPath(folderPath))
	return s.checkFolder(folderPath, info, err)
}

// checkFolder is checkFolderModtime for a folder that has been stat'ed already.
func (s *Scanner) checkFolder(folderPath string, info os.FileInfo, err error) (bool, error) {
	realPath := s.folderRealPath(folderPath)
	if err != nil {
		if s.idx.isPathGone(realPath, err) {
			if folderPath == s.scanPath {
				s.handlePathGone("quick scan")
			}
			// Subfolder deleted — stale entries are removed by purge
			return false, nil
		}
		s.directoryFailed(folderPath, err)
		return false, err
	}

	// Compare folder modtime against when the last scan started
	// If modtime is after last scan, the folder has been modified
	modtimeChanged := info.ModTime().After(s.lastScanned)

	if modtimeChanged {
		// Modtime changed - read directory contents and update database
		s.withStatsLock(func() {
			s.filesChanged = true
		})

		dir, err := os.Open(realPath)
		if err != nil {
			s.directoryFailed(folderPath, err)
			return true, err
		}
		defer dir.Close()

		opts := Options{
			Recursive:     false, // Don't recurse - we're checking each folder individually
			IsRoutineScan: true,
		}

		dirInfo, err := s.idx.GetDirInfo(dir, info, folderPath, opts, s)
		if err != nil {
			s.directoryFailed(folderPath, err)
			return true, err
		}

		// Update metadata (will be batched)
		s.idx.UpdateMetadata(dirInfo, s, true)

		// Propagate the freshly computed folder size to ancestors so parent
		// directories reflect changes below this directory.
		s.idx.updateFolderSizeDelta(folderPath, uint64(dirInfo.Size))

		// Track this directory as having been updated (for file purge logic)
		s.idx.mu.Lock()
		if s.idx.scanUpdatedPaths == nil {
			s.idx.scanUpdatedPaths = make(map[string]bool)
		}
		s.idx.scanUpdatedPaths[folderPath] = true
		s.idx.mu.Unlock()

		return true, nil
	}

	// Modtime unchanged - update last_updated to prevent folder from being purged
	// Note: we DON'T add this folder to scanUpdatedPaths, so Phase 2 won't check its files
	// BulkInsertItems overwrites all columns — preserve size/hasPreview/hidden from cache/DB, not hardcoded defaults.
	var sizeForDB int64
	if cached, ok := s.idx.GetFolderSize(folderPath); ok {
		sizeForDB = int64(cached)
	}
	hasPreview := false
	hidden := IsHiddenFromInfo(info, realPath)
	if existing, ok := s.idx.GetReducedMetadata(folderPath, true); ok && existing != nil {
		hasPreview = existing.HasPreview
		hidden = existing.Hidden
	}
	fileInfo := &iteminfo.FileInfo{
		Path: folderPath,
		ItemInfo: iteminfo.ItemInfo{
			Name:       filepath.Base(strings.TrimSuffix(folderPath, "/")),
			Size:       sizeForDB,
			Created:    getCreatedTime(info, realPath),
			ModTime:    info.ModTime(),
			Type:       "directory",
			Hidden:     hidden,
			HasPreview: hasPreview,
		},
	}

	// Add to batch for bulk update
	s.batchItems = append(s.batchItems, fileInfo)
	if len(s.batchItems) >= s.idx.db.BatchSize {
		s.flushBatch()
	}

	return false, nil
}

func (s *Scanner) purgeStaleEntries(isRoot bool, isQuickScan bool) {
	if s.scanStartTime == 0 {
		return
	}

	var deletedCount int
	var err error

	if isQuickScan {
		// Quick scan cleanup (two-phase):
		// Phase 1: Delete folders that weren't updated (they were deleted from filesystem)
		deletedCount, err = s.idx.db.DeleteStaleFolders(s.idx.Name, s.scanPath, s.scanStartTime, isRoot)
		if err != nil {
			logger.Errorf("[DB_MAINTENANCE] Failed to purge stale folders for %s: %v", s.scanPath, err)
			return
		}

		// Phase 2: Delete files in directories that had modtime changes
		// Collect list of updated directories from this scan
		var updatedDirs []string
		s.idx.mu.RLock()
		for path := range s.idx.scanUpdatedPaths {
			// Only include paths within this scanner's scope
			if s.scanPath == "/" {
				// Root scanner: only direct children (no nested paths)
				if strings.Count(path, "/") == 2 && strings.HasPrefix(path, "/") {
					updatedDirs = append(updatedDirs, path)
				}
			} else {
				// Child scanner: all paths under this scanner's path
				if strings.HasPrefix(path, s.scanPath) {
					updatedDirs = append(updatedDirs, path)
				}
			}
		}
		s.idx.mu.RUnlock()

		if len(updatedDirs) > 0 {
			deletedCount, err = s.idx.db.DeleteStaleFilesInDirs(s.idx.Name, updatedDirs, s.scanStartTime)
			if err != nil {
				logger.Errorf("[DB_MAINTENANCE] Failed to purge stale files in updated dirs for %s: %v", s.scanPath, err)
			}
		}

		err = nil // Reset err since we handled errors separately above
	} else {
		// Full scan cleanup: delete all items not updated in scanner scope
		deletedCount, err = s.idx.db.DeleteStaleEntries(s.idx.Name, s.scanPath, s.scanStartTime, isRoot)
	}

	if err != nil {
		logger.Errorf("[DB_MAINTENANCE] Failed to purge stale entries for %s: %v", s.scanPath, err)
		return
	}
	if deletedCount >= 10000 {
		logger.Warningf("[DB_MAINTENANCE] high purge count (%d) for %s", deletedCount, s.scanPath)
	}
}
