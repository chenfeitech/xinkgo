package app

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/helightxu/xinkgo/internal/config"
	"github.com/helightxu/xinkgo/internal/locale"
)

// presetPromptsUI is what the preset prompts keep between two frames:
// which row stands open, and the one to take away after the rows are
// drawn. None of it is a setting.
type presetPromptsUI struct {
	open  string
	drop  string
	clone string
	// tags is the line of tags a row holds while it is being written;
	// the list of tags is not changed one letter at a time, but when
	// the writing is done and the line is read back.
	tags    map[string]string
	tagsSet map[string]bool
}

// aiPresetPrompts is the one library of preset prompts: the built-in
// ones the app ships with, and the ones the user wrote, all in one list
// whose every field may be changed here. The quick strip, the command
// palette and the configuration file all read this same list.
func (s *appState) aiPresetPrompts(c *ui.Context) {
	th := c.Theme()
	st := &s.draft.presetPrompts
	group(c, locale.AiPresetGroup(), func() {
		ui.Text(c, locale.AiPresetGroupNote()).
			FontSize(th.FontSize - 1).TextColor(th.TextMuted)
		list := s.draft.cfg.Ai.Actions
		ui.Text(c, presetPromptCount(list)).
			FontSize(th.FontSize - 1).TextColor(th.TextMuted)
		if len(list) == 0 {
			ui.Text(c, locale.AiPresetNone()).
				FontSize(th.FontSize - 1).
				TextColor(th.TextMuted)
		}
		for i := range list {
			s.aiPresetPrompt(c, i, i == 0, i == len(list)-1)
		}
		ui.Row(c).Gap(th.Space(2)).Children(func() {
			if ui.Button(c.Key("preset-add"),
				locale.AiPresetAdd()).Clicked() {
				s.draft.cfg.Ai.Actions = append(
					s.draft.cfg.Ai.Actions,
					s.draft.newPresetPrompt())
			}
			if ui.Button(c.Key("preset-builtins"),
				locale.AiPresetBuiltins()).Clicked() {
				s.draft.putBuiltinPresetPrompts()
			}
		})
	})
	// Forgetting, copying and moving are done after the rows are
	// drawn: a row must not be taken out, copied or moved from under
	// the one that follows it.
	if st.drop != "" {
		s.draft.forgetPresetPrompt(st.drop)
		st.drop = ""
	}
	if st.clone != "" {
		s.draft.clonePresetPrompt(st.clone)
		st.clone = ""
	}
	if s.draft.quickMoveID != "" {
		s.draft.movePresetPrompt(s.draft.quickMoveID,
			s.draft.quickMoveBy)
		s.draft.quickMoveID = ""
		s.draft.quickMoveBy = 0
	}
}

// aiPresetPrompt is one preset: its name, whether it is on, the word it
// is run by, and, when the row is open, what it asks of the model.
func (s *appState) aiPresetPrompt(c *ui.Context, at int, first,
	last bool) {
	th := c.Theme()
	a := &s.draft.cfg.Ai.Actions[at]
	st := &s.draft.presetPrompts
	open := st.open == a.ID
	aiRow(c, func() {
		ui.Row(c).FillWidth().Gap(th.Space(3)).AlignItems(ui.Center).
			Children(func() {
				ui.Checkbox(c, &a.Enable,
					locale.AiPresetEnabled())
				ui.Text(c, a.Name).Bold()
				if a.Pinned {
					ui.Badge(c, locale.AiQuickPinnedBadge()).
						FontSize(11)
				}
				ui.Text(c, quickTyped(*a)).TextColor(
					th.TextMuted).FontSize(11).Grow(1)
				if len(a.Tags) > 0 {
					for _, tag := range a.Tags {
						ui.Badge(c, tag).FontSize(11)
					}
				}
				if ui.Button(c.Key("preset-up#"+a.ID),
					locale.AiModelEarlier()).Label(
					locale.AiModelEarlierLabel()).Disabled(
					first).Clicked() {
					s.draft.quickMoveID = a.ID
					s.draft.quickMoveBy = -1
				}
				if ui.Button(c.Key("preset-down#"+a.ID),
					locale.AiModelLater()).Label(
					locale.AiModelLaterLabel()).Disabled(
					last).Clicked() {
					s.draft.quickMoveID = a.ID
					s.draft.quickMoveBy = 1
				}
				label := locale.AiQuickOpen()
				if open {
					label = locale.AiQuickShut()
				}
				if ui.Button(c.Key("preset-open#"+a.ID),
					label).Clicked() {
					if open {
						st.open = ""
					} else {
						st.open = a.ID
					}
				}
				if ui.Button(c.Key("preset-clone#"+a.ID),
					locale.AiPresetClone()).Label(
					locale.AiPresetCloneNote()).Clicked() {
					st.clone = a.ID
				}
				if ui.Button(c.Key("preset-drop#"+a.ID),
					locale.AiQuickForget()).Clicked() {
					st.drop = a.ID
				}
			})
		if !open {
			return
		}
		ui.Column(c).FillWidth().Children(func() {
			text(c, locale.AiPresetID(),
				locale.AiPresetIDNote(), &a.ID, a.ID)
			text(c, locale.AiQuickWord(),
				locale.AiQuickWordNote(), &a.Name, "")
			text(c, locale.AiQuickTyped(),
				locale.AiQuickTypedNote(), &a.Trigger,
				a.Word())
			s.aiQuickPrompt(c, a)
			toggle(c, locale.AiQuickPinned(),
				locale.AiQuickPinnedNote(), &a.Pinned)
			s.aiPresetTags(c, a)
			text(c, locale.AiQuickCategory(),
				locale.AiQuickCategoryNote(),
				&a.Category, "Writing")
			text(c, locale.AiQuickScene(),
				locale.AiQuickSceneNote(), &a.Scene,
				"Selection")
			choiceNamed(c, locale.AiQuickScope(),
				locale.AiQuickScopeNote(), &a.Scope,
				[]string{
					config.ActionScopeSelection,
					config.ActionScopeWhole,
				}, quickScopeName)
			choiceNamed(c, locale.AiQuickApply(),
				locale.AiQuickApplyNote(), &a.Apply,
				[]string{
					config.ActionApplyReplace,
					config.ActionApplyInsert,
				}, quickApplyName)
			s.aiQuickModel(c, a)
		})
	})
}

// aiPresetTags is the tags of a preset, written as one line separated
// by commas. What is typed is taken into the list when the writing is
// done, so a half-written tag does not keep changing the configuration.
func (s *appState) aiPresetTags(c *ui.Context, a *config.AiAction) {
	st := &s.draft.presetPrompts
	if st.tags == nil {
		st.tags = map[string]string{}
		st.tagsSet = map[string]bool{}
	}
	key := a.ID
	// A row renamed since it was last drawn is a new row: take its
	// tags from the action, not from the old row's draft.
	if !st.tagsSet[key] {
		st.tags[key] = config.ActionTagsLine(a.Tags)
		st.tagsSet[key] = true
	}
	line := st.tags[key]
	field(c, locale.AiPresetTags(),
		locale.AiPresetTagsNote(), func() {
			if ui.TextInput(c, &line).Placeholder(
				locale.AiPresetTagsPlaceholder()).Submitted() {
				a.Tags = config.ActionTags(line)
				line = config.ActionTagsLine(a.Tags)
			}
		})
	// What was typed is kept for the next frame, but the action's tags
	// change only when the writing is done and Enter was pressed.
	st.tags[key] = line
}

// newPresetPrompt is a preset of the user's own: turned on, doing to
// the chosen lines what any preset does, with nothing written in it
// yet.
func (st *settings) newPresetPrompt() config.AiAction {
	for n := 1; ; n++ {
		id := "preset-" + strconv.Itoa(n)
		if !quickNamed(st.cfg.Ai.Actions, id) {
			return config.AiAction{
				ID:     id,
				Scope:  config.ActionScopeSelection,
				Apply:  config.ActionApplyReplace,
				Enable: true,
			}
		}
	}
}

// putBuiltinPresetPrompts puts the presets the app ships with back
// among the user's own, the ones that are not there already: what the
// user wrote is theirs, and is not taken away to make room for them.
func (st *settings) putBuiltinPresetPrompts() {
	for _, one := range config.DefaultActions() {
		if quickNamed(st.cfg.Ai.Actions, one.ID) {
			continue
		}
		st.cfg.Ai.Actions = append(st.cfg.Ai.Actions, one)
	}
}

// forgetPresetPrompt takes a preset out of the settings for good.
func (st *settings) forgetPresetPrompt(id string) {
	kept := make([]config.AiAction, 0,
		len(st.cfg.Ai.Actions))
	for i := range st.cfg.Ai.Actions {
		if st.cfg.Ai.Actions[i].ID != id {
			kept = append(kept, st.cfg.Ai.Actions[i])
		}
	}
	st.cfg.Ai.Actions = kept
	if st.presetPrompts.open == id {
		st.presetPrompts.open = ""
	}
	delete(st.presetPrompts.tags, id)
	delete(st.presetPrompts.tagsSet, id)
}

// clonePresetPrompt makes a preset into two: the copy is the same
// preset under a name of its own, and stands next to the one it was
// taken of.
func (st *settings) clonePresetPrompt(id string) {
	list := st.cfg.Ai.Actions
	at := -1
	for i := range list {
		if list[i].ID == id {
			at = i
			break
		}
	}
	if at < 0 {
		return
	}
	name := id + "-copy"
	for n := 2; quickNamed(list, name); n++ {
		name = id + "-copy" + strconv.Itoa(n)
	}
	out := make([]config.AiAction, 0, len(list)+1)
	out = append(out, list[:at+1]...)
	out = append(out, list[at].Clone(name))
	out = append(out, list[at+1:]...)
	st.cfg.Ai.Actions = out
}

// movePresetPrompt moves a word earlier or later among them, by one
// place: the order is the order the picker offers them in.
func (st *settings) movePresetPrompt(id string, by int) {
	list := st.cfg.Ai.Actions
	for i := range list {
		if list[i].ID != id {
			continue
		}
		to := i + by
		if to < 0 || to >= len(list) {
			return
		}
		list[i], list[to] = list[to], list[i]
		return
	}
}

// presetPromptCount is how many presets are on and how many there are,
// as a short line above the list.
func presetPromptCount(list []config.AiAction) string {
	on := 0
	for _, one := range list {
		if one.Enable && strings.TrimSpace(one.Prompt) != "" {
			on++
		}
	}
	return locale.AiPresetCount(strconv.Itoa(on),
		strconv.Itoa(len(list)))
}
