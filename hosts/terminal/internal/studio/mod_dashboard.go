package studio

import (
	"maps"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

// A pane owns its hit targets. Never route an event to a replaced dashboard
// until the current version has been painted.
type dashboardPane struct {
	path, digest string
	reselect     bool
	view         dashboardView
}

func (n *node) dashboardFor(e *mod.Entry) *dashboardView {
	s := n.local()
	if s.dashboard == nil || s.dashboard.path != e.Path || s.dashboard.digest != e.Digest {
		s.dashboard = &dashboardPane{reselect: s.dashboard != nil, path: e.Path, digest: e.Digest}
	}
	return &s.dashboard.view
}

func (w *workspace) dashboardEntry(n *node) *mod.Entry {
	if n.Pane != "mod" {
		return nil
	}
	e := w.modNamed(n.Mod)
	if e == nil || e.Disabled || e.SchemaVersion != 2 {
		return nil
	}
	return e
}

// Only offer the dashboard painted in this pane. Resolve from memory here
// because the footer calls this each frame. reviseMod checks the file on use.
func (w *workspace) editableDashboard(n *node) *mod.Entry {
	if n.state == nil || n.state.dashboard == nil || !n.state.dashboard.view.focused {
		return nil
	}
	e := w.dashboardEntry(n)
	if n.Pane != "mod" {
		e = w.boundDashboard(n)
	}
	if e == nil || !canRevise(*e) || !e.Supports(w.provider().ID) {
		return nil
	}
	painted := n.state.dashboard
	if painted.path != e.Path || painted.digest != e.Digest {
		return nil
	}
	return e
}

func (w *workspace) dashboardAction(e *mod.Entry, action string) {
	if action == "" {
		return
	}
	if w.menu != "" || w.confirm != nil || (w.active().Mod != e.ID && w.boundDashboard(w.active()) != e) || !e.Supports(w.provider().ID) {
		w.notice = "Dashboard action unavailable"
		return
	}
	destination := mod.DestinationID(action)
	if _, ok := mod.DestinationLabel(destination); ok {
		if !e.Current() || w.mods.catalogIndex().duplicatePaths[e.Path] {
			w.notice = "Mod changed · Reopen the dashboard"
			return
		}
		if theme, ok := mod.ThemeTarget(destination); ok {
			w.previewTheme(string(theme.ID), "")
			return
		}
		if link, ok := linkedDestination(destination); ok {
			w.openLinkedMod(e, link)
			return
		}
		if w.openLinkedTableView(e, destination) {
			return
		}
		switch destination {
		case mod.DestinationSavedLayouts:
			w.menuAt(savedLayoutsMenu)
		case mod.DestinationThemes:
			w.previewTheme("", "")
		case mod.DestinationProjectFiles:
			w.openProjectFiles(e)
		case mod.DestinationRuns:
			w.menuAt("Runs")
		case mod.DestinationAgentStatus:
			w.menuAt(agentStatusMenu)
		case mod.DestinationAskAgents:
			w.openDashboardQuestion()
		case mod.DestinationAgents:
			w.chooseAgents()
		case mod.DestinationPausedMods:
			w.browsePausedMods()
		case mod.DestinationSavedWorkflows:
			w.browseSavedWorkflows()
		case mod.DestinationSavedDashboards:
			w.browseSavedDashboards()
		}
		return
	}
	if !w.ready[action] {
		w.notice = "Dashboard action unavailable"
		return
	}
	switch action {
	case "test", "check", "build":
	default:
		return
	}
	v, err := e.Invoke(w.provider().ID, action, nil)
	if err != nil || v.Action != action {
		w.notice = "Mod changed · Review before running"
		return
	}
	w.runMod(*e, action, v, nil)
}

func dashboardWheel(direction tcell.Key) *tcell.EventKey {
	key := tcell.KeyPgUp
	if direction == tcell.KeyDown {
		key = tcell.KeyPgDn
	}
	return tcell.NewEventKey(key, 0, 0)
}

func (w *workspace) previewDashboard(m mod.Manifest) {
	b := &w.mods.builder
	if w.menu != builderMenu || b.stage != builderWaiting || !w.builderCurrent() || m.SchemaVersion != 2 {
		return
	}
	var partial mod.Draft
	if partial.Push(m) != nil {
		return
	}
	b.partial = &draftPreview{}
	b.partial.update(m)
}

func (w *workspace) dashboardKey(n *node, e *mod.Entry, k *tcell.EventKey) {
	f := w.mods.forms[e.ID]
	if f == nil {
		return
	}
	if !e.Supports(w.provider().ID) {
		w.notice = "Mod paused · F9 for details"
		return
	}

	if k.Key() == tcell.KeyRune && k.Rune() == '?' && k.Modifiers() & ^tcell.ModShift == 0 {
		if n != w.active() || w.editableDashboard(n) != e || w.bindingEntry(e.ID, e.Path, dashboardSchema) != e || !e.Current() {
			w.notice = "Dashboard changed · Reopen to inspect"
			return
		}
		selected := n.dashboardFor(e).outlineIndex(e.View)
		w.inspectDashboard(*e)
		if w.menu == dashboardInspector && selected >= 0 && selected < len(w.mods.inspection.parts) {
			w.mods.inspection.selected = selected
		}
		return
	}

	if k.Key() == tcell.KeyRune && k.Rune() == '/' && k.Modifiers() == tcell.ModNone {
		if n != w.active() || w.editableDashboard(n) != e {
			w.notice = "Choose an available dashboard to edit"
			return
		}
		live := n.dashboardFor(e)
		if w.reviseMod(*e) {
			// Only copy navigation. Live actions and hit targets never
			// cross into the read-only preview.
			d := &w.mods.builder.preview.dashboard
			d.tabs = maps.Clone(live.tabs)
			d.scroll = live.scroll
			if len(d.tabs) > 0 {
				_, d.selected = outlineTabs(e.View, live.outlineIndex(e.View))
			}
		}
		return
	}

	view := n.dashboardFor(e)
	state := n.local().dashboard
	switch k.Key() {
	case tcell.KeyEnter:
		if state.reselect || f.reselect {
			w.notice = "Mod changed · Choose an action with ↑ ↓"
			return
		}
	case tcell.KeyUp, tcell.KeyDown, tcell.KeyLeft, tcell.KeyRight:
		state.reselect, f.reselect = false, false
	}
	w.dashboardAction(e, view.key(k))
}

func (w *workspace) openLinkedTableView(origin *mod.Entry, destination mod.DestinationID) bool {
	scope, tasks := mod.TaskDestination(destination)
	if !tasks && destination != mod.DestinationSearchTables {
		return false
	}
	if !w.canPreviewTemplate() {
		return true
	}
	e, err := w.verifiedDashboardSource(origin.ID)
	if err != nil || e != origin {
		w.notice = "Reopen the saved dashboard"
		return true
	}
	if destination == mod.DestinationSearchTables {
		w.openTableSearch(e)
	} else {
		w.openTaskList(e, false, scope, nil)
	}
	return true
}
