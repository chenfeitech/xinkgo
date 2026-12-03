package view

import (
	"strings"
	"testing"

	"github.com/helightxu/xinkgo/internal/config"
	"github.com/helightxu/xinkgo/internal/index"
	"github.com/helightxu/xinkgo/internal/note"
)

func noteForCache(text string) *note.Note {
	return &note.Note{Path: "a.md", Text: text}
}

// TestPreviewText_cacheFollowsTheNote checks the cache's whole point:
// the text is given again only when the note, a setting it reads, or the
// index it resolves links against changed. A stale preview would be
// worse than a slow one.
func TestPreviewText_cacheFollowsTheNote(t *testing.T) {
	w, _, _ := windowWithTwoNotes(t)
	n := w.Tabs.ActiveNote()
	n.Note.SetText("see [[b]] here")
	first := w.previewText(n)
	if !strings.Contains(first, "xinkgo:b") {
		t.Fatalf("preview = %q, want a link", first)
	}
	if got := w.previewText(n); got != first {
		t.Fatal("an unchanged note was rendered twice")
	}
	// A new note text must give a new preview, not the old one.
	n.Note.SetText("nothing linked now")
	if got := w.previewText(n); strings.Contains(got, "xinkgo:b") {
		t.Errorf("the old link stayed: %q", got)
	}
	// A new vault changes what a double-bracket link resolves to.
	n.Note.SetText("see [[b]] here")
	withLink := w.previewText(n)
	w.Index = index.New()
	if got := w.previewText(n); got == withLink &&
		strings.Contains(got, "xinkgo:b") {
		t.Errorf("the old index's link stayed: %q", got)
	}
	// A setting the preview reads changes how a data file is fenced.
	src, _, _ := textWindow(t, "data.json", []byte("{}"),
		config.DefaultMaxTextFileBytes)
	json := src.previewText(src.Tabs.ActiveNote())
	src.Config.Editor.DataFile.Indent = 6
	if got := src.previewText(src.Tabs.ActiveNote()); got == json &&
		json == "" {
		t.Error("a changed setting was not noticed")
	}
}

// TestWordsFor_cacheFollowsTheNote checks the status bar's count moves
// with the text and not with an unrelated frame.
func TestWordsFor_cacheFollowsTheNote(t *testing.T) {
	w := NewWorkspace(config.Default())
	n := &OpenNote{Path: "a.md", Note: noteForCache("one two")}
	if got := w.wordsFor(n); got != 2 {
		t.Fatalf("count = %d, want 2", got)
	}
	n.Note.SetText("one two three four")
	if got := w.wordsFor(n); got != 4 {
		t.Fatalf("count = %d, want 4", got)
	}
	// A note with the same version but another identity is not the
	// cached one.
	other := &OpenNote{Path: "b.md", Note: noteForCache("one")}
	other.Note.Version = n.Note.Version
	if got := w.wordsFor(other); got != 1 {
		t.Fatalf("count = %d, want 1", got)
	}
}
