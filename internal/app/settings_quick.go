package app

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/helightxu/xinkgo/internal/config"
	"github.com/helightxu/xinkgo/internal/locale"
)

// aiQuickPrompt is what a word asks, written in a field of its own the
// width of the window: what is written there is longer than a line, and
// is the whole of what the word is for.
func (s *appState) aiQuickPrompt(c *ui.Context, a *config.AiAction) {
	th := c.Theme()
	ui.Column(c).FillWidth().Gap(th.Space(1)).
		Padding(th.Space(2.5), settingsRowPad).Children(func() {
		ui.Text(c, locale.AiQuickPrompt())
		ui.Text(c, locale.AiQuickPromptNote()).
			FontSize(th.FontSize - 1).TextColor(th.TextMuted)
		ui.TextArea(c, &a.Prompt).FillWidth().
			MinHeight(th.Space(16))
	})
	ui.Box(c).FillWidth().Height(1).Background(th.Border)
}

// aiQuickModel is which model a word is asked of: the one the place to
// ask names, unless the word names one of its own, as a word that asks
// for a title may well be given to a smaller model than one that
// rewrites the whole of a note.
func (s *appState) aiQuickModel(c *ui.Context, a *config.AiAction) {
	names := []string{""}
	for i := range s.draft.cfg.Ai.Models {
		if s.draft.cfg.Ai.Models[i].Enabled {
			names = append(names, s.draft.cfg.Ai.Models[i].ID)
		}
	}
	model := ""
	if a.Model != nil {
		model = *a.Model
	}
	// A model taken out of the settings since is not one to ask: the
	// word falls back to the one the place to ask names.
	if !slices.Contains(names, model) {
		model = ""
	}
	choiceNamed(c, locale.AiQuickModel(), locale.AiQuickModelNote(),
		&model, names, quickModelName)
	if model == "" {
		a.Model = nil
		return
	}
	named := model
	a.Model = &named
}

// quickNamed is whether a word of that name is one of them.
func quickNamed(list []config.AiAction, id string) bool {
	for i := range list {
		if list[i].ID == id {
			return true
		}
	}
	return false
}

// quickTyped is a word as the user types it to run it: "/" and then the
// word itself, as it is typed into the place to ask.
func quickTyped(a config.AiAction) string {
	return "/" + strings.TrimSpace(a.Word())
}

// What each of the choices of a word is called in the language the app
// shows. They are named after what the configuration keeps, and not
// after the words of any one language.
func quickScopeName(v string) string {
	if v == config.ActionScopeWhole {
		return locale.AiQuickScopeWhole()
	}
	return locale.AiQuickScopeSelection()
}

func quickApplyName(v string) string {
	if v == config.ActionApplyInsert {
		return locale.AiQuickApplyInsert()
	}
	return locale.AiQuickApplyReplace()
}

func quickModelName(v string) string {
	if v == "" {
		return locale.AiQuickModelDefault()
	}
	return v
}
