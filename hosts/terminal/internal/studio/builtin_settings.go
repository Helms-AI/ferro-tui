package studio

import (
	"maps"
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

// Only display values cross into the settings menu. The host binds provider
// discovery, policy confirmation and preference writes to the resulting rows.
type settingsSnapshot struct {
	startup, theme, layout, policy            string
	providerID, providerName, model, effort   string
	compact, compactDiagnostics, hasProviders bool
}

func (w *workspace) settingsSnapshot() settingsSnapshot {
	s := settingsSnapshot{
		startup: w.prefs.Start, theme: w.currentPalette().Name, layout: w.name, policy: w.prefs.Mode,
		providerID: w.provider().ID, providerName: w.agentName(), hasProviders: len(w.agents) > 0,
		compact: w.prefs.CompactSettings, compactDiagnostics: w.prefs.CompactDiagnostics,
	}
	if s.layout == "" {
		s.layout = "Unsaved"
	}
	if s.providerID != "" {
		s.model = w.configuredModel(s.providerID)
		if len(effortChoices(s.providerID)) > 0 {
			s.effort = w.prefs.effort(s.providerID)
		}
	}
	return s
}

func styleName(compact bool) string {
	if compact {
		return "Compact"
	}
	return "Standard"
}

func (s settingsSnapshot) hint(detail string) string {
	if s.compact {
		return ""
	}
	return detail
}

func (w *workspace) settingsOptions() []option {
	s := w.settingsSnapshot()
	if w.prefs.Theme == "" {
		s.theme = "Shared · " + s.theme
	}
	rows := []option{
		{"Startup view", s.startup, w.nextStartup},
		{"Theme", s.theme, w.nextTheme},
		{"Agent", s.providerName, w.chooseProvider},
		{"Edit policy", s.policy, w.chooseEditPolicy},
	}
	if s.providerID != "" {
		addPicker := func(setting providerSetting, detail string) {
			picker := providerPicker{id: s.providerID, setting: setting, fromSettings: true}
			rows = append(rows, option{string(setting), detail, func() { w.openProviderPicker(picker) }})
		}
		addPicker(modelSetting, s.model)
		if s.effort != "" {
			addPicker(effortSetting, s.effort)
		}
	}
	rows = append(rows,
		option{"Manage layout", s.layout, func() { w.menuAt("Layout") }},
		option{"Pane bindings", s.hint("Choose a view"), func() { w.menuAt("Pane bindings") }},
		option{"Refresh tools", s.hint("Scan again"), func() { w.refresh(); w.notice = "Tool paths refreshed" }},
	)
	if s.hasProviders {
		view := "Status"
		if w.prefs.ProviderModels {
			view = "Status and model"
		}
		rows = append(rows, option{"Agent list", view, func() { w.toggleStyle(providerStyle) }})
		rows = append(rows, option{detailsMenu, s.hint("/details"), func() { w.providerDetails("") }})
	}
	rows = append(rows,
		option{"Settings style", styleName(s.compact), func() { w.toggleStyle(settingsStyle) }},
		option{"Diagnostics style", styleName(s.compactDiagnostics), func() { w.toggleStyle(diagnosticsStyle) }},
	)
	rows = append(rows, w.presentationOptions()...)
	return rows
}

type menuStyle uint8

const (
	settingsStyle menuStyle = iota
	diagnosticsStyle
	providerStyle
)

func (w *workspace) toggleStyle(style menuStyle) {
	next := w.prefs
	switch style {
	case providerStyle:
		next.ProviderModels = !next.ProviderModels
	case settingsStyle:
		next.CompactSettings = !next.CompactSettings
	case diagnosticsStyle:
		next.CompactDiagnostics = !next.CompactDiagnostics
	default:
		return
	}
	if err := next.save(w.config); err != nil {
		w.notice = "Could not save display settings"
		return
	}
	w.prefs = next
}

func (w *workspace) nextStartup() {
	names := slices.Sorted(maps.Keys(w.prefs.Layouts))
	if len(names) == 0 {
		return
	}
	w.prefs.Start = names[(slices.Index(names, w.prefs.Start)+1)%len(names)]
	w.persist()
}

func (w *workspace) nextTheme() {
	i := slices.IndexFunc(spec.Themes, func(t palette) bool { return t.ID == w.prefs.Theme })
	next := w.prefs
	next.Theme = ""
	if i+1 < len(spec.Themes) {
		next.Theme = spec.Themes[i+1].ID
	}
	if err := next.save(w.config); err != nil {
		w.notice = "Cannot save theme · Check settings folder"
		return
	}
	w.prefs = next
	w.refreshAppearance()
}

func (w *workspace) chooseProvider() {
	if w.busy != "" {
		w.notice = "Finish the task first"
		return
	}
	w.agents = agent.Discover()
	w.menuAt("Agent")
}

type providerMenuEntry struct{ id, name, detail string }

func (w *workspace) providerMenu() []providerMenuEntry {
	entries := make([]providerMenuEntry, 0, len(w.agents)+1)
	for _, a := range w.agents {
		detail := "Installed"
		switch {
		case a.ID == w.prefs.Agent:
			detail = "Current"
		case a.ID == "codex":
			detail = "Recommended"
		}
		if w.prefs.ProviderModels {
			detail += " · " + w.configuredModel(a.ID)
		}
		entries = append(entries, providerMenuEntry{a.ID, a.Name, detail})
	}
	return append(entries, providerMenuEntry{"offline", "Offline", "Use tools without AI"})
}

func (w *workspace) providerOptions() []option {
	var rows []option
	for _, entry := range w.providerMenu() {
		rows = append(rows, option{entry.name, entry.detail, func() { w.pick(entry.id) }})
	}
	return rows
}

func (w *workspace) editPolicyOptions() []option {
	return []option{
		{"Review", "Ask before writing", func() { w.setEditPolicy("Review") }},
		{"Read only", "No source edits", func() { w.setEditPolicy("Read only") }},
		{"Auto edit", "Session only", func() { w.setEditPolicy("Auto edit") }},
	}
}
