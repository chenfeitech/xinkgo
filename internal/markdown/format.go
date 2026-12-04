// Package markdown is what the app knows about Markdown beyond drawing
// it: the edits its toolbar makes to a note, and later the facts it takes
// out of one.
package markdown

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/helightxu/xinkgo/internal/locale"
	"github.com/helightxu/xinkgo/internal/templating"
)

// Format is one button of the Markdown toolbar.
type Format int

// The buttons, in the order they are shown. Two of them are named for
// what they write, which is also what a note holds — a heading, a link —
// so the Format in front of their names keeps the two apart.
const (
	Bold Format = iota
	Italic
	Strikethrough
	InlineCode
	Highlight
	Underline
	Subscript
	FormatHeading
	BulletList
	NumberedList
	TaskList
	Quote
	CodeBlock
	FormatLink
	Image
	Table
	HorizontalRule
	FrontMatter
)

// Groups are the buttons as they stand in the toolbar: what goes around
// what is selected, what a line begins with, and what is put in whole.
var Groups = [][]Format{
	{Bold, Italic, Strikethrough, InlineCode, Highlight, Underline,
		Subscript},
	{FormatHeading, BulletList, NumberedList, TaskList, Quote, CodeBlock},
	{FormatLink, Image, Table, HorizontalRule, FrontMatter},
}

// Formats are the buttons, in the order they are shown.
var Formats = everyFormat()

// everyFormat is every button of every group, in the order they are
// shown.
func everyFormat() []Format {
	var all []Format
	for _, group := range Groups {
		all = append(all, group...)
	}
	return all
}

// Label is what the button says.
func (f Format) Label() string {
	switch f {
	case Bold:
		return locale.FormatBold()
	case Italic:
		return locale.FormatItalic()
	case Strikethrough:
		return locale.FormatStrikethrough()
	case InlineCode:
		return locale.FormatInlineCode()
	case Highlight:
		return locale.FormatHighlight()
	case Underline:
		return locale.FormatUnderline()
	case Subscript:
		return locale.FormatSubscript()
	case FormatHeading:
		return locale.FormatHeading()
	case BulletList:
		return locale.FormatBulletList()
	case NumberedList:
		return locale.FormatNumberedList()
	case TaskList:
		return locale.FormatTaskList()
	case Quote:
		return locale.FormatQuote()
	case CodeBlock:
		return locale.FormatCodeBlock()
	case FormatLink:
		return locale.FormatLink()
	case Image:
		return locale.FormatImage()
	case Table:
		return locale.FormatTable()
	case FrontMatter:
		return locale.FormatFrontMatter()
	default:
		return locale.FormatRule()
	}
}

// Desc is what the button means, for the tooltip.
func (f Format) Desc() string {
	switch f {
	case Bold:
		return locale.FormatBoldDesc()
	case Italic:
		return locale.FormatItalicDesc()
	case Strikethrough:
		return locale.FormatStrikethroughDesc()
	case InlineCode:
		return locale.FormatInlineCodeDesc()
	case Highlight:
		return locale.FormatHighlightDesc()
	case Underline:
		return locale.FormatUnderlineDesc()
	case Subscript:
		return locale.FormatSubscriptDesc()
	case FormatHeading:
		return locale.FormatHeadingDesc()
	case BulletList:
		return locale.FormatBulletListDesc()
	case NumberedList:
		return locale.FormatNumberedListDesc()
	case TaskList:
		return locale.FormatTaskListDesc()
	case Quote:
		return locale.FormatQuoteDesc()
	case CodeBlock:
		return locale.FormatCodeBlockDesc()
	case FormatLink:
		return locale.FormatLinkDesc()
	case Image:
		return locale.FormatImageDesc()
	case Table:
		return locale.FormatTableDesc()
	case FrontMatter:
		return locale.FormatFrontMatterDesc()
	default:
		return locale.FormatRuleDesc()
	}
}

// How a button writes: surround wraps what is selected, block writes a
// line's beginning, template writes two parts with the caret between
// them, as a code block does.
const (
	surround = iota
	block
	template
)

// syntax is what the button writes, and how.
func (f Format) syntax() (before, after string, kind int) {
	switch f {
	case Bold:
		return "**", "**", surround
	case Italic:
		return "*", "*", surround
	case Strikethrough:
		return "~~", "~~", surround
	case InlineCode:
		return "`", "`", surround
	case Highlight:
		return "<mark>", "</mark>", surround
	case Underline:
		return "<u>", "</u>", surround
	case Subscript:
		return "<sub>", "</sub>", surround
	case FormatLink:
		return "[", "](url)", surround
	case Image:
		return "![", "](url)", surround
	case FormatHeading:
		return "# ", "", block
	case BulletList:
		return "- ", "", block
	case NumberedList:
		return "1. ", "", block
	case TaskList:
		return "- [ ] ", "", block
	case Quote:
		return "> ", "", block
	case HorizontalRule:
		return "---\n", "", block
	case CodeBlock:
		return "```\n", "\n```\n", template
	default:
		return "| 列1 | 列2 |\n| --- | --- |\n| ", " |     |\n", template
	}
}

// Plan is what a button does: replace the text between Start and End with
// Text, and leave the caret at Caret. Offsets are bytes into the note.
type Plan struct {
	Start int
	End   int
	Text  string
	Caret int
}

// FrontMatterPlan is the front matter a note is given when the button is
// pressed. Its metadata comes from the preview settings: only a Markdown
// note has a front matter block, and the other kinds of file keep their
// own toolbar. A template may name {{title}}, {{date}}, {{time}} and the
// inline formats, as the Daily notes templates do. It belongs at the
// very top of the source: a block anywhere else is not front matter,
// and one already at the top must not be written twice.
func FrontMatterPlan(text, template, dateFormat, timeFormat string,
	fileName string, now time.Time) Plan {
	const fence = "---\n"
	if strings.HasPrefix(text, fence+"\n"+fence) ||
		strings.HasPrefix(text, "+++\n\n+++") ||
		strings.HasPrefix(text, "---\n") &&
			strings.Contains(text, "\n---\n") {
		return Plan{}
	}
	metadata, err := templating.Expand(template, templating.Vars{
		Title:      noteTitle(text, fileName),
		Now:        now,
		DateFormat: dateFormat,
		TimeFormat: timeFormat,
	})
	if err != nil {
		// A bad inline format must not write half a template: the
		// closed empty block is always a usable front matter.
		metadata = ""
	}
	metadata = strings.TrimRight(metadata, "\n")
	caret := len(fence)
	inserted := fence + "\n" + fence
	if metadata != "" {
		inserted = fence + metadata + "\n" + fence
		caret += len(metadata) + 1
	}
	if text != "" {
		inserted += "\n"
	}
	return Plan{Start: 0, End: 0, Text: inserted,
		Caret: caret}
}

// noteTitle is how a note is named, as the index names it: its first
// heading of the first level, else its first heading, else the name of
// its file. A note whose title is only implied by its filename must
// still give {{title}} something to stand for.
func noteTitle(text, fileName string) string {
	facts := ParseFacts(text)
	for _, h := range facts.Headings {
		if h.Level == 1 {
			return h.Text
		}
	}
	if len(facts.Headings) > 0 {
		return facts.Headings[0].Text
	}
	base := filepath.Base(fileName)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// Plan is what the button does to a note with the text between selStart
// and selEnd selected: the same plan whether text is selected or only a
// caret stands in it, which is what makes one button serve both.
func (f Format) Plan(text string, selStart, selEnd int) Plan {
	if f == FrontMatter {
		return FrontMatterPlan(text, "", "", "", "", time.Time{})
	}
	before, after, kind := f.syntax()
	if selStart > selEnd {
		selStart, selEnd = selEnd, selStart
	}
	if selStart < 0 {
		selStart = 0
	}
	if selEnd > len(text) {
		selEnd = len(text)
	}
	switch kind {
	case surround:
		if selStart == selEnd {
			// Nothing selected: a pair of marks with the caret in it.
			return Plan{
				Start: selStart, End: selStart,
				Text:  before + after,
				Caret: selStart + len(before),
			}
		}
		inner := text[selStart:selEnd]
		inserted := before + inner + after
		return Plan{
			Start: selStart, End: selEnd,
			Text:  inserted,
			Caret: selStart + len(inserted),
		}
	case block:
		// A line's beginning: a note written in the middle of a line
		// gets a break before it, so that the mark means what it says.
		lead := lineBreakBefore(text, selStart)
		inserted := lead + before
		return Plan{
			Start: selStart, End: selStart,
			Text:  inserted,
			Caret: selStart + len(inserted),
		}
	default:
		lead := lineBreakBefore(text, selStart)
		inserted := lead + before + after
		return Plan{
			Start: selStart, End: selStart,
			Text:  inserted,
			Caret: selStart + len(lead) + len(before),
		}
	}
}

// lineBreakBefore is "\n" when a caret before start is in the middle of a
// line, and "" when it already stands at a line's beginning.
func lineBreakBefore(text string, start int) string {
	if start <= 0 || start > len(text) {
		return ""
	}
	if strings.HasSuffix(text[:start], "\n") {
		return ""
	}
	return "\n"
}
