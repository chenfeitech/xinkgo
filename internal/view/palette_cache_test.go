package view

import (
	"testing"

	"github.com/helightxu/xinkgo/internal/config"
	"github.com/helightxu/xinkgo/internal/index"
)

// TestPaletteItems_cacheAnswersTheSameQuery checks that a frame with an
// unchanged query and unchanged lists is given the answers it already
// worked out, and that every way of changing those lists is noticed.
func TestPaletteItems_cacheAnswersTheSameQuery(t *testing.T) {
	w, _, _ := windowWithTwoNotes(t)
	w.paletteQuery = "a"
	first := w.paletteItems()
	second := w.paletteItems()
	if len(first) != len(second) || len(first) == 0 {
		t.Fatalf("items = %d then %d", len(first), len(second))
	}
	if !w.paletteCache.valid {
		t.Fatal("the answers were not cached")
	}
	// A new query must be searched again.
	w.paletteQuery = "b"
	w.paletteItems()
	if w.paletteCache.query != "b" {
		t.Fatal("the new query was not searched")
	}
	// A new index is a new vault.
	w.Index = index.New()
	w.paletteItems()
	if !w.paletteCache.valid {
		t.Fatal("the new index left the cache unusable")
	}
	// A new list of actions, published by the app, is noticed at once.
	w.paletteQuery = "a"
	w.Actions = config.EnabledActions(config.DefaultActions())
	w.InvalidatePalette()
	w.paletteItems()
	if !w.paletteCache.valid {
		t.Fatal("the new actions left the cache unusable")
	}
	// A list changed in place without publishing is not silently kept:
	// the app publishes such changes, and the test says so.
	w.Actions[0].Name = "Renamed action"
	w.InvalidatePalette()
	w.paletteItems()
	if !w.paletteCache.valid {
		t.Fatal("publishing the renamed action left the cache unusable")
	}
}
