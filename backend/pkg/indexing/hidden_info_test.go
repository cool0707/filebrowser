package indexing

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsHiddenFromInfoMatchesIsHidden(t *testing.T) {
	dir := t.TempDir()
	for name, want := range map[string]bool{"visible.txt": false, ".hidden": true} {
		realPath := filepath.Join(dir, name)
		if err := os.WriteFile(realPath, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		info, err := os.Lstat(realPath)
		if err != nil {
			t.Fatal(err)
		}
		if got := IsHiddenFromInfo(info, realPath); got != want || got != IsHidden(realPath) {
			t.Errorf("IsHiddenFromInfo(%q) = %v, want %v", name, got, want)
		}
		if got := IsHiddenFromInfo(nil, realPath); got != want {
			t.Errorf("IsHiddenFromInfo(nil, %q) = %v, want %v", name, got, want)
		}
	}
}
