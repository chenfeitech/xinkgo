package markdown

import (
	"strings"
	"testing"
	"time"
)

// applied is what an editor does with a plan: the words between the plan's
// start and end are replaced by its text. The view draws no Apply; it
// gives the editor the fields of the plan itself.
func applied(text string, p Plan) string {
	if p.Start > len(text) || p.End > len(text) {
		return text
	}
	return text[:p.Start] + p.Text + text[p.End:]
}

// TestEveryFormatHasALabel checks that no button is shown without a name.
func TestEveryFormatHasALabel(t *testing.T) {
	for _, f := range Formats {
		if f.Label() == "" || f.Desc() == "" {
			t.Errorf("%d has no label or no description", int(f))
		}
	}
}

// TestPlan_surroundsTheSelection checks wrapping what is selected.
func TestPlan_surroundsTheSelection(t *testing.T) {
	got := applied("hello world",
		Bold.Plan("hello world", 6, 11))
	if got != "hello **world**" {
		t.Errorf("got %q, want %q", got, "hello **world**")
	}
}

// TestPlan_insertsAPairWhenNothingIsSelected checks the other half: a
// caret in the text, and no selection.
func TestPlan_insertsAPairWhenNothingIsSelected(t *testing.T) {
	p := Bold.Plan("hello", 5, 5)
	if got := applied("hello", p); got != "hello****" {
		t.Errorf("got %q, want %q", got, "hello****")
	}
	if p.Caret != 7 {
		t.Errorf("caret %d, want 7, between the marks", p.Caret)
	}
}

// TestPlan_linkAndImagePlaceholders checks the two buttons whose second
// half is a placeholder to fill in.
func TestPlan_linkAndImagePlaceholders(t *testing.T) {
	if got := applied("see",
		FormatLink.Plan("see", 0, 3)); got != "[see](url)" {
		t.Errorf("link: got %q", got)
	}
	if got := applied("alt",
		Image.Plan("alt", 0, 3)); got != "![alt](url)" {
		t.Errorf("image: got %q", got)
	}
}

// TestPlan_inlineStylesWrapTheSelection checks the three toolbar
// buttons that write inline HTML, and that a note with no selection
// gets a pair of tags with the caret between them.
func TestPlan_inlineStylesWrapTheSelection(t *testing.T) {
	for _, one := range []struct {
		f    Format
		text string
		want string
	}{
		{Highlight, "<mark>", "a <mark>words</mark> z"},
		{Underline, "<u>", "a <u>words</u> z"},
		{Subscript, "<sub>", "a <sub>words</sub> z"},
	} {
		got := applied("a words z", one.f.Plan("a words z", 2, 7))
		if got != one.want {
			t.Errorf("%d wrapped as %q, want %q", one.f, got,
				one.want)
		}
		p := one.f.Plan("a z", 2, 2)
		if got := applied("a z", p); !strings.Contains(got,
			one.text) {
			t.Errorf("%d with no selection = %q", one.f, got)
		}
		if p.Caret <= 2 || p.Caret >= len(applied("a z", p)) {
			t.Errorf("%d caret = %d, want it inside the tags",
				one.f, p.Caret)
		}
	}
}

// TestFrontMatterPlan_putsOneBlockAtTheTop checks the front matter
// button: it writes a closed pair of fences before the note, leaves the
// caret on the line to fill in, and does not put a second block in.
func TestFrontMatterPlan_putsOneBlockAtTheTop(t *testing.T) {
	text := "# a note\n"
	p := FrontMatter.Plan(text, 4, 4)
	want := "---\n\n---\n\n# a note\n"
	if got := applied(text, p); got != want {
		t.Fatalf("note = %q, want %q", got, want)
	}
	if p.Caret != len("---\n") {
		t.Errorf("caret = %d, want it on the first metadata line",
			p.Caret)
	}
	if got := applied("---\n\n---\n\n# a note\n",
		FrontMatter.Plan("---\n\n---\n\n# a note\n", 0, 0)); got !=
		"---\n\n---\n\n# a note\n" {
		t.Errorf("a second front matter was written: %q", got)
	}
	// An empty note gets the block and nothing more: the blank line
	// between the fences is where the caret waits.
	if got := applied("", FrontMatter.Plan("", 0, 0)); got !=
		"---\n\n---\n" {
		t.Errorf("empty note = %q", got)
	}
	// A note that already has metadata between its fences is left
	// alone, not just the empty block.
	withMeta := "---\ntitle: A\n---\n\n# a note\n"
	if got := applied(withMeta,
		FrontMatter.Plan(withMeta, 0, 0)); got != withMeta {
		t.Errorf("a note with front matter changed: %q", got)
	}
}

// TestFrontMatterPlan_expandsTheConfiguredTemplate checks that the
// template from the settings is written between the fences, with its
// variables expanded, and that a bad inline format still gives a
// closed block rather than half a template.
func TestFrontMatterPlan_expandsTheConfiguredTemplate(t *testing.T) {
	now := time.Date(2026, 11, 6, 15, 4, 5, 0, time.Local)
	text := "# My note\n"
	template := "title: {{title}}\ncreated: {{date}}\nat: {{time}}"
	got := applied(text, FrontMatterPlan(text, template,
		"YYYY-MM-DD", "HH:mm", "a.md", now))
	want := "---\ntitle: My note\ncreated: 2026-11-06\n" +
		"at: 15:04\n---\n\n# My note\n"
	if got != want {
		t.Fatalf("note = %q, want %q", got, want)
	}
	// A bad inline format is shown as an error by the settings; the
	// button must still write a usable front matter block.
	bad := applied(text, FrontMatterPlan(text,
		"date: {{date:Do}}", "", "", "a.md", now))
	if !strings.HasPrefix(bad, "---\n\n---\n") {
		t.Errorf("a bad template wrote %q", bad)
	}
	// A template with trailing blank lines is not given extra ones.
	trimmed := applied("", FrontMatterPlan("", "tags: []\n\n",
		"", "", "a.md", now))
	if trimmed != "---\ntags: []\n---\n" {
		t.Errorf("trailing lines = %q", trimmed)
	}
}

// TestFrontMatterPlan_titleFallsBackToFileName checks what {{title}}
// means when a note has no heading of its own: the name of its file,
// as the index names it. This is a note a user often opens before it
// has words in it at all.
func TestFrontMatterPlan_titleFallsBackToFileName(t *testing.T) {
	now := time.Date(2026, 11, 6, 15, 4, 5, 0, time.Local)
	for _, one := range []struct {
		text, file, want string
	}{
		{"# My note\n", "a.md", "My note"},
		{"## Section only\n", "a.md", "Section only"},
		{"plain words\n", "2026-12-04.md", "2026-12-04"},
		{"", "未命名.md", "未命名"},
	} {
		got := applied(one.text, FrontMatterPlan(one.text,
			"title: {{title}}", "", "", one.file, now))
		want := "---\ntitle: " + one.want + "\n---\n"
		if one.text != "" {
			want += "\n"
		}
		if !strings.HasPrefix(got, want) {
			t.Errorf("text %q file %q = %q, want %q", one.text,
				one.file, got, want)
		}
	}
}

// TestPlan_blockAtTheStartOfALine checks a line's beginning: no break is
// added when the caret is already there.
func TestPlan_blockAtTheStartOfALine(t *testing.T) {
	p := FormatHeading.Plan("# old\n", 6, 6)
	if got := applied("# old\n", p); got != "# old\n# " {
		t.Errorf("got %q", got)
	}
	if p.Caret != 8 {
		t.Errorf("caret %d, want 8", p.Caret)
	}
}

// TestPlan_blockInTheMiddleOfALine checks that a mark that means a line
// gets a line of its own.
func TestPlan_blockInTheMiddleOfALine(t *testing.T) {
	got := applied("text", Quote.Plan("text", 4, 4))
	if got != "text\n> " {
		t.Errorf("got %q, want %q", got, "text\n> ")
	}
}

// TestPlan_taskListAndRule checks the block buttons with more to them.
func TestPlan_taskListAndRule(t *testing.T) {
	if got := applied("", TaskList.Plan("", 0, 0)); got != "- [ ] " {
		t.Errorf("task: got %q", got)
	}
	if got := applied("a",
		HorizontalRule.Plan("a", 1, 1)); got != "a\n---\n" {
		t.Errorf("rule: got %q", got)
	}
}

// TestPlan_templateLeavesTheCaretBetween checks a code block: the caret
// goes where the code is to be typed, not after the closing fence.
func TestPlan_templateLeavesTheCaretBetween(t *testing.T) {
	p := CodeBlock.Plan("note", 4, 4)
	got := applied("note", p)
	if got != "note\n```\n\n```\n" {
		t.Errorf("got %q", got)
	}
	if p.Caret != len("note\n```\n") {
		t.Errorf("caret %d, want %d, between the fences", p.Caret,
			len("note\n```\n"))
	}
}

// TestPlan_tableTemplate checks the table's shape.
func TestPlan_tableTemplate(t *testing.T) {
	got := applied("", Table.Plan("", 0, 0))
	want := "| 列1 | 列2 |\n| --- | --- |\n|  |     |\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestPlan_reversedSelectionIsWrappedToo checks a selection dragged
// backwards: it wraps the same way.
func TestPlan_reversedSelectionIsWrappedToo(t *testing.T) {
	got := applied("hello world",
		Italic.Plan("hello world", 11, 6))
	if got != "hello *world*" {
		t.Errorf("got %q, want %q", got, "hello *world*")
	}
}
