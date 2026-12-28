//go:build !windows

// Package sysmem reports how much memory this process can still use.
package sysmem

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Available returns the bytes that can be allocated without swapping or hitting the
// memory limit of a container. ok is false when the platform does not report it.
func Available() (bytes int64, ok bool) {
	return available("/proc", "/sys/fs/cgroup")
}

func available(proc, cgroups string) (int64, bool) {
	kilobytes, ok := readField(filepath.Join(proc, "meminfo"), "MemAvailable:")
	if !ok {
		return 0, false
	}
	free := kilobytes * 1024

	membership, err := os.ReadFile(filepath.Join(proc, "self", "cgroup"))
	if err != nil {
		return free, true
	}
	for line := range strings.Lines(string(membership)) {
		// "0::/path" for cgroup v2, "4:memory:/path" for v1
		parts := strings.SplitN(strings.TrimSpace(line), ":", 3)
		if len(parts) != 3 {
			continue
		}
		switch {
		case parts[0] == "0" && parts[1] == "":
			free = min(free, cgroupFree(cgroups, parts[2], "memory.max", "memory.current", ""))
		case strings.Contains(","+parts[1]+",", ",memory,"):
			free = min(free, cgroupFree(filepath.Join(cgroups, "memory"), parts[2],
				"memory.limit_in_bytes", "memory.usage_in_bytes", "total_"))
		}
	}
	return max(free, 0), true
}

const unlimited = int64(1) << 62

// cgroupFree returns the smallest amount left in a group and the groups around it. Inside
// a container the path may not exist below root, which then is the container's own group.
func cgroupFree(root, path, limitFile, usageFile, statPrefix string) int64 {
	free := unlimited
	for {
		dir := filepath.Join(root, path)
		limit, hasLimit := readNumber(filepath.Join(dir, limitFile))
		usage, hasUsage := readNumber(filepath.Join(dir, usageFile))
		if hasLimit && hasUsage {
			// Usage includes cached files, most of which the kernel gives back on demand.
			stat := filepath.Join(dir, "memory.stat")
			inactive, _ := readField(stat, statPrefix+"inactive_file")
			active, _ := readField(stat, statPrefix+"active_file")
			free = min(free, limit-usage+inactive+active/2)
		}
		if path == "/" || path == "." || path == "" {
			return free
		}
		path = filepath.Dir(path)
	}
}

// readNumber reads a file with a single number. "max", for no limit, is not a number.
func readNumber(file string) (int64, bool) {
	content, err := os.ReadFile(file)
	if err != nil {
		return 0, false
	}
	n, err := strconv.ParseInt(strings.TrimSpace(string(content)), 10, 64)
	return n, err == nil
}

// readField reads the number after a name from a file with one "name number" per line.
func readField(file, name string) (int64, bool) {
	content, err := os.ReadFile(file)
	if err != nil {
		return 0, false
	}
	for line := range strings.Lines(string(content)) {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == name {
			n, err := strconv.ParseInt(fields[1], 10, 64)
			return n, err == nil
		}
	}
	return 0, false
}
