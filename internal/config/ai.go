package config

import (
	"strconv"
	"strings"
	"unicode"
)

// Model kinds, and where a model's key comes from.
const (
	ModelOllama           = "ollama"
	ModelOpenAICompatible = "open_ai_compatible"
	// Where a model came from: one the machine was asked for and gave
	// back, or one the user wrote in by hand.
	ModelSourceOllama      = "ollama"
	ModelSourceCustom      = "custom"
	KeyKeychain            = "keychain"
	KeyEnv                 = "env"
	KeyPlain               = "plain"
	OutputAuto             = "auto"
	OutputZh               = "zh"
	OutputEn               = "en"
	ActionScopeSelection   = "selection"
	ActionScopeWhole       = "whole"
	ActionApplyReplace     = "replace"
	ActionApplyInsert      = "insert"
	maxActions             = 32
	maxActionNameLen       = 32
	maxActionPromptLen     = 2000
	maxTriggerLen          = 24
	maxActionTags          = 12
	maxActionTagLen        = 24
	maxActionCategoryLen   = 32
	maxActionSceneLen      = 32
	actionPolish           = "polish"
	actionCondense         = "condense"
	actionTranslate        = "translate"
	actionRetitle          = "retitle"
	actionSummarize        = "summarize"
	actionTag              = "tag"
	defaultNumCtx          = 8192
	defaultKeepAlive       = "5m"
	defaultNumPredict      = 8192
	defaultTemperature     = 0.7
	defaultOllamaBaseURL   = "http://localhost:11434"
	defaultOllamaKeepAlive = "5m"
)

// The four kinds of request a model may be chosen for. They name the
// fields of AiRouteConfig, so a route is one stable string everywhere.
const (
	RouteKindChat   = "chat"
	RouteKindAction = "action"
	RouteKindSkill  = "skill"
	RouteKindAgent  = "agent"
)

// The two file-access levels. The AI's tools are always read-only; this
// decides whether an answer may also be appended to a note at all.
const (
	PermissionRead   = "read"
	PermissionAppend = "append"
)

// ResolveModel is the one place that decides which model a request goes
// to. An action that names its own model wins; then the route for this
// kind of request; then a model picked by hand in the AI bar; then the
// default and the fallback; and finally the first enabled model.
//
// Only enabled models are returned, so a stale route or a model the user
// turned off never reaches ai.Ask. A fallback that cannot answer is asked
// by ai.Ask itself; this only picks the primary.
func (c AiConfig) ResolveModel(
	kind string, action *AiAction, picked string,
) string {
	candidates := []string{}
	if action != nil && action.Model != nil {
		candidates = append(candidates, strings.TrimSpace(*action.Model))
	}
	candidates = append(candidates, routeOf(c.Route, kind))
	candidates = append(candidates, picked, c.DefaultModel,
		c.FallbackModel)
	for _, id := range candidates {
		if id == "" {
			continue
		}
		for _, m := range c.Models {
			if m.ID == id && m.Enabled {
				return id
			}
		}
	}
	for _, m := range c.Models {
		if m.Enabled {
			return m.ID
		}
	}
	return ""
}

// routeOf is the model a route names, or "" when it names none.
func routeOf(r AiRouteConfig, kind string) string {
	var chosen *string
	switch kind {
	case RouteKindChat:
		chosen = r.Chat
	case RouteKindAction:
		chosen = r.Action
	case RouteKindSkill:
		chosen = r.Skill
	case RouteKindAgent:
		chosen = r.Agent
	}
	if chosen == nil {
		return ""
	}
	return strings.TrimSpace(*chosen)
}

// AiConfig is everything the AI features use.
type AiConfig struct {
	Enabled      bool         `json:"enabled"`
	DefaultModel string       `json:"default_model"`
	Models       []ModelEntry `json:"models"`
	// Providers are the services the models come from. Models stays the
	// flat list of callable models every reader already uses; a provider
	// is the shared address and key that a group of them was fetched
	// from, so one connection can add many models at once.
	Providers       []AiProvider `json:"providers,omitempty"`
	Ollama          OllamaConfig `json:"ollama"`
	TimeoutSecs     uint64       `json:"timeout_secs"`
	MaxContextChars uint64       `json:"max_context_chars"`
	MaxSteps        uint64       `json:"max_steps"`
	Agentic         bool         `json:"agentic"`
	MaxToolChars    uint64       `json:"max_tool_chars"`
	OutputLanguage  string       `json:"output_language"`
	AutoApply       bool         `json:"auto_apply"`
	// Permission is what an answer may do to a note besides being
	// copied. "read" keeps the AI read-only; "append" allows the reply
	// actions to add words to a note. A revision of a note still goes
	// through the diff review at either level.
	Permission           string        `json:"permission"`
	SkillsEnabled        bool          `json:"skills_enabled"`
	DisabledSkills       []string      `json:"disabled_skills"`
	MemoryEnabled        bool          `json:"memory_enabled"`
	Actions              []AiAction    `json:"actions"`
	Route                AiRouteConfig `json:"route"`
	FallbackModel        string        `json:"fallback_model"`
	Retry                AiRetryConfig `json:"retry"`
	FirstByteTimeoutSecs uint64        `json:"first_byte_timeout_secs"`
}

// AiProvider is one model service: the address and key shared by the
// models fetched from it. It holds no models of its own; those stay in
// AiConfig.Models and name this provider by ID.
type AiProvider struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	BaseURL      string `json:"base_url"`
	ApiKeySource string `json:"api_key_source"`
	PlainKey     string `json:"plain_key,omitempty"`
	KeyRef       string `json:"key_ref,omitempty"`
	// ShowInPicker is whether this source appears in the model picker.
	// Its models may still be enabled when it is off.
	ShowInPicker bool   `json:"show_in_picker"`
	FetchedAt    uint64 `json:"fetched_at,omitempty"`
}

// OllamaConfig is the local Ollama server.
type OllamaConfig struct {
	BaseURL   string `json:"base_url"`
	KeepAlive string `json:"keep_alive"`
	NumCtx    uint32 `json:"num_ctx"`
}

// AiRetryConfig is what a failed request does next.
type AiRetryConfig struct {
	MaxAttempts uint8  `json:"max_attempts"`
	BackoffMs   uint64 `json:"backoff_ms"`
}

// AiRouteConfig sends each kind of request to a model of its own, when set.
type AiRouteConfig struct {
	Chat   *string `json:"chat"`
	Action *string `json:"action"`
	Skill  *string `json:"skill"`
	Agent  *string `json:"agent"`
}

// ModelEntry is one model the user can pick.
type ModelEntry struct {
	ID string `json:"id"`
	// ProviderID names the service this model came from, empty for the
	// local Ollama models and for entries written in by hand before
	// providers existed.
	ProviderID string `json:"provider_id,omitempty"`
	// Source is where it came from: ModelSourceOllama for one found on
	// the machine by asking the local Ollama what it holds, and
	// ModelSourceCustom for one the user wrote in by hand. The two are
	// kept apart in the settings window: the first is asked for, the
	// second is filled in.
	Source       string `json:"source"`
	Kind         string `json:"kind"`
	Label        string `json:"label"`
	BaseURL      string `json:"base_url"`
	ApiKeySource string `json:"api_key_source"`
	PlainKey     string `json:"plain_key"`

	// KeyRef is the name the key is kept under in the keyring of the
	// system, when it is kept there and not written here: a name made
	// up for it, so that a model called by a new name keeps the key
	// it had.
	KeyRef             string        `json:"key_ref,omitempty"`
	Params             AiModelParams `json:"params"`
	ContextLimit       *uint32       `json:"context_limit"`
	Capabilities       []string      `json:"capabilities"`
	CapabilitiesPinned bool          `json:"capabilities_pinned"`
	ToolsEnabled       bool          `json:"tools_enabled"`
	Enabled            bool          `json:"enabled"`
	LastCheckedMs      uint64        `json:"last_checked_ms"`
}

// FromOllama is whether it was found on the machine by asking the local
// Ollama what it holds, rather than written in by hand: the two are kept
// apart in the settings window, and only the first is asked for.
func (m ModelEntry) FromOllama() bool {
	return m.Source == ModelSourceOllama
}

// Clone is the same model under another name.
//
// Nothing in the copy is shared with the one it was taken of: a copy is
// made to be changed afterwards, and a copy whose capabilities or
// context are the original's is one that changes the original as well.
//
// A name that only echoed what the model is known by follows it, so that
// the copy is not shown under the name of the one it came from.
func (m ModelEntry) Clone(id string) ModelEntry {
	out := m
	out.ID = id
	if out.Label == m.ID {
		out.Label = id
	}
	if m.Capabilities != nil {
		out.Capabilities = append([]string(nil), m.Capabilities...)
	}
	if m.ContextLimit != nil {
		limit := *m.ContextLimit
		out.ContextLimit = &limit
	}
	if m.Params.NumCtx != nil {
		ctx := *m.Params.NumCtx
		out.Params.NumCtx = &ctx
	}
	if m.Params.KeepAlive != nil {
		alive := *m.Params.KeepAlive
		out.Params.KeepAlive = &alive
	}
	return out
}

// Clone is the same action under another name: nothing of the copy is
// shared with the one it came from, so changing its tags or its model
// does not change the original as well.
func (a AiAction) Clone(id string) AiAction {
	out := a
	out.ID = id
	if a.Tags != nil {
		out.Tags = append([]string(nil), a.Tags...)
	}
	if a.Model != nil {
		model := *a.Model
		out.Model = &model
	}
	if a.Name == a.ID {
		out.Name = id
	}
	return out
}

// ActionTags is the tags of a word as a line: one tag a piece, split on
// a comma, with empty ones and repeats taken out. It is how the line in
// the settings is read back into the list the configuration keeps.
func ActionTags(line string) []string {
	out := make([]string, 0, maxActionTags)
	seen := map[string]bool{}
	for _, one := range strings.Split(line, ",") {
		tag := strings.TrimSpace(one)
		if tag == "" || seen[tag] || len(out) == maxActionTags {
			continue
		}
		if len([]rune(tag)) > maxActionTagLen {
			tag = string([]rune(tag)[:maxActionTagLen])
		}
		seen[tag] = true
		out = append(out, tag)
	}
	return out
}

// ActionTagsLine is the tags of a word as the line the settings shows:
// one tag a piece, joined by a comma.
func ActionTagsLine(tags []string) string {
	return strings.Join(tags, ", ")
}

// AiModelParams is what a request to a model asks for.
type AiModelParams struct {
	NumCtx      *uint32 `json:"num_ctx,omitempty"`
	NumPredict  uint32  `json:"num_predict"`
	Temperature float32 `json:"temperature"`
	Think       bool    `json:"think"`
	KeepAlive   *string `json:"keep_alive,omitempty"`
}

// DefaultModelParams is what a model is set to before the user says
// otherwise.
func DefaultModelParams() AiModelParams {
	return AiModelParams{
		NumPredict:  defaultNumPredict,
		Temperature: defaultTemperature,
	}
}

// AiAction is a shortcut the user runs on a note or a selection: a word
// of its own, and what that word asks of the model at length.
//
// Trigger is the word it is run by, typed after a slash in the place to
// ask; Name is what it is called where it is shown and set. They need
// not be the same: a word is typed often and is short, and what a list
// of them says may be longer and in the tongue the app shows. A trigger
// the user gave none of falls back to the name, and one no name was
// given to the ID, so that there is always a word to run it by.
type AiAction struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Trigger string  `json:"trigger,omitempty"`
	Prompt  string  `json:"prompt"`
	Scope   string  `json:"scope"`
	Apply   string  `json:"apply"`
	Enable  bool    `json:"enabled"`
	Model   *string `json:"model,omitempty"`
	// ID is stable, so a word can be renamed without losing its place
	// in the library. Tags, Category and Scene are what the picker and
	// the first screen group the words by; they are all written here,
	// and every one of them may be changed in the settings.
	// Pinned keeps a prompt at the front of the quick strip; Category
	// and Scene group prompts in the library and on the first screen.
	Pinned   bool     `json:"pinned,omitempty"`
	Category string   `json:"category,omitempty"`
	Scene    string   `json:"scene,omitempty"`
	Tags     []string `json:"tags,omitempty"`
}

// Word is what the user types to run it: the trigger they gave it, and
// its name or its ID when they gave it none.
func (a AiAction) Word() string {
	if strings.TrimSpace(a.Trigger) != "" {
		return strings.TrimSpace(a.Trigger)
	}
	if strings.TrimSpace(a.Name) != "" {
		return strings.TrimSpace(a.Name)
	}
	return a.ID
}

// DefaultAi returns the AI settings of a first start: disabled, with the
// built-in actions and the local Ollama server.
func DefaultAi() AiConfig {
	return AiConfig{
		Enabled:              false,
		Models:               []ModelEntry{},
		Ollama:               OllamaConfig{BaseURL: defaultOllamaBaseURL, KeepAlive: defaultOllamaKeepAlive, NumCtx: defaultNumCtx},
		TimeoutSecs:          60,
		MaxContextChars:      12_000,
		MaxSteps:             8,
		Agentic:              true,
		MaxToolChars:         4_000,
		OutputLanguage:       OutputAuto,
		AutoApply:            false,
		Permission:           PermissionRead,
		SkillsEnabled:        true,
		DisabledSkills:       []string{},
		MemoryEnabled:        false,
		Actions:              DefaultActions(),
		Retry:                AiRetryConfig{MaxAttempts: 3, BackoffMs: 500},
		FirstByteTimeoutSecs: 30,
	}
}

// DefaultActions returns the actions the app ships with.
func DefaultActions() []AiAction {
	builtin := []struct {
		id     string
		name   string
		prompt string
		tags   []string
	}{
		{actionPolish, "Polish", "Polish the writing: fix grammar and " +
			"awkward phrasing, keep the meaning and the voice.",
			[]string{"writing"}},
		{actionCondense, "Condense", "Condense this: say the same in " +
			"fewer words, keep every fact.", []string{"writing"}},
		{actionTranslate, "Translate", "Translate this into English, " +
			"keeping the structure and the formatting.",
			[]string{"language"}},
		{actionRetitle, "Retitle", "Suggest a short title for this note, " +
			"and only the title.", []string{"note"}},
		{actionSummarize, "Summarize", "Summarize this in a few lines.",
			[]string{"note"}},
		{actionTag, "Tag", "Suggest tags for this note, as a list of " +
			"#tags.", []string{"note", "tags"}},
	}
	actions := make([]AiAction, 0, len(builtin))
	for _, b := range builtin {
		actions = append(actions, AiAction{
			ID:     b.id,
			Name:   b.name,
			Prompt: b.prompt,
			Scope:  ActionScopeSelection,
			Apply:  ActionApplyReplace,
			Enable: true,
			Tags:   b.tags,
		})
	}
	return actions
}

// EnabledActions is the actions that are turned on: one that is not is
// not offered to the user, and asking for it would be asking for
// nothing.
func EnabledActions(list []AiAction) []AiAction {
	out := make([]AiAction, 0, len(list))
	for _, one := range list {
		if one.Enable && strings.TrimSpace(one.ID) != "" {
			out = append(out, one)
		}
	}
	return out
}

func (o OllamaConfig) isEmpty() bool {
	return o.BaseURL == "" && o.KeepAlive == "" && o.NumCtx == 0
}

func (r AiRetryConfig) isEmpty() bool {
	return r.MaxAttempts == 0 && r.BackoffMs == 0
}

func (a *AiConfig) fillMissing(d AiConfig) {
	if a.Ollama.isEmpty() {
		a.Ollama = d.Ollama
	}
	if a.TimeoutSecs == 0 {
		a.TimeoutSecs = d.TimeoutSecs
	}
	if a.MaxContextChars == 0 {
		a.MaxContextChars = d.MaxContextChars
	}
	if a.MaxSteps == 0 {
		a.MaxSteps = d.MaxSteps
	}
	if a.MaxToolChars == 0 {
		a.MaxToolChars = d.MaxToolChars
	}
	if a.OutputLanguage == "" {
		a.OutputLanguage = d.OutputLanguage
	}
	if a.Permission == "" {
		a.Permission = d.Permission
	}
	if a.DisabledSkills == nil {
		a.DisabledSkills = []string{}
	}
	if a.Actions == nil {
		a.Actions = DefaultActions()
	}
	if a.Retry.isEmpty() {
		a.Retry = d.Retry
	}
	if a.FirstByteTimeoutSecs == 0 {
		a.FirstByteTimeoutSecs = d.FirstByteTimeoutSecs
	}
	if a.Models == nil {
		a.Models = []ModelEntry{}
	}
	a.migrateProviders()
}

// Sanitize clamps the AI settings, drops the models and actions that cannot
// be used, and clears the routes that point at nothing.
func (a *AiConfig) Sanitize() {
	a.migrateProviders()
	a.TimeoutSecs = clampU64(a.TimeoutSecs, 5, 600)
	a.MaxContextChars = clampU64(a.MaxContextChars, 1_000, 200_000)
	a.MaxSteps = clampU64(a.MaxSteps, 1, 64)
	a.MaxToolChars = clampU64(a.MaxToolChars, 500, 20_000)
	a.FirstByteTimeoutSecs = clampU64(a.FirstByteTimeoutSecs, 5, 600)
	a.Retry.MaxAttempts = uint8(clampU64(uint64(a.Retry.MaxAttempts), 1, 5))
	a.Retry.BackoffMs = clampU64(a.Retry.BackoffMs, 100, 10_000)
	if !oneOf(a.OutputLanguage, OutputAuto, OutputZh, OutputEn) {
		a.OutputLanguage = OutputAuto
	}
	if !oneOf(a.Permission, PermissionRead, PermissionAppend) {
		a.Permission = PermissionRead
	}
	// Auto-applying an AI's edit without showing it is never on.
	a.AutoApply = false
	a.Ollama.NumCtx = clampU32(a.Ollama.NumCtx, 512, 1_048_576)

	models := a.Models[:0:0]
	known := map[string]bool{}
	for i := range a.Models {
		m := &a.Models[i]
		// The name is sent as it stands: a space pasted with it is no
		// part of any name.
		m.ID = strings.TrimSpace(m.ID)
		if m.ID == "" || known[m.ID] {
			continue
		}
		if !oneOf(m.Kind, ModelOllama, ModelOpenAICompatible) {
			m.Kind = ModelOllama
		}
		// A key is either written out, or named after a name the
		// machine keeps one under, or kept in the keyring of the
		// system: there is no fourth place it is taken from, and a
		// key that cannot be found is worse than one written out.
		if !oneOf(m.ApiKeySource, KeyEnv, KeyKeychain, KeyPlain) {
			m.ApiKeySource = KeyPlain
		}
		// A model that stood in the settings before the two kinds
		// were told apart: one that speaks to a local Ollama and
		// names no address of its own is one of the local ones.
		if !oneOf(m.Source, ModelSourceOllama, ModelSourceCustom) {
			if m.Kind == ModelOllama &&
				strings.TrimSpace(m.BaseURL) == "" {
				m.Source = ModelSourceOllama
			} else {
				m.Source = ModelSourceCustom
			}
		}
		m.sanitizeParams(a.Ollama.NumCtx)
		known[m.ID] = true
		models = append(models, *m)
	}
	a.Models = models

	a.sanitizeActions()
	a.sanitizeProviders()

	// A model that is gone, or turned off, is not a default or a route.
	usable := func(id string) bool {
		if id == "" {
			return false
		}
		for i := range a.Models {
			if a.Models[i].ID == id && a.Models[i].Enabled {
				return true
			}
		}
		return false
	}
	if !usable(a.DefaultModel) {
		a.DefaultModel = ""
	}
	if !usable(a.FallbackModel) {
		a.FallbackModel = ""
	}
	r := &a.Route
	if r.Chat != nil && !usable(*r.Chat) {
		r.Chat = nil
	}
	if r.Action != nil && !usable(*r.Action) {
		r.Action = nil
	}
	if r.Skill != nil && !usable(*r.Skill) {
		r.Skill = nil
	}
	if r.Agent != nil && !usable(*r.Agent) {
		r.Agent = nil
	}
}

// sanitizeProviders keeps the services tidy: stable, unique IDs, a name
// to show and a key source the app knows how to read.
func (a *AiConfig) sanitizeProviders() {
	seen := map[string]bool{}
	kept := a.Providers[:0:0]
	for i := range a.Providers {
		p := &a.Providers[i]
		p.ID = strings.TrimSpace(p.ID)
		p.Name = strings.TrimSpace(p.Name)
		p.BaseURL = strings.TrimSpace(p.BaseURL)
		if p.ID == "" || seen[p.ID] {
			continue
		}
		if p.Name == "" {
			p.Name = providerNameOf(p.BaseURL)
		}
		if !oneOf(p.ApiKeySource, KeyEnv, KeyKeychain, KeyPlain) {
			p.ApiKeySource = KeyPlain
		}
		seen[p.ID] = true
		kept = append(kept, *p)
	}
	a.Providers = kept
}

func (m *ModelEntry) sanitizeParams(ollamaCtx uint32) {
	p := &m.Params
	p.NumPredict = clampU32(p.NumPredict, 16, 32_768)
	if p.Temperature < 0 || p.Temperature > 2 || p.Temperature != p.Temperature {
		p.Temperature = defaultTemperature
	}
	if p.NumCtx != nil {
		// The context cannot be larger than the model allows.
		hi := uint32(1_048_576)
		if m.ContextLimit != nil && *m.ContextLimit < hi {
			hi = *m.ContextLimit
		}
		v := clampU32(*p.NumCtx, 512, hi)
		// The value the default would have is the same as not setting it.
		if v == defaultNumCtx && (m.ContextLimit == nil || ollamaCtx == defaultNumCtx) {
			p.NumCtx = nil
		} else {
			p.NumCtx = &v
		}
	}
	if p.KeepAlive != nil && *p.KeepAlive == defaultKeepAlive {
		p.KeepAlive = nil
	}
}

func (a *AiConfig) sanitizeActions() {
	actions := make([]AiAction, 0, len(a.Actions))
	seen := map[string]bool{}
	// Two words run by the same word is one of them that cannot be
	// told from the other, so a trigger already taken is not taken
	// again: the one after it falls back to the name it is called, and
	// to its ID when that is taken too.
	seenTriggers := map[string]bool{}
	for i := range a.Actions {
		act := a.Actions[i]
		act.ID = strings.TrimSpace(act.ID)
		if seen[act.ID] {
			continue
		}
		if act.ID == "" {
			// A word whose ID was cleared in the settings is still
			// worth keeping: give it a stable name of its own rather
			// than dropping the prompt the user wrote.
			base := oneWord(act.Name)
			if act.ID == "" {
				base = "prompt"
			}
			act.ID = base
			for n := 2; seen[act.ID] ||
				actionIDTaken(a.Actions, i, act.ID); n++ {
				act.ID = base + "-" + strconv.Itoa(n)
			}
		}
		act.Name = truncate(strings.TrimSpace(act.Name), maxActionNameLen)
		if act.Name == "" {
			act.Name = act.ID
		}
		act.Prompt = truncate(strings.TrimSpace(act.Prompt), maxActionPromptLen)
		act.Category = truncate(strings.TrimSpace(act.Category),
			maxActionCategoryLen)
		act.Scene = truncate(strings.TrimSpace(act.Scene),
			maxActionSceneLen)
		act.Tags = ActionTags(ActionTagsLine(act.Tags))
		act.Trigger = triggerOf(act, seenTriggers)
		if !oneOf(act.Scope, ActionScopeSelection, ActionScopeWhole) {
			act.Scope = ActionScopeSelection
		}
		if !oneOf(act.Apply, ActionApplyReplace, ActionApplyInsert) {
			act.Apply = ActionApplyReplace
		}
		seen[act.ID] = true
		actions = append(actions, act)
	}
	if len(actions) > maxActions {
		actions = actions[:maxActions]
	}
	a.Actions = actions
}

// triggerOf is the word an action is run by: the one the user gave it,
// made into one word — no slash, no spaces, and in small letters, for
// that is how it is typed — and the name it is called, or its ID, when
// they gave it none or when the word is one another action already
// answers to.
func triggerOf(act AiAction, taken map[string]bool) string {
	for _, word := range []string{
		oneWord(act.Trigger), oneWord(act.Name), oneWord(act.ID),
	} {
		if word == "" || taken[word] {
			continue
		}
		taken[word] = true
		return word
	}
	return ""
}

// actionIDTaken is whether an ID is one another action before this one
// already answers to.
func actionIDTaken(list []AiAction, at int, id string) bool {
	for i := 0; i < at && i < len(list); i++ {
		if strings.TrimSpace(list[i].ID) == id {
			return true
		}
	}
	return false
}

// oneWord is a word made of what the user wrote: without the slash that
// runs it, without spaces, and in small letters. It is what is kept, and
// it is never empty unless what was written was nothing at all.
func oneWord(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.Map(func(r rune) rune {
		if r == '/' || unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
	// The cut is by letters and not by bytes: a letter of a tongue
	// written in more than one byte is one letter.
	runes := []rune(s)
	if len(runes) > maxTriggerLen {
		return string(runes[:maxTriggerLen])
	}
	return s
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
