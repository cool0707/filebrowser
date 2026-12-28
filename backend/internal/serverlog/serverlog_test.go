package serverlog

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/gtsteffaniak/go-logger/logger"
)

func TestDebugKeepsErrors(t *testing.T) {
	b := newBuffer()
	b.add(Entry{Level: "error", Message: "keep me"})
	for i := range entriesPerKind + 5 {
		b.add(Entry{Level: "debug", Message: strconv.Itoa(i)})
	}
	entries := b.since(0)
	if len(entries) != entriesPerKind+1 || entries[0].Message != "keep me" || entries[1].Message != "5" {
		t.Fatalf("got %d entries, first %+v", len(entries), entries[:2])
	}
	if newer := b.since(entries[len(entries)-2].ID); len(newer) != 1 || newer[0].ID != entries[len(entries)-1].ID {
		t.Errorf("unexpected newer entries %+v", newer)
	}
}

func TestCapture(t *testing.T) {
	previous := logger.GetCompatibilityLogger()
	logger.SetGlobalLogger(nil)
	t.Cleanup(func() { logger.SetGlobalLogger(previous) })
	// The output only gets errors, the log page gets everything
	if err := logger.EnableCompatibilityMode(logger.JsonConfig{Levels: "error", Output: os.DevNull}); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := Capture(Path); err != nil {
			t.Fatal(err)
		}
	}
	logger.Debugf("hello %d", 1)
	logger.Error("100%", "sure")
	logger.ApiPath(200, "/base"+Path+"?after=1", "excluded")
	logger.ApiPath(404, "/api/x", "included")

	entries := Since(0)
	if len(entries) != 3 {
		t.Fatalf("got %+v", entries)
	}
	for i, want := range []Entry{
		{Level: "debug", Message: "hello 1"},
		{Level: "error", Message: "100% sure"},
		{Level: "warning", Message: "included", Request: true},
	} {
		got := entries[i]
		if got.Level != want.Level || got.Message != want.Message || got.Request != want.Request {
			t.Errorf("got %+v, want %+v", got, want)
		}
		if !want.Request && !strings.HasPrefix(got.Source, "serverlog_test.go:") {
			t.Errorf("source %q", got.Source)
		}
	}
}
