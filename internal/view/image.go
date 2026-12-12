package view

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/helightxu/xinkgo/internal/media"
)

// errImageNotAFile is what a loader gives back for an address that names
// no file of the vault. The view keeps its description in its place.
var errImageNotAFile = errors.New("not a file of the vault")

// imageEntry is a picture the preview has read, or is reading. Its source
// is shared by every paragraph that names the same picture.
type imageEntry struct {
	once sync.Once
	src  ui.ImageSource
}

// imageSources reads the pictures a Markdown view names from the folder
// of the note, off the main thread. MyGo's own FileImages reads a URL once
// and keeps the answer for ever; a picture pasted or saved after the first
// look would stay a description. A vault's own files change as notes are
// written, so a failed read is forgotten and can be tried again.
//
// The words of an address, as %20 for a space, are the path a note names;
// absolute paths and file: addresses are read as they are, and addresses
// on the web, data URLs and files the app cannot show are left as their
// descriptions. Only a picture the app can decode is handed to the view:
// MyGo's image element asks it for its size, which no other file has.
type imageSources struct {
	dir    string
	loaded sync.Map // path → *imageEntry
}

func newImageSources(dir string) *imageSources {
	return &imageSources{dir: dir}
}

// LoadImage is the markdown.Options.LoadImage the view is given.
func (s *imageSources) LoadImage(address string) (ui.ImageSource, error) {
	path, ok := s.pathOf(address)
	if !ok {
		return nil, errImageNotAFile
	}
	v, _ := s.loaded.LoadOrStore(path, &imageEntry{})
	e := v.(*imageEntry)
	e.once.Do(func() { e.src = s.read(path) })
	if e.src == nil {
		// Let a later look ask again: the file may be on its way in.
		s.loaded.CompareAndDelete(path, v)
		return nil, errImageNotAFile
	}
	return e.src, nil
}

// pathOf is the file an image's address names, or false when it is not a
// file of the note's own folder.
func (s *imageSources) pathOf(address string) (string, bool) {
	if address == "" || strings.HasPrefix(address, "data:") ||
		strings.Contains(address, "://") {
		return "", false
	}
	path := strings.TrimPrefix(address, "file:")
	if u, err := url.PathUnescape(path); err == nil {
		path = u
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(s.dir, filepath.FromSlash(path))
	}
	return path, media.IsImage(path)
}

// read makes the picture at path, or nil if it is not one the app can
// show. The caller keeps only pictures it could make.
func (s *imageSources) read(path string) ui.ImageSource {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	if strings.EqualFold(filepath.Ext(path), ".svg") {
		src, err := ui.ParseSVG(data)
		if err != nil {
			return nil
		}
		return src
	}
	src, err := ui.DecodeBitmap(data)
	if err != nil {
		return nil
	}
	return src
}
