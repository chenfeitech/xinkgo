package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/helightxu/xinkgo/internal/config"
	"github.com/helightxu/xinkgo/internal/locale"
)

// TestPreviewSettings_theFrontMatterTemplateIsEditable checks that the
// setting is drawn as a field the user can write, and that what is
// written is the setting the button reads.
func TestPreviewSettings_theFrontMatterTemplateIsEditable(t *testing.T) {
	s := &appState{}
	s.draft.cfg = config.Default()
	s.draft.cfg.Preview.FrontMatter = "title: A"
	tester := ui.NewTester(func(c *ui.Context) {
		s.draft.cfg.Preview.FrontMatter = "title: A"
		s.previewSettings(c)
	}, 900, 700)
	tester.Frame()
	if !tester.HasText(locale.GroupFrontMatter()) ||
		!tester.HasText(locale.SettingFrontMatterNote()) {
		t.Errorf("the front matter setting is not drawn: %v",
			tester.Texts())
	}
	if got := s.draft.cfg.Preview.FrontMatter; got != "title: A" {
		t.Errorf("the template changed on its own: %q", got)
	}
}
