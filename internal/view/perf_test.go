package view

import (
	"strconv"
	"strings"
	"testing"

	"github.com/helightxu/xinkgo/internal/config"
	"github.com/helightxu/xinkgo/internal/index"
	"github.com/helightxu/xinkgo/internal/note"
)

func benchNote(text string) *OpenNote {
	return &OpenNote{Path: "bench.md", Note: &note.Note{
		Path: "bench.md", Text: text,
	}}
}

func benchPreviewText(w *Workspace, n *OpenNote) string {
	return w.previewText(n)
}

func BenchmarkPreviewText_longNote(b *testing.B) {
	w := NewWorkspace(config.Default())
	w.Index = index.New()
	text := strings.Repeat("A paragraph with [[b]] and words to count.\n",
		2000)
	n := benchNote(text)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = benchPreviewText(w, n)
	}
}

func BenchmarkWordsIn_longNote(b *testing.B) {
	text := strings.Repeat("A paragraph with words to count.\n", 2000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = wordsIn(text)
	}
}

func BenchmarkWordsFor_longNoteUnchanged(b *testing.B) {
	w := NewWorkspace(config.Default())
	text := strings.Repeat("A paragraph with words to count.\n", 2000)
	n := benchNote(text)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = w.wordsFor(n)
	}
}

func BenchmarkWordsFor_longNoteChanged(b *testing.B) {
	w := NewWorkspace(config.Default())
	text := strings.Repeat("A paragraph with words to count.\n", 2000)
	n := benchNote(text)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n.Note.Version++
		_ = w.wordsFor(n)
	}
}

func BenchmarkWordsFor_longNoteNewText(b *testing.B) {
	w := NewWorkspace(config.Default())
	text := strings.Repeat("A paragraph with words to count.\n", 2000)
	n := benchNote(text)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n.Note.Text = text + strconv.Itoa(i)
		n.Note.Version++
		_ = w.wordsFor(n)
	}
}
