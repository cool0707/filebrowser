package sql

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"runtime/debug"
	"time"

	"github.com/gtsteffaniak/filebrowser/backend/internal/sysmem"
	"github.com/gtsteffaniak/go-logger/logger"
)

const (
	megabyte = 1024 * 1024
	// minAutoCache is used however little memory is left.
	minAutoCache = 8 * megabyte
	// unknownMemoryCache is used where the available memory is not known.
	unknownMemoryCache = 64 * megabyte
	// walConnections limits the pool in WAL mode, as each connection has its own cache.
	walConnections = 4
)

type memoryPlan struct {
	cacheBytes     int64 // most that the SQLite page cache may use
	searchInMemory bool
}

// planMemory divides the available memory. `available` must include what the index
// database already holds, so that the plan does not depend on the previous one.
func planMemory(available, dbSize int64, searchInMemory bool) memoryPlan {
	// The search index takes about half of the database size, and as much again until
	// the garbage collector runs. It may use half of the memory. Once it is loaded it
	// may use more, or it would be dropped and loaded again around that limit.
	limit := available / 2
	if searchInMemory {
		limit = available / 4 * 3
	}
	plan := memoryPlan{searchInMemory: dbSize <= limit}
	if plan.searchInMemory {
		available -= dbSize
	}
	// SQLite never caches more than there is in the database, so this only matters for
	// databases that are large compared to the memory.
	plan.cacheBytes = max(available/4, minAutoCache)
	return plan
}

// TuneMemory adapts the caches of the index database to its size and to the memory that
// is available now. It is called on startup and after every scan.
func (db *IndexDB) TuneMemory() {
	db.tuneMu.Lock()
	defer db.tuneMu.Unlock()

	var dbSize int64
	if info, err := os.Stat(db.Path()); err == nil {
		dbSize = info.Size()
	}
	loaded := db.search.Load() != nil
	plan := memoryPlan{cacheBytes: unknownMemoryCache, searchInMemory: true}
	available, known := sysmem.Available()
	if known {
		held := min(db.cacheBytes, dbSize)
		if loaded {
			held += dbSize
		}
		plan = planMemory(available+held, dbSize, loaded)
	}
	if db.fixedCacheBytes > 0 {
		plan.cacheBytes = db.fixedCacheBytes
	}

	if plan.searchInMemory != loaded {
		db.setSearchInMemory(plan.searchInMemory)
	}
	// Small changes are not worth waiting for the connections.
	if change := plan.cacheBytes - db.cacheBytes; max(change, -change) > db.cacheBytes/10 {
		if err := db.setCacheSize(plan.cacheBytes); err != nil {
			logger.Warningf("[DB_MEMORY] failed to set the cache size of the index database: %v", err)
			return
		}
	}
	logger.Debugf("[DB_MEMORY] index database %d MB, available memory %d MB (known: %v): cache up to %d MB, search in memory: %v",
		dbSize/megabyte, available/megabyte, known, db.cacheBytes/megabyte, db.search.Load() != nil)
}

func (db *IndexDB) setSearchInMemory(enabled bool) {
	if enabled {
		if err := db.loadSearchIndex(); err != nil {
			logger.Warningf("[DB_MEMORY] failed to load the search index, searching the database instead: %v", err)
		}
		return
	}
	logger.Infof("[DB_MEMORY] too little memory for the search index, searching the database instead")
	db.mu.Lock()
	db.search.Store(nil)
	db.mu.Unlock()
	debug.FreeOSMemory()
}

// setCacheSize applies the size to every connection, because SQLite keeps it per
// connection.
func (db *IndexDB) setCacheSize(bytes int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	connections := db.db.Stats().MaxOpenConnections
	for range connections {
		conn, err := db.db.Conn(ctx)
		if err != nil {
			return err
		}
		// Kept until the end, so that the pool hands out a different one each time.
		defer conn.Close()
		if err := setConnectionCache(ctx, conn, bytes/int64(connections), bytes < db.cacheBytes); err != nil {
			return err
		}
	}
	db.cacheBytes = bytes
	return nil
}

func setConnectionCache(ctx context.Context, conn *sql.Conn, bytes int64, shrink bool) error {
	if _, err := conn.ExecContext(ctx, fmt.Sprintf("PRAGMA cache_size = %d", cacheSizePragma(int(bytes/1024)))); err != nil {
		return err
	}
	if shrink {
		_, err := conn.ExecContext(ctx, "PRAGMA shrink_memory")
		return err
	}
	return nil
}
