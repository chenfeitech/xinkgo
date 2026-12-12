package view

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/helightxu/xinkgo/internal/config"
)

// pictureFile is a PNG of one red pixel, no larger than it needs to be:
// the test knows the picture is drawn when the description's box is one
// DIP square, as the bitmap is, rather than a line of words.
func pictureFile(t *testing.T, dir, name string) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var b []byte
	w := &pngWriter{&b}
	if err := png.Encode(w, img); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestImageSources_readsThePicturesANoteNames checks the addresses the
// preview can be given: a relative path, a path with words escaped in it,
// a subfolder, an absolute path and a file: address.
func TestImageSources_readsThePicturesANoteNames(t *testing.T) {
	dir := t.TempDir()
	first := pictureFile(t, dir, "a.png")
	if err := os.MkdirAll(filepath.Join(dir, "a b"), 0o755); err != nil {
		t.Fatal(err)
	}
	pictureFile(t, filepath.Join(dir, "a b"), "c.png")
	s := newImageSources(dir)
	for _, address := range []string{
		"a.png", "a%20b/c.png", first, "file:" + first,
	} {
		src, err := s.LoadImage(address)
		if err != nil || src == nil {
			t.Errorf("LoadImage(%q) = %v, %v", address, src, err)
		}
	}
	for _, address := range []string{
		"", "https://example.com/a.png", "data:image/png;base64,eA==",
		"notes.txt", "gone.png",
	} {
		if src, err := s.LoadImage(address); err == nil || src != nil {
			t.Errorf("LoadImage(%q) = %v, %v, want a description",
				address, src, err)
		}
	}
}

// TestImageSources_aPictureSavedLaterIsRead checks the awkward moment:
// a note names a picture before the file is there. MyGo's own loader
// keeps the failed answer for ever; ours is asked again on the next look.
func TestImageSources_aPictureSavedLaterIsRead(t *testing.T) {
	dir := t.TempDir()
	s := newImageSources(dir)
	if _, err := s.LoadImage("later.png"); err == nil {
		t.Fatal("a missing picture was loaded")
	}
	pictureFile(t, dir, "later.png")
	src, err := s.LoadImage("later.png")
	if err != nil || src == nil {
		t.Fatalf("the picture saved later was not read: %v, %v", src, err)
	}
}

// TestPreview_imageIsShown checks the whole loop: a note names a picture
// beside it, the options hand MyGo a loader whose answer the view keeps,
// and the picture takes the place of its description once it is read.
// A fresh Options on every frame is what made a picture never appear.
func TestPreview_imageIsShown(t *testing.T) {
	dir := t.TempDir()
	pictureFile(t, dir, "a.png")
	note := filepath.Join(dir, "a.md")
	if err := os.WriteFile(note,
		[]byte("# a note\n\n![a picture](a.png)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	w := NewWorkspace(config.Default())
	n, err := w.Tabs.Open(note)
	if err != nil {
		t.Fatal(err)
	}
	src := w.previewText(n)
	tt := ui.NewTester(func(c *ui.Context) {
		opts := w.markdownOptions(c, note)
		markdown.View(c, src, opts)
	}, 600, 400)
	tt.Frame()
	// The loader reads on another thread; the frame it asks for is the
	// one that shows the picture in place of its description.
	time.Sleep(100 * time.Millisecond)
	for i := 0; i < 20; i++ {
		tt.Advance(20 * time.Millisecond)
		tt.Frame()
		if r, ok := tt.Find("a picture"); ok && r.W == 1 && r.H == 1 {
			return
		}
	}
	t.Fatalf("the picture never replaced its description: %v",
		tt.Texts())
}

// TestMarkdownOptions_images checks what the preview hands to MyGo: its
// own loader while pictures are shown, none when they are hidden, and
// the same Options from one frame to the next.
func TestMarkdownOptions_images(t *testing.T) {
	w := NewWorkspace(config.Default())
	var opts *markdown.Options
	tt := ui.NewTester(func(c *ui.Context) {
		opts = w.markdownOptions(c, "a.md")
	}, 400, 200)
	tt.Frame()
	if opts.LoadImage == nil {
		t.Fatal("pictures are not loaded")
	}
	tt.Frame()
	if w.imageOptions[imageKey{dir: "."}] == nil {
		t.Error("the view's options were not kept")
	}
	w.Config.Preview.ImageDisplay = config.ImageHidden
	tt.Frame()
	if opts.LoadImage != nil {
		t.Error("hidden pictures are still loaded")
	}
	if w.imageOptions[imageKey{dir: ".", hidden: true}] == nil {
		t.Error("hidden pictures have no view of their own")
	}
}
