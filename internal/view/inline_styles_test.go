package view

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/helightxu/xinkgo/internal/config"
	xmd "github.com/helightxu/xinkgo/internal/markdown"
)

// styledNote is what a press of the three new buttons writes, and what
// the front matter of a note looks like when it is folded.
const styledNote = "a <mark>lit</mark> b <u>under</u> c <sub>low</sub>"

// TestMarkdownOptions_frontmatterIsEnabled checks the preview opts in
// the preview, not in the abstract: a note with front matter is given
// the extension that turns it into a collapsible block.
func TestMarkdownOptions_frontmatterIsEnabled(t *testing.T) {
	w := NewWorkspace(config.Default())
	tester := ui.NewTester(func(c *ui.Context) {
		opts := w.markdownOptions(c, "a.md")
		if opts.Extensions&parser.ExtFrontmatter == 0 {
			t.Error("front matter is not enabled")
		}
		markdown.View(c, "---\ntitle: A\n---\n# A\n", opts)
	}, 800, 400)
	tester.Frame()
	if !tester.HasText("Front matter") {
		t.Errorf("no front matter block: %v", tester.Texts())
	}
}

// TestFrontMatterButton_writesWhatThePreviewFolds checks the whole loop:
// what the button inserts is the exact source the parser reads as a
// front matter block, and the HTML chains leave the metadata out.
func TestFrontMatterButton_writesWhatThePreviewFolds(t *testing.T) {
	text := "# a note\n"
	p := xmd.FrontMatterPlan(text, "", "", "", "a.md", time.Time{})
	src := text[:p.Start] + p.Text + text[p.End:]
	var o markdown.Options
	o.EnableFrontmatter()
	d := parser.New(o.Extensions)
	d.Set(src)
	if d.Block(1).Kind != parser.Frontmatter {
		t.Fatalf("%q was not read as front matter", src)
	}
	if html := d.HTML(); strings.Contains(html, "---") {
		t.Errorf("the fences leaked into the article: %q", html)
	}
	w := NewWorkspace(config.Default())
	tester := ui.NewTester(func(c *ui.Context) {
		markdown.View(c, src, w.markdownOptions(c, "a.md"))
	}, 800, 300)
	tester.Frame()
	if !tester.HasText("Front matter") || !tester.HasText("a note") {
		t.Errorf("the preview lost the block or the note: %v",
			tester.Texts())
	}
}

// TestFrontMatterButton_usesTheConfiguredTemplate checks that a press
// reads the template from the window's settings, not a hardcoded block,
// and that a non-Markdown file keeps its own toolbar.
func TestFrontMatterButton_usesTheConfiguredTemplate(t *testing.T) {
	_, a, _ := vaultWithNotes(t)
	w := NewWorkspace(config.Default())
	w.Config.Preview.FrontMatter = "title: {{title}}\n" +
		"created: {{date}}"
	n, err := w.Tabs.Open(a)
	if err != nil {
		t.Fatal(err)
	}
	n.Editor.Buffer.Set("# My note\n")
	w.Layout.Left, w.Layout.Right = 0, 0
	tester := ui.NewTester(w.View, 1100, 400)
	tester.Frame()
	if err := tester.Click(xmd.FrontMatter.Label()); err != nil {
		t.Fatalf("the front matter button could not be pressed: %v", err)
	}
	got := n.Editor.Buffer.String()
	if !strings.HasPrefix(got, "---\ntitle: My note\ncreated: ") ||
		!strings.Contains(got, "\n---\n\n# My note\n") {
		t.Errorf("the template was not used: %q", got)
	}
	// A note with no heading in its text still gets the name of the
	// file, as the app calls it everywhere else.
	n.Editor.Buffer.Set("plain words\n")
	tester.Frame()
	if err := tester.Click(xmd.FrontMatter.Label()); err != nil {
		t.Fatalf("the front matter button could not be pressed: %v", err)
	}
	if got := n.Editor.Buffer.String(); !strings.Contains(got,
		"title: a") {
		t.Errorf("the file name was not used for {{title}}: %q", got)
	}

	// A text file that is not a note keeps its own tool bar, so the
	// button is not offered at all.
	data, _, _ := textWindow(t, "app.js", []byte("const x = 1;\n"),
		config.DefaultMaxTextFileBytes)
	data.Layout.Left, data.Layout.Right = 0, 0
	other := ui.NewTester(data.View, 1100, 400)
	other.Frame()
	if other.HasText(xmd.FrontMatter.Desc()) {
		t.Error("the front matter button was offered for a source file")
	}
}

// TestPreview_inlineStylesAreNotShownAsTags checks the three links of
// the styled note at once: the native preview, the HTML export and the
// WeChat article must not show the tags as words.
func TestPreview_inlineStylesAreNotShownAsTags(t *testing.T) {
	w := NewWorkspace(config.Default())
	tester := ui.NewTester(func(c *ui.Context) {
		markdown.View(c, styledNote,
			w.markdownOptions(c, "a.md"))
	}, 800, 300)
	tester.Frame()
	for _, tag := range []string{"<mark>", "<u>", "<sub>", "style="} {
		if tester.HasText(tag) {
			t.Errorf("the preview shows %q as words: %v", tag,
				tester.Texts())
		}
	}
	if !tester.HasText("lit") || !tester.HasText("under") ||
		!tester.HasText("low") {
		t.Errorf("the words of the note are gone: %v", tester.Texts())
	}
	// The same tags are what the HTML chains read, so the parser must
	// pass them through rather than escaping them into text.
	html := parser.Parse(styledNote).HTML()
	for _, tag := range []string{"<mark>", "<u>", "<sub>"} {
		if !strings.Contains(html, tag) {
			t.Errorf("HTML() lost %q: %s", tag, html)
		}
	}
}

// TestToolbar_inlineStyleButtonsWriteTheirTags checks a press of each
// picture: what the selected words become in the editor.
func TestToolbar_inlineStyleButtonsWriteTheirTags(t *testing.T) {
	for _, one := range []struct {
		f    xmd.Format
		want string
	}{
		{xmd.Highlight, "a <mark>words</mark> z"},
		{xmd.Underline, "a <u>words</u> z"},
		{xmd.Subscript, "a <sub>words</sub> z"},
	} {
		_, a, _ := vaultWithNotes(t)
		w := NewWorkspace(config.Default())
		n, err := w.Tabs.Open(a)
		if err != nil {
			t.Fatal(err)
		}
		n.Editor.Buffer.Set("a words z")
		n.Editor.Select(2, 7)
		w.Layout.Left, w.Layout.Right = 0, 0
		tester := ui.NewTester(w.View, 1100, 400)
		tester.Frame()
		if err := tester.Click(one.f.Label()); err != nil {
			t.Fatalf("%d could not be pressed: %v (texts %v)",
				one.f, err, tester.Texts())
		}
		if got := n.Editor.Buffer.String(); got != one.want {
			t.Errorf("%d wrote %q, want %q", one.f, got, one.want)
		}
	}
}

// TestToolbar_frontMatterButtonPutsOneBlockAtTheTop checks the press of
// the new button in a real editor: the fences are written above the
// note, not at the caret, and a second press leaves the note alone.
func TestToolbar_frontMatterButtonPutsOneBlockAtTheTop(t *testing.T) {
	_, a, _ := vaultWithNotes(t)
	w := NewWorkspace(config.Default())
	n, err := w.Tabs.Open(a)
	if err != nil {
		t.Fatal(err)
	}
	n.Editor.Buffer.Set("# a note\n")
	n.Editor.Select(2, 2)
	w.Layout.Left, w.Layout.Right = 0, 0
	tester := ui.NewTester(w.View, 1100, 400)
	tester.Frame()
	if err := tester.Click(xmd.FrontMatter.Label()); err != nil {
		t.Fatalf("the front matter button could not be pressed: %v "+
			"(texts %v)", err, tester.Texts())
	}
	want := "---\n\n---\n\n# a note\n"
	if got := n.Editor.Buffer.String(); got != want {
		t.Fatalf("note = %q, want %q", got, want)
	}
	tester.Frame()
	if err := tester.Click(xmd.FrontMatter.Label()); err != nil {
		t.Fatalf("the front matter button disappeared: %v", err)
	}
	if got := n.Editor.Buffer.String(); got != want {
		t.Fatalf("a second press wrote %q", got)
	}
}
