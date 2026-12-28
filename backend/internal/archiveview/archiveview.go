// Package archiveview reads the contents of archives without extracting them to disk.
package archiveview

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/bzip2"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"time"

	"github.com/bodgit/sevenzip"
	"github.com/gtsteffaniak/filebrowser/backend/internal/archiveencoding"
	"github.com/nwaples/rardecode/v2"
	"github.com/ulikunitz/xz"
)

// MaxEntries is the most entries a listing returns.
const MaxEntries = 50000

// maxRarDictionary bounds the memory a crafted RAR file can ask for.
const maxRarDictionary = 256 << 20

var (
	// ErrUnsupported means the file name is not one of a supported archive.
	ErrUnsupported = errors.New("unsupported archive format")
	// ErrNotFound means the archive has no such file.
	ErrNotFound = errors.New("file not found in archive")
	// ErrEncrypted means the file needs a password.
	ErrEncrypted = errors.New("file is password protected")

	errStop = errors.New("stop")
)

// Entry is a file or folder inside an archive.
type Entry struct {
	// Index identifies the entry: its position in the archive.
	Index    int       `json:"index"`
	Path     string    `json:"path"` // slash separated, relative, without a trailing slash
	Size     int64     `json:"size"` // -1 when the archive does not tell
	Modified time.Time `json:"modified"`
	// LocalTime is set when the archive has no time zone: Modified then holds the wall clock
	// time of whoever made it, marked as UTC.
	LocalTime bool `json:"localTime,omitempty"`
	IsDir     bool `json:"isDir,omitempty"`
	Encrypted bool `json:"encrypted,omitempty"`
}

// Listing is the content of an archive.
type Listing struct {
	Entries []Entry `json:"entries"`
	// Truncated is set when the archive has more than MaxEntries entries.
	Truncated bool `json:"truncated"`
}

type visitFunc func(e Entry, open func() (io.ReadCloser, error)) error

type walkFunc func(ctx context.Context, f *os.File, locale string, visit visitFunc) error

func walkerFor(name string) walkFunc {
	lower := strings.ToLower(name)
	hasSuffix := func(suffixes ...string) bool {
		for _, s := range suffixes {
			if strings.HasSuffix(lower, s) {
				return true
			}
		}
		return false
	}
	switch {
	case hasSuffix(".zip"):
		return walkZip
	case hasSuffix(".7z"):
		return walk7z
	case hasSuffix(".rar"):
		return walkRar
	case hasSuffix(".tar"):
		return walkTar(func(r io.Reader) (io.Reader, error) { return r, nil })
	case hasSuffix(".tar.gz", ".tgz"):
		return walkTar(func(r io.Reader) (io.Reader, error) { return gzip.NewReader(r) })
	case hasSuffix(".tar.bz2", ".tbz2", ".tbz"):
		return walkTar(func(r io.Reader) (io.Reader, error) { return bzip2.NewReader(r), nil })
	case hasSuffix(".tar.xz", ".txz"):
		return walkTar(func(r io.Reader) (io.Reader, error) { return xz.NewReader(r) })
	}
	return nil
}

// Supported reports whether the file name is one of an archive that can be read.
func Supported(name string) bool {
	return walkerFor(name) != nil
}

func walk(ctx context.Context, realPath, locale string, visit visitFunc) error {
	walker := walkerFor(realPath)
	if walker == nil {
		return ErrUnsupported
	}
	f, err := os.Open(realPath)
	if err != nil {
		return err
	}
	defer f.Close()
	err = walker(ctx, f, locale, func(e Entry, open func() (io.ReadCloser, error)) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return visit(e, open)
	})
	if errors.Is(err, errStop) {
		return nil
	}
	return err
}

// List returns the files and folders of the archive. Entries with unusable names, links and
// special files are left out. The locale decides how ZIP names without encoding are read.
func List(ctx context.Context, realPath, locale string) (*Listing, error) {
	result := &Listing{Entries: []Entry{}}
	err := walk(ctx, realPath, locale, func(e Entry, _ func() (io.ReadCloser, error)) error {
		if len(result.Entries) >= MaxEntries {
			result.Truncated = true
			return errStop
		}
		result.Entries = append(result.Entries, e)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Read calls fn with the content of the file at the given index. The reader is only valid
// until fn returns.
func Read(ctx context.Context, realPath, locale string, index int, fn func(e Entry, r io.Reader) error) error {
	found := false
	err := walk(ctx, realPath, locale, func(e Entry, open func() (io.ReadCloser, error)) error {
		if e.Index < index {
			return nil
		}
		if e.Index > index || e.IsDir {
			return errStop
		}
		found = true
		if e.Encrypted {
			return ErrEncrypted
		}
		rc, err := open()
		if err != nil {
			return err
		}
		defer rc.Close()
		if err := fn(e, &contextReader{ctx: ctx, r: rc}); err != nil {
			return err
		}
		return errStop
	})
	if err != nil {
		return err
	}
	if !found {
		return ErrNotFound
	}
	return nil
}

// contextReader stops a long decompression when the client is gone.
type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (c *contextReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}

// cleanName makes a name relative and slash separated. ok is false for names that point
// outside of the archive or to its root.
func cleanName(name string) (cleaned string, ok bool) {
	name = strings.ToValidUTF8(strings.ReplaceAll(name, "\\", "/"), "\uFFFD")
	cleaned = path.Clean(strings.TrimLeft(name, "/"))
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", false
	}
	return cleaned, true
}

func walkZip(_ context.Context, f *os.File, locale string, visit visitFunc) error {
	info, err := f.Stat()
	if err != nil {
		return err
	}
	zr, err := zip.NewReader(f, info.Size())
	if err != nil {
		return err
	}
	names := zipNames(zr.File, locale)
	for i, zf := range zr.File {
		mode := zf.Mode()
		isDir := mode.IsDir() || strings.HasSuffix(names[i], "/") || strings.HasSuffix(names[i], "\\")
		name, ok := cleanName(names[i])
		if !ok || (!isDir && !mode.IsRegular()) {
			continue
		}
		e := Entry{
			Index:     i,
			Path:      name,
			Size:      int64(zf.UncompressedSize64), //nolint:gosec // a bogus size only gives a bogus number
			Modified:  zf.Modified,
			IsDir:     isDir,
			Encrypted: zf.Flags&1 != 0,
			// The zip package only leaves UTC on times without a zone
			LocalTime: zf.ModifiedDate != 0 && zf.Modified.Location() == time.UTC,
		}
		if err := visit(e, zf.Open); err != nil {
			return err
		}
	}
	return nil
}

// zipNames decodes all names. Unlike extraction it never fails: names whose encoding is
// ambiguous are read with the one that is usual for the locale.
func zipNames(files []*zip.File, locale string) []string {
	inspected := archiveencoding.Inspect(files)
	choice := inspected.Suggested
	if choice == "" {
		preferred := localeEncoding(locale)
		for _, c := range inspected.Candidates {
			if c.Encoding == preferred {
				choice = preferred
			}
		}
	}
	if choice == "" {
		choice = "cp437" // the default of the ZIP format, it can decode anything
	}
	if names, err := archiveencoding.DecodeNames(files, choice); err == nil {
		return names
	}
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = f.Name
	}
	return names
}

func localeEncoding(locale string) string {
	l := strings.ToLower(strings.ReplaceAll(locale, "_", "-"))
	switch {
	case strings.HasPrefix(l, "ja"):
		return "cp932"
	case strings.HasPrefix(l, "ko"):
		return "euc-kr"
	case strings.HasPrefix(l, "zh") && (strings.HasSuffix(l, "tw") || strings.HasSuffix(l, "hk")):
		return "big5"
	case strings.HasPrefix(l, "zh"):
		return "gb18030"
	}
	return ""
}

func walkTar(decompress func(io.Reader) (io.Reader, error)) walkFunc {
	return func(ctx context.Context, f *os.File, _ string, visit visitFunc) error {
		r, err := decompress(bufio.NewReaderSize(&contextReader{ctx: ctx, r: f}, 1<<16))
		if err != nil {
			return err
		}
		tr := tar.NewReader(&contextReader{ctx: ctx, r: r})
		for i := 0; ; i++ {
			h, err := tr.Next()
			if err == io.EOF {
				return nil
			}
			if err != nil {
				return err
			}
			name, ok := cleanName(h.Name)
			if !ok || (h.Typeflag != tar.TypeDir && h.Typeflag != tar.TypeReg) {
				continue
			}
			e := Entry{Index: i, Path: name, Size: h.Size, Modified: h.ModTime, IsDir: h.Typeflag == tar.TypeDir}
			if err := visit(e, func() (io.ReadCloser, error) { return io.NopCloser(tr), nil }); err != nil {
				return err
			}
		}
	}
}

func walk7z(_ context.Context, f *os.File, _ string, visit visitFunc) error {
	info, err := f.Stat()
	if err != nil {
		return err
	}
	zr, err := sevenzip.NewReader(f, info.Size())
	if err != nil {
		return sevenZipError(err)
	}
	for i, zf := range zr.File {
		mode := zf.Mode()
		name, ok := cleanName(zf.Name)
		if !ok || (!mode.IsDir() && !mode.IsRegular()) {
			continue
		}
		e := Entry{
			Index:    i,
			Path:     name,
			Size:     int64(zf.UncompressedSize), //nolint:gosec // a bogus size only gives a bogus number
			Modified: zf.Modified,
			IsDir:    mode.IsDir(),
		}
		open := func() (io.ReadCloser, error) {
			rc, err := zf.Open()
			if err != nil {
				return nil, sevenZipError(err)
			}
			return sevenZipReader{rc}, nil
		}
		if err := visit(e, open); err != nil {
			return err
		}
	}
	return nil
}

// sevenZipReader reports a missing password, which only shows while reading.
type sevenZipReader struct{ io.ReadCloser }

func (r sevenZipReader) Read(p []byte) (int, error) {
	n, err := r.ReadCloser.Read(p)
	if err != nil && err != io.EOF {
		err = sevenZipError(err)
	}
	return n, err
}

func sevenZipError(err error) error {
	var readErr *sevenzip.ReadError
	if errors.As(err, &readErr) && readErr.Encrypted {
		return ErrEncrypted
	}
	return err
}

func walkRar(ctx context.Context, f *os.File, _ string, visit visitFunc) error {
	// A plain reader: opening by name would also read the other volumes next to the file
	rr, err := rardecode.NewReader(&contextReader{ctx: ctx, r: f}, rardecode.MaxDictionarySize(maxRarDictionary))
	if err != nil {
		return rarError(err)
	}
	for i := 0; ; i++ {
		h, err := rr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return rarError(err)
		}
		name, ok := cleanName(h.Name)
		if !ok || (!h.IsDir && h.Mode()&fs.ModeType != 0) {
			continue
		}
		e := Entry{
			Index:     i,
			Path:      name,
			Size:      h.UnPackedSize,
			Modified:  h.ModificationTime,
			IsDir:     h.IsDir,
			Encrypted: h.Encrypted,
		}
		if h.UnKnownSize {
			e.Size = -1
		}
		if err := visit(e, func() (io.ReadCloser, error) { return io.NopCloser(rr), nil }); err != nil {
			return err
		}
	}
}

func rarError(err error) error {
	if errors.Is(err, rardecode.ErrArchiveEncrypted) || errors.Is(err, rardecode.ErrArchivedFileEncrypted) {
		return fmt.Errorf("%w: %w", ErrEncrypted, err)
	}
	return err
}
