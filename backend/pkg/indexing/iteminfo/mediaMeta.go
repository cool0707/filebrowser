package iteminfo

import (
	"net/http"
	"os"
	"strings"
)

// isSpecialFile reports whether path, following symlinks, is a named pipe,
// socket or device. Opening a named pipe blocks until something writes to it,
// so check this before opening a scanned path. It does not use IsRegular, which
// is false for Windows cloud placeholders (OneDrive) that open normally.
func isSpecialFile(path string) bool {
	const special = os.ModeNamedPipe | os.ModeSocket | os.ModeDevice | os.ModeCharDevice
	info, err := os.Stat(path)
	return err == nil && info.Mode()&special != 0
}

// DetectTypeByHeader detects the MIME type of a file based on its header.
// Named pipes, sockets and devices are reported as "blob" without opening them.
func DetectTypeByHeader(realPath string) string {
	if isSpecialFile(realPath) {
		return "blob"
	}
	file, err := os.Open(realPath)
	if err != nil {
		return "blob"
	}
	defer file.Close()

	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil {
		return "blob"
	}
	return http.DetectContentType(buffer[:n])
}

// IsDirectory determines if a path should be treated as a directory.
// It treats known bundle-style directories as files instead.
func IsDirectory(fileInfo os.FileInfo) bool {
	if !fileInfo.IsDir() {
		return false
	}

	if !hasBundleExtension(fileInfo.Name()) {
		return true
	}

	// For bundle-type dirs, treat them as files
	return false
}

// ShouldBubbleUpToFolderPreview checks if a file type should be used for folder previews.
// Only images, videos, and audio files with album art should bubble up.
// Text files, office documents, and PDFs should NOT bubble up to folder previews.
// This ensures consistency between indexing and preview generation.
func ShouldBubbleUpToFolderPreview(item ItemInfo) bool {
	if item.Type == "directory" || !item.HasPreview {
		return false
	}
	// Get the simple type (e.g., "image", "video", "text")
	simpleType := strings.Split(item.Type, "/")[0]
	// Only allow images, videos, and audio with album art to bubble up
	if simpleType == "image" || simpleType == "video" || simpleType == "audio" {
		return true
	}
	return false
}
