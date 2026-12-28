//go:build !windows

package sysmem

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAvailable(t *testing.T) {
	const mb = 1024 * 1024
	meminfo := map[string]string{"proc/meminfo": "MemTotal: 9999999 kB\nMemAvailable:  1024000 kB\n"}
	tests := []struct {
		desc   string
		files  map[string]string
		wantMB int64
	}{
		{"no groups", nil, 1000},
		{"v2 container", map[string]string{
			"proc/self/cgroup":  "0::/\n",
			"cg/memory.max":     "524288000\n", // 500 MB
			"cg/memory.current": "419430400\n", // 400 MB
			"cg/memory.stat":    "anon 1\ninactive_file 104857600\nactive_file 20971520\n",
		}, 210},
		{"v2 without a limit", map[string]string{
			"proc/self/cgroup": "0::/\n", "cg/memory.max": "max\n", "cg/memory.current": "1\n",
		}, 1000},
		{"v2 limit on the surrounding group", map[string]string{
			"proc/self/cgroup":        "0::/app.slice/fb.service\n",
			"cg/app.slice/memory.max": "104857600\n", "cg/app.slice/memory.current": "0\n",
			"cg/app.slice/fb.service/memory.max": "max\n", "cg/app.slice/fb.service/memory.current": "0\n",
		}, 100},
		{"v1 container that sees its host path", map[string]string{
			"proc/self/cgroup":                "5:cpu:/docker/abc\n4:memory:/docker/abc\n0::/\n",
			"cg/memory/memory.limit_in_bytes": "209715200\n",
			"cg/memory/memory.usage_in_bytes": "104857600\n",
			"cg/memory/memory.stat":           "inactive_file 999999999\ntotal_inactive_file 52428800\n",
		}, 150},
		{"over the limit", map[string]string{
			"proc/self/cgroup": "0::/\n", "cg/memory.max": "1\n", "cg/memory.current": "2\n",
		}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			root := t.TempDir()
			for _, files := range []map[string]string{meminfo, tt.files} {
				for name, content := range files {
					file := filepath.Join(root, name)
					if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
			got, ok := available(filepath.Join(root, "proc"), filepath.Join(root, "cg"))
			if !ok || got/mb != tt.wantMB {
				t.Errorf("got %d MB, %v, want %d MB", got/mb, ok, tt.wantMB)
			}
		})
	}

	if _, ok := available(t.TempDir(), t.TempDir()); ok {
		t.Error("memory should be unknown without /proc")
	}
}
