package memo

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"
)

// Write puts the updated memo into dst. realPath is the memo to start from, "" for a new one:
// images, unknown files and settings of other apps are taken over from it.
func Write(dst io.Writer, realPath string, update Update) error {
	if len(update.Text) > MaxTextBytes {
		return ErrTooLarge
	}
	if !colors[update.Color] {
		return ErrBadSettings
	}

	b := &bundle{zip: &zip.Reader{}}
	textName := "text.md"
	if realPath != "" {
		var err error
		if b, err = open(realPath); err != nil {
			return err
		}
		defer b.close()
		textName = b.text.Name
	}

	infoJSON, err := updatedInfo(b.readInfo(), update.Settings)
	if err != nil {
		return err
	}

	out := zip.NewWriter(dst)
	if err := writeEntry(out, b.prefix+"info.json", zip.Deflate, bytes.NewReader(infoJSON)); err != nil {
		return err
	}
	if err := writeEntry(out, textName, zip.Deflate, strings.NewReader(update.Text)); err != nil {
		return err
	}

	written := map[string]bool{}
	for _, zf := range b.zip.File {
		if zf == b.info || zf == b.text {
			continue
		}
		if b.isRemoved(zf, update) {
			continue
		}
		// Copies the compressed bytes as they are
		if err := out.Copy(zf); err != nil {
			return err
		}
		written[zf.Name] = true
	}
	for _, asset := range update.Assets {
		name := b.prefix + assetDir + asset.Name
		// Sent again after a lost answer. Names are random, so it is the same image.
		if written[name] {
			continue
		}
		data, err := checkedImage(asset)
		if err != nil {
			return err
		}
		// Images are compressed already
		if err := writeEntry(out, name, zip.Store, bytes.NewReader(data)); err != nil {
			return err
		}
		written[name] = true
	}
	return out.Close()
}

func (b *bundle) isRemoved(zf *zip.File, update Update) bool {
	name, ok := strings.CutPrefix(zf.Name, b.prefix+assetDir)
	return ok && slices.Contains(update.Remove, name) && ownAsset.MatchString(name) && assetIndex(update.Text, name) < 0
}

func checkedImage(asset NewAsset) ([]byte, error) {
	if !ownAsset.MatchString(asset.Name) {
		return nil, fmt.Errorf("%w: unexpected name", ErrBadAsset)
	}
	data, err := io.ReadAll(io.LimitReader(asset.Data, MaxAssetBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxAssetBytes {
		return nil, ErrTooLarge
	}
	if http.DetectContentType(data) != imageTypes[path.Ext(asset.Name)] {
		return nil, fmt.Errorf("%w: the content does not match the name", ErrBadAsset)
	}
	return data, nil
}

func writeEntry(out *zip.Writer, name string, method uint16, content io.Reader) error {
	w, err := out.CreateHeader(&zip.FileHeader{Name: name, Method: method, Modified: time.Now()})
	if err != nil {
		return err
	}
	_, err = io.Copy(w, content)
	return err
}

// updatedInfo sets our settings and leaves everything else in info.json alone.
func updatedInfo(info map[string]json.RawMessage, s Settings) ([]byte, error) {
	setDefault := func(key string, value any) {
		if _, ok := info[key]; !ok {
			info[key], _ = json.Marshal(value) //nolint:errchkjson // constants
		}
	}
	setDefault("version", defaultInfoVer)
	setDefault("type", markdownType)
	setDefault("transient", false)

	own := map[string]json.RawMessage{}
	if json.Unmarshal(info[settingsKey], &own) != nil || own == nil {
		own = map[string]json.RawMessage{}
	}
	var err error
	if own["hidden"], err = json.Marshal(s.Hidden); err != nil {
		return nil, err
	}
	if own["color"], err = json.Marshal(s.Color); err != nil {
		return nil, err
	}
	own["version"] = json.RawMessage("1")
	if info[settingsKey], err = json.Marshal(own); err != nil {
		return nil, err
	}
	return json.MarshalIndent(info, "", "  ")
}
