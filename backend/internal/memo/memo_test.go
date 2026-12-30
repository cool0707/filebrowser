package memo

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const imageA = "img-20261230-0123abcd.png"

var png = append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{1}, 64)...)

func save(t *testing.T, realPath, from string, u Update) {
	t.Helper()
	var buf bytes.Buffer
	if err := Write(&buf, from, u); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(realPath, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func writeZip(t *testing.T, files map[string]string) string {
	t.Helper()
	realPath := filepath.Join(t.TempDir(), "other.textpack")
	f, err := os.Create(realPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(w, content)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return realPath
}

func TestRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.textpack")
	text := "買い物\n![](assets/" + imageA + ")"
	save(t, p, "", Update{Text: text, Settings: Settings{Color: "green"}, Assets: []NewAsset{{imageA, bytes.NewReader(png)}}})

	m, err := Read(p)
	if err != nil {
		t.Fatal(err)
	}
	if m.Text != text || m.Color != "green" || m.Hidden || len(m.Assets) != 1 || m.Assets[0].Name != imageA {
		t.Fatalf("unexpected memo: %+v", m)
	}
	data, err := ReadAsset(p, imageA)
	if err != nil || !bytes.Equal(data, png) {
		t.Fatalf("image differs: %v", err)
	}

	// The image is kept without sending it again, and the revision follows the content
	save(t, p, p, Update{Text: text + "!"})
	changed, err := Read(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed.Assets) != 1 || changed.Revision == m.Revision {
		t.Fatalf("unexpected memo after change: %+v", changed)
	}
	save(t, p, p, Update{Text: text, Settings: Settings{Color: "green"}})
	if rev, _ := Revision(p); rev != m.Revision {
		t.Fatal("the same content must have the same revision")
	}
}

func TestRemoveOnlyDropsOwnUnusedImages(t *testing.T) {
	p := writeZip(t, map[string]string{
		"text.md": "old", "assets/" + imageA: string(png), "assets/theirs.png": string(png),
	})
	save(t, p, p, Update{Text: "none"})
	if m, _ := Read(p); len(m.Assets) != 2 {
		t.Fatalf("nothing may be removed without being asked: %+v", m.Assets)
	}
	remove := []string{imageA, "theirs.png"}
	save(t, p, p, Update{Text: "assets/" + imageA, Remove: remove})
	if m, _ := Read(p); len(m.Assets) != 2 {
		t.Fatalf("a used image was removed: %+v", m.Assets)
	}
	save(t, p, p, Update{Text: "none", Remove: remove})
	m, _ := Read(p)
	if len(m.Assets) != 1 || m.Assets[0].Name != "theirs.png" {
		t.Fatalf("unexpected images: %+v", m.Assets)
	}
}

func TestKeepsLayoutAndSettingsOfOtherApps(t *testing.T) {
	p := writeZip(t, map[string]string{
		"Note.textbundle/info.json":        `{"version":1,"net.shinyfrog.bear":{"pinned":1},"` + settingsKey + `":{"future":true}}`,
		"Note.textbundle/text.markdown":    "hi",
		"Note.textbundle/assets/a b.png":   string(png),
		"Note.textbundle/extra.bin":        "x",
		"__MACOSX/Note.textbundle/text.md": "junk",
	})
	save(t, p, p, Update{Text: "![](assets/a%20b.png)", Settings: Settings{Hidden: true}})

	zr, err := zip.OpenReader(p)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	entries := map[string]string{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		data, _ := io.ReadAll(rc)
		rc.Close()
		entries[f.Name] = string(data)
	}
	if entries["Note.textbundle/text.markdown"] != "![](assets/a%20b.png)" || entries["Note.textbundle/extra.bin"] != "x" {
		t.Fatalf("layout changed: %v", entries)
	}
	var info map[string]map[string]any
	_ = json.Unmarshal([]byte(strings.Replace(entries["Note.textbundle/info.json"], `"version": 1,`, "", 1)), &info)
	if info["net.shinyfrog.bear"]["pinned"] != 1.0 || info[settingsKey]["future"] != true || info[settingsKey]["hidden"] != true {
		t.Fatalf("settings lost: %s", entries["Note.textbundle/info.json"])
	}
}

func TestPreview(t *testing.T) {
	p := writeZip(t, map[string]string{
		"text.md":        "あいう![](assets/b%20c.png)![](assets/a.png)",
		"assets/a.png":   string(png),
		"assets/b c.png": string(png),
	})
	prev, err := ReadPreview(p, 1000)
	if err != nil || prev.Image != "b c.png" || prev.Truncated {
		t.Fatalf("unexpected preview %+v %v", prev, err)
	}
	if prev, _ = ReadPreview(p, 5); prev.Text != "あ" || !prev.Truncated {
		t.Fatalf("a cut character must be dropped: %+v", prev)
	}
	save(t, p, p, Update{Text: "secret", Settings: Settings{Hidden: true}})
	if prev, _ = ReadPreview(p, 1000); !prev.Hidden || prev.Text != "" || prev.Image != "" {
		t.Fatalf("hidden memo shows content: %+v", prev)
	}
}

func TestRefusals(t *testing.T) {
	bad := []struct {
		name string
		data []byte
		want error
	}{
		{"../x.png", png, ErrBadAsset},
		{"img-20261230-0123abcd.svg", []byte("<svg/>"), ErrBadAsset},
		{imageA, []byte("<html>"), ErrBadAsset},
		{imageA, append(append([]byte{}, png...), make([]byte, MaxAssetBytes)...), ErrTooLarge},
	}
	for _, c := range bad {
		err := Write(io.Discard, "", Update{Assets: []NewAsset{{c.name, bytes.NewReader(c.data)}}})
		if !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
	}
	if err := Write(io.Discard, "", Update{Text: strings.Repeat("a", MaxTextBytes+1)}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("long text: %v", err)
	}
	if err := Write(io.Discard, "", Update{Settings: Settings{Color: "url(x)"}}); !errors.Is(err, ErrBadSettings) {
		t.Errorf("color: %v", err)
	}
	if _, err := Read(writeZip(t, map[string]string{"a.txt": ""})); !errors.Is(err, ErrInvalid) {
		t.Errorf("zip without text: %v", err)
	}
	if _, err := Read(writeZip(t, map[string]string{"text.md": strings.Repeat("a", MaxTextBytes+1)})); !errors.Is(err, ErrTooLarge) {
		t.Errorf("text that unpacks too large: %v", err)
	}
}
