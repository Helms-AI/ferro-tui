package studio

import (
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

func (w *workspace) dashboardAction(e *mod.Entry, action string) {
	if action == "" {
		return
	}
	if w.menu != "" || w.confirm != nil || (w.active().Mod != e.ID && w.boundDashboard(w.active()) != e) || !e.Supports(w.provider().ID) || !w.ready[action] {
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
