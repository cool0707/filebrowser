// Package serverlog keeps the latest log lines of the server in memory for the log page of
// the admins. What the configured outputs print does not change.
package serverlog

import (
	"fmt"
	"net/http"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gtsteffaniak/go-logger/logger"
)

const (
	// Kept per kind, so requests and debug lines do not push out the errors
	entriesPerKind = 1000
	maxMessageSize = 32 * 1024
)

// Path is the API route of the log page. It is not logged, or watching the log would fill it.
const Path = "/api/settings/logs"

type Entry struct {
	ID      int64     `json:"id"`
	Time    time.Time `json:"time"`
	Level   string    `json:"level"`  // debug, info, warning or error
	Source  string    `json:"source"` // file and line that logged it
	Message string    `json:"message"`
	Request bool      `json:"request"` // an access line of the HTTP server
}

type kind int

const (
	kindMessage kind = iota
	kindDebug
	kindRequest
)

type buffer struct {
	mu     sync.Mutex
	lastID int64
	kinds  map[kind][]Entry
}

// The ids go on from the clock, so they keep growing when the server restarts
func newBuffer() *buffer {
	return &buffer{lastID: time.Now().UnixMilli(), kinds: map[kind][]Entry{}}
}

func (b *buffer) add(entry Entry) {
	if len(entry.Message) > maxMessageSize {
		entry.Message = strings.ToValidUTF8(entry.Message[:maxMessageSize], "")
	}
	k := kindMessage
	if entry.Request {
		k = kindRequest
	} else if entry.Level == "debug" {
		k = kindDebug
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	b.lastID++
	entry.ID = b.lastID
	entry.Time = time.Now().UTC()
	entries := append(b.kinds[k], entry)
	if len(entries) > entriesPerKind {
		entries = slices.Delete(entries, 0, len(entries)-entriesPerKind)
	}
	b.kinds[k] = entries
}

func (b *buffer) since(id int64) []Entry {
	b.mu.Lock()
	defer b.mu.Unlock()
	result := []Entry{}
	for _, entries := range b.kinds {
		for _, entry := range entries {
			if entry.ID > id {
				result = append(result, entry)
			}
		}
	}
	slices.SortFunc(result, func(a, b Entry) int { return int(a.ID - b.ID) })
	return result
}

var captured = newBuffer()

// Since returns the kept entries after the given id, oldest first. 0 returns all of them.
func Since(id int64) []Entry {
	return captured.since(id)
}

// recorder keeps what passes through the logger. It covers the methods that the functions of
// the logger package call; the others only reach the configured outputs.
type recorder struct {
	logger.Logger
	excluded *regexp.Regexp
}

// Capture starts to keep the log lines. Call it after the configured outputs are set up,
// because no output can be added to the logger afterwards.
func Capture(excludedPaths string) error {
	excluded, err := regexp.Compile(excludedPaths)
	if err != nil {
		return err
	}
	current := logger.GetCompatibilityLogger()
	if current == nil {
		return fmt.Errorf("the logger is not set up")
	}
	if _, ok := current.(*recorder); !ok {
		logger.SetGlobalLogger(&recorder{Logger: current, excluded: excluded})
	}
	return nil
}

func record(level, format string, args []any) {
	captured.add(Entry{Level: level, Source: callSite(), Message: fmt.Sprintf(format, args...)})
}

// callSite finds the first caller outside of the logger package and this file.
func callSite() string {
	pcs := make([]uintptr, 16)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(3, pcs)])
	for {
		frame, more := frames.Next()
		if !strings.Contains(frame.Function, "go-logger/logger.") && !strings.Contains(frame.Function, "serverlog.(*recorder)") {
			return fmt.Sprintf("%s:%d", filepath.Base(frame.File), frame.Line)
		}
		if !more {
			return ""
		}
	}
}

func (r *recorder) Debugf(format string, args ...any) {
	record("debug", format, args)
	r.Logger.Debugf(format, args...)
}

func (r *recorder) Infof(format string, args ...any) {
	record("info", format, args)
	r.Logger.Infof(format, args...)
}

func (r *recorder) Warnf(format string, args ...any) {
	record("warning", format, args)
	r.Logger.Warnf(format, args...)
}

func (r *recorder) Errorf(format string, args ...any) {
	record("error", format, args)
	r.Logger.Errorf(format, args...)
}

func (r *recorder) API(status int, msg string, args ...any) {
	r.recordRequest(status, "", msg)
	r.Logger.API(status, msg, args...)
}

func (r *recorder) APIPath(status int, path, msg string, args ...any) {
	r.recordRequest(status, path, msg)
	r.Logger.APIPath(status, path, msg, args...)
}

func (r *recorder) recordRequest(status int, path, msg string) {
	if path != "" && r.excluded.MatchString(path) {
		return
	}
	// The same levels as the logger gives them
	level := "info"
	if status >= http.StatusInternalServerError {
		level = "error"
	} else if status > http.StatusNotModified {
		level = "warning"
	}
	captured.add(Entry{Level: level, Message: msg, Request: true})
}
