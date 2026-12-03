package view

import (
	"github.com/helightxu/xinkgo/internal/config"
	"github.com/helightxu/xinkgo/internal/index"
	"github.com/helightxu/xinkgo/internal/textfile"
)

// previewTextCache keeps the preview's text for the note on show. The
// preview is drawn every frame while the note is read much less often,
// so the whole text is worked out again only when what it is made from
// has changed.
type previewTextCache struct {
	path, text string
	version    uint64
	indexRev   uint64
	// key is only what previewText reads of the configuration and the
	// file's classification. Comparing the whole AppConfig by reflection
	// on every frame would cost more than the work it saves.
	key   previewKey
	valid bool
}

type previewKey struct {
	indent, maxFormatBytes uint64
	reason                 textfile.Reason
	softWrap               bool
	language               string
}

func previewKeyOf(cfg config.AppConfig, info textfile.Info) previewKey {
	return previewKey{
		indent:         cfg.Editor.DataFile.Indent,
		maxFormatBytes: cfg.Editor.DataFile.MaxFormatBytes,
		language:       info.Language,
		reason:         info.Reason,
		softWrap:       cfg.Editor.SoftWrap,
	}
}

// get is the cached preview text, or false when the caller must work it
// out again. A setting the preview reads (indent, formatting, source
// fence) invalidates it through the key.
func (c *previewTextCache) get(n *OpenNote, key previewKey,
	indexRev uint64) (string, bool) {
	if !c.valid || c.path != n.Path || c.version != n.Note.Version ||
		c.indexRev != indexRev || c.key != key {
		return "", false
	}
	return c.text, true
}

func (c *previewTextCache) put(n *OpenNote, key previewKey,
	indexRev uint64, text string) {
	c.path = n.Path
	c.version = n.Note.Version
	c.indexRev = indexRev
	c.key = key
	c.text = text
	c.valid = true
}

// wordCountCache is the status bar's word count for the note on show. It
// changes only when the note's text does.
type wordCountCache struct {
	path    string
	version uint64
	count   int
	valid   bool
}

func (c *wordCountCache) get(n *OpenNote) (int, bool) {
	if !c.valid || c.path != n.Path || c.version != n.Note.Version {
		return 0, false
	}
	return c.count, true
}

func (c *wordCountCache) put(n *OpenNote, count int) {
	c.path = n.Path
	c.version = n.Note.Version
	c.count = count
	c.valid = true
}

// wordsFor is the word count of the note on show, kept between frames.
func (w *Workspace) wordsFor(n *OpenNote) int {
	if count, ok := w.wordsCache.get(n); ok {
		return count
	}
	count := wordsIn(n.Note.Text)
	w.wordsCache.put(n, count)
	return count
}

// paletteItemsCache is the command palette's answers for one frame's
// query. The identity of the lists it searches is part of the key: the
// app replaces those slices when a setting or a plugin changes, and a
// new index is a new vault to look in.
type paletteItemsCache struct {
	query  string
	items  []paletteItem
	valid  bool
	index  *index.Index
	rev    uint64
	counts paletteCounts
}

type paletteCounts struct {
	actions, skills, commands int
}

func (c *paletteItemsCache) get(w *Workspace) ([]paletteItem, bool) {
	if !c.valid {
		return nil, false
	}
	rev := uint64(0)
	if w.Index != nil {
		rev = w.Index.Rev()
	}
	counts := paletteCounts{
		actions:  len(w.Actions),
		skills:   len(w.Skills),
		commands: len(w.PluginCommands),
	}
	if c.query == w.paletteQuery && c.index == w.Index &&
		c.rev == rev && c.counts == counts {
		return c.items, true
	}
	return nil, false
}

func (c *paletteItemsCache) put(w *Workspace, items []paletteItem) {
	c.query = w.paletteQuery
	c.items = items
	c.index = w.Index
	c.rev = 0
	if w.Index != nil {
		c.rev = w.Index.Rev()
	}
	c.counts = paletteCounts{
		actions:  len(w.Actions),
		skills:   len(w.Skills),
		commands: len(w.PluginCommands),
	}
	c.valid = true
}

// invalidate forgets the palette's answers: a list whose contents were
// changed in place, rather than replaced, asks for this.
func (c *paletteItemsCache) invalidate() { c.valid = false }

// InvalidatePalette is what the app calls when it gives the window a new
// list of actions, skills or plugin commands: the palette's answers of
// the last frame are no longer of those lists.
func (w *Workspace) InvalidatePalette() {
	w.paletteCache.invalidate()
}
