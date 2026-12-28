package web

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/gtsteffaniak/filebrowser/backend/internal/database/users"
	"github.com/gtsteffaniak/filebrowser/backend/internal/state"
	"github.com/gtsteffaniak/filebrowser/backend/internal/utils"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing/iteminfo"
)

func recentPaths(t *testing.T, user *Context, query string) []string {
	t.Helper()
	recorder := httptest.NewRecorder()
	if status, err := recentHandler(recorder, httptest.NewRequest("GET", "/api/resources/recent"+query, nil), user); err != nil {
		t.Fatalf("status %d: %v", status, err)
	}
	var files []indexing.RecentFile
	if err := json.Unmarshal(recorder.Body.Bytes(), &files); err != nil {
		t.Fatal(err)
	}
	paths := []string{}
	for _, file := range files {
		if file.Changed == "" {
			t.Errorf("%s has no time", file.Path)
		}
		paths = append(paths, file.Source+":"+file.Path)
	}
	return paths
}

func TestRecentFilesOfTheUser(t *testing.T) {
	sourceName, sourcePath := setupSearchAccessTest(t)
	previous := users.GetSourceConfig()
	t.Cleanup(func() { users.SetSourceConfig(previous) })
	users.SetSourceConfig(&users.SourceConfigProvider{
		GetAllSources: func() []users.SourceInfo {
			return []users.SourceInfo{{Path: sourcePath, Name: sourceName}, {Path: "/not/of/the/user", Name: "other"}}
		},
	})
	now := time.Now()
	file := func(name string, age time.Duration) iteminfo.ExtendedItemInfo {
		return iteminfo.ExtendedItemInfo{ItemInfo: iteminfo.ItemInfo{Name: name, Type: "text", ModTime: now.Add(-age)}}
	}
	index := indexing.GetIndex(sourceName)
	// More denied files than one page has, all newer than the one that is left
	files := []iteminfo.ExtendedItemInfo{file("old.txt", 2*time.Hour), file("new.txt", time.Hour), file("new.tmp", time.Minute)}
	index.UpdateMetadata(&iteminfo.FileInfo{Path: "/userA/", ItemInfo: iteminfo.ItemInfo{Type: "directory"}, Files: files}, nil, true)
	denied := make([]iteminfo.ExtendedItemInfo, 0, 3*recentFilesLimit)
	for i := range cap(denied) {
		denied = append(denied, file(fmt.Sprintf("%d.txt", i), time.Second))
	}
	index.UpdateMetadata(&iteminfo.FileInfo{Path: "/userA/denied/", ItemInfo: iteminfo.ItemInfo{Type: "directory"}, Files: denied}, nil, true)
	index.UpdateMetadata(&iteminfo.FileInfo{Path: "/userB/", ItemInfo: iteminfo.ItemInfo{Type: "directory"}, Files: files}, nil, true)

	user := searchAccessTestUser("userA", sourcePath, "/userA")
	user.HideFileExt = ".tmp"
	if err := state.DenyUser(sourcePath, utils.IndexPathFromNormalized("/userA/denied", true), user.Username); err != nil {
		t.Fatal(err)
	}
	want := []string{"files:new.txt", "files:old.txt"}
	for _, query := range []string{"", "?source=" + sourceName} {
		got := recentPaths(t, &Context{User: user}, query)
		if len(got) < 2 || !slices.Equal(got[:2], want) {
			t.Errorf("%q: got %v, want %v first", query, got, want)
		}
		for _, path := range got {
			if path != "files:new.txt" && path != "files:old.txt" && path != "files:ok.txt" && path != "files:secretA.txt" {
				t.Errorf("%q: %s must not be listed", query, path)
			}
		}
	}

	status, err := recentHandler(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/resources/recent?source=other", nil), &Context{User: user})
	if status != 403 || err == nil {
		t.Errorf("a source the user does not have: got status %d, %v", status, err)
	}

	noView := searchAccessTestUser("userA", sourcePath, "/userA")
	noView.BackendScopes[0].Permissions.View = false
	perms := noView.BackendSourcePermissions[sourcePath]
	perms.View = false
	noView.BackendSourcePermissions[sourcePath] = perms
	if got := recentPaths(t, &Context{User: noView}, ""); len(got) != 0 {
		t.Errorf("without the permission to view: got %v", got)
	}
}
