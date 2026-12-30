// Package memo reads and writes memos: a Markdown text with its images in one file.
//
// The format is TextPack, the zipped form of TextBundle (http://textbundle.org/spec/):
//
//	info.json   version, type and settings of the apps that wrote it
//	text.md     the text, with images as ![](assets/name.png)
//	assets/     the images
//
// Some apps put these inside a "Name.textbundle/" folder of the zip; both are read, and the
// layout of a file is kept when it is saved.
package memo

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	// Extension of a memo.
	Extension = ".textpack"
	// MimeType of a memo. There is no registered one.
	MimeType = "application/x-textpack"

	// MaxTextBytes is the longest text of a memo.
	MaxTextBytes = 1 << 20
	// MaxAssetBytes is the largest size of one image.
	MaxAssetBytes = 20 << 20
	// MaxBundleBytes is the largest size of a whole memo that is written.
	MaxBundleBytes = 100 << 20

	maxInfoBytes = 256 << 10
	maxEntries   = 5000

	assetDir       = "assets/"
	defaultInfoVer = 2
	markdownType   = "net.daringfireball.markdown"
	// settingsKey holds the settings of this app in info.json.
	settingsKey = "com.github.gtsteffaniak.filebrowser"
)

var (
	// ErrInvalid is returned for files that are not a readable memo.
	ErrInvalid = errors.New("the file is not a readable memo")
	// ErrNotFound is returned when an image is not in the memo.
	ErrNotFound = errors.New("image not found in memo")
	// ErrTooLarge is returned when a part of the memo is over its limit.
	ErrTooLarge = errors.New("the memo is too large")
	// ErrBadAsset is returned for new images with a name or content that is not accepted.
	ErrBadAsset = errors.New("the image is not accepted")
	// ErrBadSettings is returned for an unknown color.
	ErrBadSettings = errors.New("invalid memo settings")
)

// imageTypes are the images that are shown. SVG is left out since it can run scripts.
var imageTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".avif": "image/avif",
}

// ownAsset are the names given to images added here. Only these are ever removed: an app that
// wrote the memo may refer to its own files in ways we do not know.
var ownAsset = regexp.MustCompile(`^img-\d{8}-[0-9a-f]{8}\.(png|jpg|gif|webp)$`)

var colors = map[string]bool{
	"": true, "red": true, "orange": true, "yellow": true, "green": true, "blue": true, "violet": true,
}

// Settings are what this app keeps about a memo besides its text.
type Settings struct {
	// Hidden keeps the text out of file listings. It does not encrypt anything.
	Hidden bool `json:"hidden"`
	// Color is the name of the background color, "" for none.
	Color string `json:"color"`
}

// Asset is an image inside a memo.
type Asset struct {
	// Name is the path below assets/.
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// Memo is the content of a memo without the images themselves.
type Memo struct {
	Settings
	Text   string  `json:"text"`
	Assets []Asset `json:"assets"`
	// Revision changes with every change of the content.
	Revision string `json:"revision"`
}

// Preview is the start of a memo for file listings.
type Preview struct {
	Settings
	Text      string
	Truncated bool
	// Image is the name of the first image, if any.
	Image string
}

// NewAsset is an image to add.
type NewAsset struct {
	Name string
	Data io.Reader
}

// Update is a new state of a memo.
type Update struct {
	Settings
	Text   string
	Assets []NewAsset
	// Remove names images to drop. Only those added by this app that the text does not use are.
	Remove []string
}

// IsMemo reports whether the name is that of a memo.
func IsMemo(name string) bool {
	return strings.EqualFold(path.Ext(name), Extension)
}

// ImageType returns the content type an image is sent with, "" when it is not shown.
func ImageType(name string) string {
	return imageTypes[strings.ToLower(path.Ext(name))]
}

// bundle is an open memo.
type bundle struct {
	file   *os.File
	zip    *zip.Reader
	prefix string // folder in the zip, "" or "Name.textbundle/"
	text   *zip.File
	info   *zip.File
	assets []*zip.File
}

func open(realPath string) (*bundle, error) {
	f, err := os.Open(realPath)
	if err != nil {
		return nil, err
	}
	b, err := newBundle(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	return b, nil
}

func newBundle(f *os.File) (*bundle, error) {
	stat, err := f.Stat()
	if err != nil {
		return nil, err
	}
	zr, err := zip.NewReader(f, stat.Size())
	if err != nil || len(zr.File) > maxEntries {
		return nil, ErrInvalid
	}
	b := &bundle{file: f, zip: zr}
	for _, zf := range zr.File {
		dir, base := path.Split(zf.Name)
		if !isTextName(base) || !isBundleDir(dir) || !zf.Mode().IsRegular() {
			continue
		}
		// text.md wins over e.g. text.html next to it
		if b.text == nil || base == "text.md" {
			b.text, b.prefix = zf, dir
		}
	}
	if b.text == nil || b.text.Flags&1 != 0 {
		return nil, ErrInvalid
	}
	for _, zf := range zr.File {
		name, ok := strings.CutPrefix(zf.Name, b.prefix)
		if !ok || !zf.Mode().IsRegular() {
			continue
		}
		if name == "info.json" {
			b.info = zf
		} else if asset, isAsset := strings.CutPrefix(name, assetDir); isAsset && asset != "" {
			b.assets = append(b.assets, zf)
		}
	}
	return b, nil
}

func (b *bundle) close() { b.file.Close() }

func isTextName(base string) bool {
	return strings.HasPrefix(base, "text.") && len(base) > len("text.")
}

func isBundleDir(dir string) bool {
	return dir == "" || strings.HasSuffix(dir, ".textbundle/") && strings.Count(dir, "/") == 1
}

func (b *bundle) assetName(zf *zip.File) string {
	return strings.TrimPrefix(zf.Name, b.prefix+assetDir)
}

// revision is made of the checksums in the zip directory, so nothing has to be decompressed.
func (b *bundle) revision() string {
	lines := make([]string, 0, len(b.zip.File))
	for _, zf := range b.zip.File {
		lines = append(lines, fmt.Sprintf("%q %08x %d", zf.Name, zf.CRC32, zf.UncompressedSize64))
	}
	sort.Strings(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:16])
}

// readEntry reads up to limit bytes; the size in the zip directory is not trusted.
func readEntry(zf *zip.File, limit int) (data []byte, more bool, err error) {
	rc, err := zf.Open()
	if err != nil {
		return nil, false, ErrInvalid
	}
	defer rc.Close()
	data, err = io.ReadAll(io.LimitReader(rc, int64(limit)+1))
	if err != nil {
		return nil, false, ErrInvalid
	}
	if len(data) > limit {
		return data[:limit], true, nil
	}
	return data, false, nil
}

// readInfo returns info.json, or an empty one when it is missing or damaged.
func (b *bundle) readInfo() map[string]json.RawMessage {
	info := map[string]json.RawMessage{}
	if b.info == nil {
		return info
	}
	data, more, err := readEntry(b.info, maxInfoBytes)
	if err != nil || more || json.Unmarshal(data, &info) != nil || info == nil {
		return map[string]json.RawMessage{}
	}
	return info
}

func settingsOf(info map[string]json.RawMessage) Settings {
	var s Settings
	if json.Unmarshal(info[settingsKey], &s) != nil {
		return Settings{}
	}
	if !colors[s.Color] {
		s.Color = ""
	}
	return s
}

// Read returns the text, settings and list of images of the memo at realPath.
func Read(realPath string) (*Memo, error) {
	b, err := open(realPath)
	if err != nil {
		return nil, err
	}
	defer b.close()
	text, more, err := readEntry(b.text, MaxTextBytes)
	if err != nil {
		return nil, err
	}
	if more {
		return nil, ErrTooLarge
	}
	m := &Memo{
		Settings: settingsOf(b.readInfo()),
		Text:     strings.ToValidUTF8(string(text), "\uFFFD"),
		Assets:   []Asset{},
		Revision: b.revision(),
	}
	for _, zf := range b.assets {
		m.Assets = append(m.Assets, Asset{Name: b.assetName(zf), Size: int64(zf.UncompressedSize64)}) //nolint:gosec // only shown
	}
	return m, nil
}

// Revision returns the revision of the memo at realPath.
func Revision(realPath string) (string, error) {
	b, err := open(realPath)
	if err != nil {
		return "", err
	}
	defer b.close()
	return b.revision(), nil
}

// ReadPreview returns up to maxText bytes of the text. A hidden memo has no text and image.
func ReadPreview(realPath string, maxText int) (*Preview, error) {
	b, err := open(realPath)
	if err != nil {
		return nil, err
	}
	defer b.close()
	p := &Preview{Settings: settingsOf(b.readInfo())}
	if p.Hidden {
		return p, nil
	}
	text, more, err := readEntry(b.text, maxText)
	if err != nil {
		return nil, err
	}
	if more {
		text = trimPartialRune(text)
	}
	p.Text = strings.ToValidUTF8(string(text), "\uFFFD")
	p.Truncated = more
	first := -1
	for _, zf := range b.assets {
		name := b.assetName(zf)
		if ImageType(name) == "" {
			continue
		}
		if at := assetIndex(p.Text, name); at >= 0 && (first < 0 || at < first) {
			first, p.Image = at, name
		}
	}
	return p, nil
}

func trimPartialRune(b []byte) []byte {
	for i := 0; i < utf8.UTFMax-1 && len(b) > 0; i++ {
		if r, size := utf8.DecodeLastRune(b); r != utf8.RuneError || size != 1 {
			break
		}
		b = b[:len(b)-1]
	}
	return b
}

// assetIndex is where the text refers to an image, -1 when it does not. Names are written as
// they are or percent-encoded.
func assetIndex(text, name string) int {
	if at := strings.Index(text, assetDir+name); at >= 0 {
		return at
	}
	return strings.Index(text, assetDir+escapeName(name))
}

// escapeName encodes like encodeURI does in the browser.
func escapeName(name string) string {
	const keep = "-_.!~*'();/?:@&=+$,#"
	var sb strings.Builder
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte(keep, c) >= 0 {
			sb.WriteByte(c)
		} else {
			fmt.Fprintf(&sb, "%%%02X", c)
		}
	}
	return sb.String()
}

// ReadAsset returns the content of an image. Images over MaxAssetBytes are refused.
func ReadAsset(realPath, name string) ([]byte, error) {
	b, err := open(realPath)
	if err != nil {
		return nil, err
	}
	defer b.close()
	for _, zf := range b.assets {
		if b.assetName(zf) != name {
			continue
		}
		data, more, err := readEntry(zf, MaxAssetBytes)
		if err != nil {
			return nil, err
		}
		if more {
			return nil, ErrTooLarge
		}
		return data, nil
	}
	return nil, ErrNotFound
}
