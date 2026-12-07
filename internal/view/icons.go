package view

import (
	"github.com/egoist/mygo/ui"
	xmd "github.com/helightxu/xinkgo/internal/markdown"
)

// How large an icon of the toolbar is drawn, and how high the line
// between two of its groups stands.
const (
	iconSize    float32 = 16
	iconDivider float32 = 16
)

// The pictures of the Markdown toolbar's buttons, made once as the tree's
// are. A picture, a table and a piece of code are drawn by the tree's own
// icons, which say the same thing; the shapes of the rest are Lucide's
// (ISC licence).
var (
	iconBold      = svgIcon(`<path d="M6 12h9a4 4 0 0 1 0 8H7a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1h7a4 4 0 0 1 0 8"/>`)
	iconItalic    = svgIcon(`<line x1="19" x2="10" y1="4" y2="4"/><line x1="14" x2="5" y1="20" y2="20"/><line x1="15" x2="9" y1="4" y2="20"/>`)
	iconStrike    = svgIcon(`<path d="M16 4H9a3 3 0 0 0-2.83 4"/><path d="M14 12a4 4 0 0 1 0 8H6"/><line x1="4" x2="20" y1="12" y2="12"/>`)
	iconHeading   = svgIcon(`<path d="M6 12h12"/><path d="M6 20V4"/><path d="M18 20V4"/>`)
	iconBullets   = svgIcon(`<path d="M3 5h.01"/><path d="M3 12h.01"/><path d="M3 19h.01"/><path d="M8 5h13"/><path d="M8 12h13"/><path d="M8 19h13"/>`)
	iconNumbers   = svgIcon(`<path d="M11 5h10"/><path d="M11 12h10"/><path d="M11 19h10"/><path d="M4 4h1v5"/><path d="M4 9h2"/><path d="M6.5 20H3.4c0-1 2.6-1.925 2.6-3.5a1.5 1.5 0 0 0-2.6-1.02"/>`)
	iconTasks     = svgIcon(`<path d="M13 5h8"/><path d="M13 12h8"/><path d="M13 19h8"/><path d="m3 17 2 2 4-4"/><rect x="3" y="4" width="6" height="6" rx="1"/>`)
	iconQuote     = svgIcon(`<path d="M17 5H3"/><path d="M21 12H8"/><path d="M21 19H8"/><path d="M3 12v7"/>`)
	iconCodeBlock = svgIcon(`<path d="m10 9-3 3 3 3"/><path d="m14 15 3-3-3-3"/><rect x="3" y="3" width="18" height="18" rx="2"/>`)
	iconLink      = svgIcon(`<path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/>`)
	iconRule      = svgIcon(`<path d="M5 12h14"/>`)
	// A highlighter, an underlined U and a subscript 2: the inline
	// HTML the preview, export and WeChat all read the same way.
	iconHighlight = svgIcon(`<path d="m9 11-6 6v3h9l3-3"/><path d="m22 12-4.6 4.6a2 2 0 0 1-2.8 0l-5.2-5.2a2 2 0 0 1 0-2.8L14 4"/>`)
	iconUnderline = svgIcon(`<path d="M6 4v6a6 6 0 0 0 12 0V4"/><line x1="4" x2="20" y1="20" y2="20"/>`)
	iconSubscript = svgIcon(`<path d="M4 5l6 8"/><path d="M4 13l6-8"/><path d="M16 20h4a1.5 1.5 0 0 0 0-3h-4v-3h4"/>`)
	// A page whose top band folds up: the front matter of a note.
	iconFrontMatter = svgIcon(`<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M3 9h18"/><path d="m8 6 2-2 2 2"/>`)
	// The two panes given the whole window: a frame with the pane that
	// takes it, and an arrow saying which way it grows. Their shapes are
	// Lucide's "maximize" and "minimize", turned to say which pane.
	iconZoomEditor  = svgIcon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M13 4v16"/><path d="m10 9-4 3 4 3"/>`)
	iconZoomPreview = svgIcon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M11 4v16"/><path d="m14 9 4 3-4 3"/>`)
	// The preview spread over the note, and back: the same frame with its
	// two panes, and an arrow in the preview's pane saying which way its
	// edge goes — out over the note, as far as the tree, and back into the
	// pane it came from.
	iconSpreadPreview     = svgIcon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M15 4v16"/><path d="m12 8-4 4 4 4"/>`)
	iconSpreadPreviewBack = svgIcon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M15 4v16"/><path d="m8 8 4 4-4 4"/>`)
	// The way back: a pane given the whole window gives it up again,
	// which is the same picture as Lucide's "minimize".
	iconZoomBack = svgIcon(`<path d="M4 14h6v6"/><path d="M20 10h-6V4"/><path d="M14 10l7-7"/><path d="M3 21l7-7"/>`)

	// The note stretched over the preview, and back: the same frame with
	// its two panes, and an arrow in the note's pane saying which way its
	// edge goes — out to the window's edge, over the preview, and back.
	iconWiden     = svgIcon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M15 4v16"/><path d="m8 9 4 3-4 3"/>`)
	iconWidenBack = svgIcon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M15 4v16"/><path d="m12 9-4 3 4 3"/>`)

	// A spark, as the others are: the picture of what a model is asked
	// for, which is not a talk but a favour. Lucide's "sparkles".
	iconAi = svgIcon(`<path d="M11.017 2.814a1 1 0 0 1 1.966 0l1.051 5.558a2 2 0 0 0 1.594 1.594l5.558 1.051a1 1 0 0 1 0 1.966l-5.558 1.051a2 2 0 0 0-1.594 1.594l-1.051 5.558a1 1 0 0 1-1.966 0l-1.051-5.558a2 2 0 0 0-1.594-1.594l-5.558-1.051a1 1 0 0 1 0-1.966l5.558-1.051a2 2 0 0 0 1.594-1.594z"/><path d="M20 2v4"/><path d="M22 4h-4"/><circle cx="4" cy="20" r="2"/>`)

	// The copy of a WeChat article pasted into its editor, as Lucide's
	// copy icon.
	iconCopy = svgIcon(`<rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>`)
)

// The pictures of the groups of the settings, as the list on the left
// shows them: the knobs of what the window looks like, a pen for how a
// note is written, an eye for how it is read, the spark of the model that
// is asked, a row of books for the vaults, and a note for the file the
// choices are kept in. Their shapes are Lucide's (ISC licence), as the
// toolbar's; the last two are the ones the AI's button and a note in the
// tree are drawn by.
var (
	IconSettingsBasic   = svgIcon(`<line x1="21" x2="14" y1="4" y2="4"/><line x1="10" x2="3" y1="4" y2="4"/><line x1="21" x2="12" y1="12" y2="12"/><line x1="8" x2="3" y1="12" y2="12"/><line x1="21" x2="16" y1="20" y2="20"/><line x1="12" x2="3" y1="20" y2="20"/><line x1="14" x2="14" y1="2" y2="6"/><line x1="8" x2="8" y1="10" y2="14"/><line x1="16" x2="16" y1="18" y2="22"/>`)
	IconSettingsEditor  = svgIcon(`<path d="M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z"/><path d="m15 5 4 4"/>`)
	IconSettingsPreview = svgIcon(`<path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/>`)
	IconSettingsVault   = svgIcon(`<path d="m16 6 4 14"/><path d="M12 6v14"/><path d="M8 8v12"/><path d="M4 4v16"/>`)
	IconSettingsAi      = iconAi
	IconSettingsFile    = iconFileText
	IconSettingsPlugins = svgIcon(`<path d="m7.5 4.27 9 5.15"/><path d="M21 8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16Z"/><path d="m3.3 7 8.7 5 8.7-5"/><path d="M12 22V12"/>`)
	IconSettingsCore    = svgIcon(`<path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/><circle cx="12" cy="12" r="4"/>`)
	IconPluginRibbon    = svgIcon(`<path d="M12 2v3"/><path d="M12 19v3"/><path d="M2 12h3"/><path d="M19 12h3"/><path d="M5 5l2 2"/><path d="M17 17l2 2"/><path d="M19 5l-2 2"/><path d="M7 17l-2 2"/><circle cx="12" cy="12" r="3"/>`)
	IconDailyNote       = svgIcon(`<rect x="3" y="4" width="18" height="18" rx="2"/><path d="M16 2v4"/><path d="M8 2v4"/><path d="M3 10h18"/><path d="M8 14h.01"/><path d="M12 14h.01"/><path d="M16 14h.01"/>`)
	IconTemplate        = svgIcon(`<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M3 9h18"/><path d="M9 21V9"/>`)
	IconGlobe           = svgIcon(`<circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/>`)

	// The three drawers of the rail: the lines of a note's outline, an
	// arrow pointing back at the note, and a tag. Their shapes are
	// Lucide's "list-tree", "arrow-left-right" and "tag", as the
	// toolbar's are.
	IconDrawerOutline = svgIcon(`<path d="M21 12h-8"/><path d="M21 6H11"/><path d="M21 18h-8"/><path d="M3 6v6c0 1.1.9 2 2 2h4"/><path d="M3 12v6"/>`)
	IconDrawerLinks   = svgIcon(`<path d="M8 3 4 7l4 4"/><path d="M4 7h16"/><path d="m16 21 4-4-4-4"/><path d="M20 17H4"/>`)
	IconDrawerTags    = svgIcon(`<path d="M12.586 2.586A2 2 0 0 0 11.172 2H4a2 2 0 0 0-2 2v7.172a2 2 0 0 0 .586 1.414l8.704 8.704a2.426 2.426 0 0 0 3.434 0l6.568-6.568a2.426 2.426 0 0 0 0-3.434z"/><circle cx="7.5" cy="7.5" r=".5" fill="currentColor"/>`)
)

// pluginIcon resolves an icon name a plugin put on the ribbon. Built-in
// plugins get their own picture; an unknown name falls back to the generic
// plugin mark, as third-party icons did before names were used.
func pluginIcon(name string) *ui.SVG {
	switch name {
	case "calendar-days":
		return IconDailyNote
	case "layout-template":
		return IconTemplate
	case "globe":
		return IconGlobe
	default:
		return IconPluginRibbon
	}
}

// formatIcon is the picture a button of the Markdown toolbar shows.
func formatIcon(f xmd.Format) *ui.SVG {
	switch f {
	case xmd.Bold:
		return iconBold
	case xmd.Italic:
		return iconItalic
	case xmd.Strikethrough:
		return iconStrike
	case xmd.InlineCode:
		return iconCode
	case xmd.Highlight:
		return iconHighlight
	case xmd.Underline:
		return iconUnderline
	case xmd.Subscript:
		return iconSubscript
	case xmd.FrontMatter:
		return iconFrontMatter
	case xmd.FormatHeading:
		return iconHeading
	case xmd.BulletList:
		return iconBullets
	case xmd.NumberedList:
		return iconNumbers
	case xmd.TaskList:
		return iconTasks
	case xmd.Quote:
		return iconQuote
	case xmd.CodeBlock:
		return iconCodeBlock
	case xmd.FormatLink:
		return iconLink
	case xmd.Image:
		return iconImage
	case xmd.Table:
		return iconTable
	default:
		return iconRule
	}
}
