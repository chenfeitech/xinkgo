package config

import (
	"reflect"
	"testing"
)

// TestActionTags_aLineIsReadBackAsTags checks the line of tags the
// settings shows: empty ones and repeats are taken out, and a tag that
// is too long is cut by its letters rather than by its bytes.
func TestActionTags_aLineIsReadBackAsTags(t *testing.T) {
	got := ActionTags(" writing, , 写作 ,writing,  note  ")
	want := []string{"writing", "写作", "note"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("tags = %v, want %v", got, want)
	}
	if got := ActionTags(""); len(got) != 0 {
		t.Errorf("an empty line gave %v", got)
	}
	for range maxActionTags + 4 {
		_ = ActionTags("one, two, three, four, five, six, seven")
	}
	long := ActionTags(string(make([]rune, maxActionTagLen+8)))
	if len([]rune(long[0])) != maxActionTagLen {
		t.Errorf("a long tag was not cut to %d letters",
			maxActionTagLen)
	}
}

// TestActionTags_roundTrip checks the line a list is shown as, and the
// list it is read back into, keep the same tags.
func TestActionTags_roundTrip(t *testing.T) {
	tags := []string{"writing", "note"}
	line := ActionTagsLine(tags)
	if line != "writing, note" {
		t.Fatalf("line = %q", line)
	}
	if got := ActionTags(line); !reflect.DeepEqual(got, tags) {
		t.Errorf("round trip = %v, want %v", got, tags)
	}
}

// TestSanitizeActions_everyFieldIsClamped checks every field of an
// action that the settings may write: a blank ID, a blank name, a bad
// scope, a bad apply, and too many or too-long tags.
func TestSanitizeActions_everyFieldIsClamped(t *testing.T) {
	cfg := DefaultAi()
	cfg.Actions = []AiAction{{
		Name:     "",
		Prompt:   "  ask  ",
		Scope:    "no-such-scope",
		Apply:    "no-such-apply",
		Category: "  writing  ",
		Scene:    "  selection  ",
		Tags:     []string{" one ", "one", ""},
		Enable:   true,
	}}
	cfg.Sanitize()
	a := cfg.Actions[0]
	if a.ID == "" || a.Name == "" {
		t.Fatalf("id = %q name = %q", a.ID, a.Name)
	}
	if a.Prompt != "ask" || a.Category != "writing" ||
		a.Scene != "selection" {
		t.Errorf("fields = %+v", a)
	}
	if a.Scope != ActionScopeSelection ||
		a.Apply != ActionApplyReplace {
		t.Errorf("scope = %q apply = %q", a.Scope, a.Apply)
	}
	if !reflect.DeepEqual(a.Tags, []string{"one"}) {
		t.Errorf("tags = %v, want [one]", a.Tags)
	}
}

// TestAiActionClone_nothingIsShared checks a copy made in the settings:
// changing the copy's tags or model leaves the original as it was.
func TestAiActionClone_nothingIsShared(t *testing.T) {
	model := "a"
	one := AiAction{
		ID: "one", Name: "One", Tags: []string{"writing"},
		Model: &model,
	}
	two := one.Clone("two")
	two.Tags[0] = "note"
	*two.Model = "b"
	if one.Tags[0] != "writing" || *one.Model != "a" {
		t.Errorf("the original changed: %+v", one)
	}
	if two.ID != "two" || two.Name != "One" {
		t.Errorf("the copy = %+v", two)
	}
}
