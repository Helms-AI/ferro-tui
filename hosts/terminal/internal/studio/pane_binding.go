package studio

import (
	"maps"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

const rejectedBinding = "Changed · Reopen"

// Saved layouts retain the original pane. Settings select a presentation,
// never a new source of permissions or an executable.
type paneBinding struct {
	Disabled  bool   `json:"disabled,omitempty"`
	Dashboard string `json:"dashboard,omitempty"`
	Form      string `json:"form,omitempty"`
	Path      string `json:"path,omitempty"`
}

type paneContribution struct {
	id, label string
	draw      func(*workspace, painter, rect, *node, bool)
}

var builtins = []paneContribution{
	{"tools", "Tools", func(w *workspace, p painter, r rect, _ *node, focus bool) { w.toolsSnapshot().draw(p, r, focus) }},
	{"output", "Output", (*workspace).paintOutput},
	{"panel", "Dashboard", (*workspace).drawPanel},
	{"files", "Project", (*workspace).paintFiles},
	{"source", "Source", (*workspace).paintSource},
	{"chat", "Chat", (*workspace).paintChat},
	{"agent", "Comparison", (*workspace).paintAgent},
	{"status", "Status", (*workspace).paintStatus},
	{"review", "Review", (*workspace).paintReview},
}

func contribution(kind string) (paneContribution, bool) {
	for _, c := range builtins {
		if c.id == kind {
			return c, true
		}
	}
	return paneContribution{}, false
}

func (w *workspace) binding(n *node) paneBinding {
	if _, ok := contribution(n.Pane); !ok {
		return paneBinding{}
	}
	return w.prefs.Panes[n.Pane]
}
func (w *workspace) canAskAgents() bool {
	return !w.binding(w.active()).active() && !w.prefs.Panes["agent"].active()
}

func (b paneBinding) active() bool { return b.Disabled || b.Dashboard != "" || b.Form != "" }
func (b paneBinding) description() string {
	if b.Disabled {
		return "Disabled"
	}
	if b.Form != "" {
		if b.Dashboard != "" {
			return "Unavailable"
		}
		return b.Form
	}
	if b.Dashboard != "" {
		return b.Dashboard
	}
	return "Built-in"
}

func (w *workspace) bindingOptions() []option {
	var rows []option
	for _, c := range builtins {
		rows = append(rows, option{c.label, w.prefs.Panes[c.id].description(), func() {
			w.openPaneChoices(c, paneBinding{})
		}})
	}
	return rows
}

// Stage the same picker for Settings and Chat. Resolve the highlight before
// changing menus, and freeze the choices until the user confirms or leaves.
func (w *workspace) openStatusChoices(id, path string) bool {
	c, ok := contribution("status")
	return ok && w.openPaneChoices(c, paneBinding{Form: id, Path: path})
}

func (w *workspace) openPaneChoices(c paneContribution, target paneBinding) bool {
	rows, selected := w.paneChoices(c.id, target)
	if selected < 0 {
		return false
	}
	w.menuAt("Bind " + c.label)
	w.mods.bindingRows = rows
	w.choice = selected
	return true
}

func (w *workspace) choicesForPane(kind string) []option {
	if c, ok := contribution(kind); ok && w.menu == "Bind "+c.label && w.mods.bindingRows != nil {
		return w.mods.bindingRows
	}
	rows, _ := w.paneChoices(kind, paneBinding{})
	return rows
}

func (w *workspace) paneChoices(kind string, target paneBinding) ([]option, int) {
	selected := -1
	if target == (paneBinding{}) {
		selected = 0 // Built-in
	}
	set := func(b paneBinding) func() {
		return func() {
			next := w.prefs
			next.Panes = maps.Clone(w.prefs.Panes)
			if next.Panes == nil {
				next.Panes = make(map[string]paneBinding)
			}
			if b.active() {
				next.Panes[kind] = b
			} else {
				delete(next.Panes, kind)
			}
			if err := next.save(w.config); err != nil {
				w.notice = "Could not save pane binding"
				return
			}
			changed := w.prefs.Panes[kind] != b
			if changed && kind == "status" {
				w.checkSavedForms(true)
			}
			w.prefs = next
			for _, n := range w.layout.leaves() {
				if n.Pane == kind {
					n.local().dashboard = nil
					if changed {
						n.local().statusForm = nil
					}
				}
			}
			w.menuAt("Pane bindings")
		}
	}
	rows := []option{{"Built-in", "Restore original pane", set(paneBinding{})}, {"Disabled", "Keep layout", set(paneBinding{Disabled: true})}}
	provider := w.provider()
	c, ok := contribution(kind)
	if !ok {
		return rows, selected
	}
	for _, e := range w.mods.entries {
		id, path, digest, version := e.ID, e.Path, e.Digest, e.SchemaVersion
		if version != 2 && kind != "status" {
			continue
		}
		if w.bindingEntry(id, path, version) == nil {
			continue
		}
		label, detail := e.Title, "Mod · "+id
		b := paneBinding{Dashboard: id, Path: path}
		if version == 1 {
			label, detail = e.Name, "Form · "+id
			b = paneBinding{Form: id, Path: path}
		}
		if b == target {
			selected = len(rows)
		}
		row := len(rows)
		rejected := false
		rows = append(rows, option{label, detail, func() {
			current := w.bindingEntry(id, path, version)
			if rejected || current == nil || current.Digest != digest || w.provider() != provider || !current.Current() {
				rejected = true
				rows[row].detail = rejectedBinding
				w.notice = "Mod changed · reopen " + c.label + " bindings"
				return
			}
			set(b)()
		}})
	}
	return rows, selected
}

func (w *workspace) bindingEntry(id, path string, version int) *mod.Entry {
	index := w.mods.catalogIndex()
	indices := index.byID[id]
	if len(indices) != 1 || path == "" || index.duplicatePaths[path] {
		return nil
	}
	e := &w.mods.entries[indices[0]]
	if e.ID != id || e.Path != path || e.SchemaVersion != version || !canRevise(*e) || !e.Supports(w.provider().ID) {
		return nil
	}
	return e
}

func (w *workspace) boundForm(n *node) *mod.Entry {
	b := w.binding(n)
	if n.Pane != "status" || b.Disabled || b.Dashboard != "" || b.Form == "" {
		return nil
	}
	return w.bindingEntry(b.Form, b.Path, 1)
}

func (w *workspace) boundDashboard(n *node) *mod.Entry {
	b := w.binding(n)
	if b.Disabled || b.Form != "" || b.Dashboard == "" {
		return nil
	}
	e := w.modNamed(b.Dashboard)
	if e == nil || e.Path != b.Path || e.SchemaVersion != 2 || !e.Supports(w.provider().ID) {
		return nil
	}
	return e
}

func (w *workspace) drawBound(p painter, r rect, n *node, focus bool) {
	if e := w.boundForm(n); e != nil {
		w.drawStatusForm(p, r, n, e, focus)
		return
	}
	n.local().statusForm = nil
	if e := w.boundDashboard(n); e != nil {
		n.dashboardFor(e).draw(w, p, r, e, focus, false)
		return
	}
	// Drop stale hit targets but remember a previously painted dashboard.
	// A replacement must require selection even after an unavailable frame.
	if state := n.local().dashboard; state != nil {
		*state = dashboardPane{reselect: true}
	}
	c, _ := contribution(n.Pane)
	reason := " unavailable"
	if w.binding(n).Disabled {
		reason = " disabled"
	}
	p.line(r, 0, c.label+reason, p.Muted, p.Canvas, true)
	p.line(r, 1, "F5 → Pane bindings", p.Text, p.Canvas, false)
}

func (w *workspace) boundKey(k *tcell.EventKey) bool {
	n := w.active()
	if !w.binding(n).active() {
		return false
	}
	if e := w.boundForm(n); e != nil {
		return w.statusFormKey(n, e, k)
	}
	switch k.Key() {
	case tcell.KeyCtrlG, tcell.KeyCtrlK:
		w.notice = "Choose the original pane before sharing"
	case tcell.KeyEnter, tcell.KeyUp, tcell.KeyDown, tcell.KeyLeft, tcell.KeyRight, tcell.KeyPgUp, tcell.KeyPgDn, tcell.KeyHome, tcell.KeyEnd, tcell.KeyRune:
		if e := w.boundDashboard(n); e != nil {
			w.dashboardKey(n, e, k)
		}
	default:
		return false
	}
	return true
}
