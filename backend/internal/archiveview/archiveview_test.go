package archiveview

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ulikunitz/xz"
)

func writeFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func zipWith(t *testing.T, headers ...*zip.FileHeader) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, h := range headers {
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if h.Name[len(h.Name)-1] != '/' {
			if _, err = w.Write([]byte("content")); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func tarBytes(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, h := range []*tar.Header{
		{Name: "./", Typeflag: tar.TypeDir, Mode: 0o755},
		{Name: "./docs/", Typeflag: tar.TypeDir, Mode: 0o755},
		{Name: "./docs/メモ.txt", Typeflag: tar.TypeReg, Size: 5, Mode: 0o644},
		{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"},
		{Name: "b.txt", Typeflag: tar.TypeReg, Size: 6, Mode: 0o644},
	} {
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if h.Size > 0 {
			if _, err := tw.Write([]byte(map[int64]string{5: "hello", 6: "second"}[h.Size])); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// rarBytes builds a RAR 5 archive with stored files.
func rarBytes(files ...[2]string) []byte {
	vint := func(v int) []byte { return binary.AppendUvarint(nil, uint64(v)) }
	block := func(fields ...[]byte) []byte {
		body := bytes.Join(fields, nil)
		sized := append(vint(len(body)), body...)
		return append(binary.LittleEndian.AppendUint32(nil, crc32.ChecksumIEEE(sized)), sized...)
	}
	out := []byte("Rar!\x1a\x07\x01\x00")
	out = append(out, block(vint(1), vint(0), vint(0))...)
	for _, f := range files {
		name, data := f[0], f[1]
		out = append(out, block(
			vint(2), vint(2), vint(len(data)), // file header with a data area
			vint(4), vint(len(data)), vint(0o100644), // with a CRC
			binary.LittleEndian.AppendUint32(nil, crc32.ChecksumIEEE([]byte(data))),
			vint(0), vint(1), vint(len(name)), []byte(name),
		)...)
		out = append(out, data...)
	}
	return append(out, block(vint(5), vint(0), vint(0))...)
}

func list(t *testing.T, p, locale string) []Entry {
	t.Helper()
	l, err := List(context.Background(), p, locale)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	return l.Entries
}

func read(p string, index int) (string, error) {
	var content string
	err := Read(context.Background(), p, "", index, func(_ Entry, r io.Reader) error {
		b, err := io.ReadAll(r)
		content = string(b)
		return err
	})
	return content, err
}

func TestFormats(t *testing.T) {
	plain := tarBytes(t)
	var gz, x bytes.Buffer
	gw := gzip.NewWriter(&gz)
	_, _ = gw.Write(plain)
	_ = gw.Close()
	xw, err := xz.NewWriter(&x)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = xw.Write(plain)
	_ = xw.Close()

	archives := map[string]string{
		"a.tar":     writeFile(t, "a.tar", plain),
		"a.TGZ":     writeFile(t, "a.TGZ", gz.Bytes()),
		"a.tar.xz":  writeFile(t, "a.tar.xz", x.Bytes()),
		"sample.7z": "testdata/sample.7z",
		"a.rar":     writeFile(t, "a.rar", rarBytes([2]string{"docs/メモ.txt", "hello"}, [2]string{"b.txt", "second"})),
	}
	for name, p := range archives {
		t.Run(name, func(t *testing.T) {
			got := map[string]string{}
			for _, e := range list(t, p, "") {
				if e.IsDir {
					continue
				}
				content, err := read(p, e.Index)
				if err != nil {
					t.Fatalf("read %s: %v", e.Path, err)
				}
				if int64(len(content)) != e.Size {
					t.Errorf("%s: size %d, content %d", e.Path, e.Size, len(content))
				}
				got[e.Path] = content
			}
			if len(got) != 2 || got["docs/メモ.txt"] != "hello" || got["b.txt"] != "second" {
				t.Fatalf("got %v", got)
			}
		})
	}
}

func TestZipNames(t *testing.T) {
	kanji := &zip.FileHeader{Name: "\x89\xa1\x95\x6c\x8e\x73.txt", NonUTF8: true} // 横浜市.txt in CP932
	p := writeFile(t, "a.zip", zipWith(t, kanji))
	if got := list(t, p, "ja"); got[0].Path != "横浜市.txt" {
		t.Errorf("japanese locale: %q", got[0].Path)
	}
	// Another locale cannot tell, but must still list and read it
	if got := list(t, p, "en"); len(got) != 1 || got[0].Size != 7 {
		t.Errorf("english locale: %+v", got)
	}
	if content, err := read(p, 0); err != nil || content != "content" {
		t.Errorf("read: %q, %v", content, err)
	}
}

func TestZipUnsafeNames(t *testing.T) {
	p := writeFile(t, "a.zip", zipWith(t,
		&zip.FileHeader{Name: "../../evil.txt"}, &zip.FileHeader{Name: "/abs.txt"},
		&zip.FileHeader{Name: `win\dir\f.txt`}, &zip.FileHeader{Name: "empty/"}))
	paths := []string{}
	for _, e := range list(t, p, "") {
		paths = append(paths, e.Path)
	}
	if want := []string{"abs.txt", "win/dir/f.txt", "empty"}; !slices.Equal(paths, want) {
		t.Fatalf("got %q, want %q", paths, want)
	}
	for _, index := range []int{0, 3, 99} { // left out, folder, missing
		if _, err := read(p, index); !errors.Is(err, ErrNotFound) {
			t.Errorf("entry %d: %v", index, err)
		}
	}
}

func TestEncrypted(t *testing.T) {
	data := zipWith(t, &zip.FileHeader{Name: "a.txt"})
	// Set the encryption flag in the central directory
	data[bytes.Index(data, []byte("PK\x01\x02"))+8] |= 1
	p := writeFile(t, "a.zip", data)
	if got := list(t, p, ""); !got[0].Encrypted {
		t.Errorf("not marked as encrypted: %+v", got[0])
	}
	if _, err := read(p, 0); !errors.Is(err, ErrEncrypted) {
		t.Errorf("zip: %v", err)
	}
	if _, err := read("testdata/protected.7z", 0); !errors.Is(err, ErrEncrypted) {
		t.Errorf("7z: %v", err)
	}
}

func TestDamagedAndUnsupported(t *testing.T) {
	for _, name := range []string{"a.zip", "a.7z", "a.rar", "a.tar.gz", "a.tar.xz", "a.tar.bz2"} {
		if _, err := List(context.Background(), writeFile(t, name, []byte("not an archive at all")), ""); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if _, err := List(context.Background(), writeFile(t, "a.gz", nil), ""); !errors.Is(err, ErrUnsupported) {
		t.Errorf("gz: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := List(ctx, writeFile(t, "a.tar", tarBytes(t)), ""); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled: %v", err)
	}
}
