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

type paneRenderer func(*workspace, painter, rect, *node, bool)
type paneContribution struct {
	mod.PaneSlot
	draw paneRenderer
}

var builtins = paneRenderers(mod.PaneCapabilities())

func paneRenderers(contract mod.PaneContract) []paneContribution {
	renderers := map[string]paneRenderer{
		"tools":  func(w *workspace, p painter, r rect, _ *node, focus bool) { w.toolsSnapshot().draw(p, r, focus) },
		"output": (*workspace).paintOutput,
		"panel":  (*workspace).drawPanel,
		"files":  (*workspace).paintFiles,
		"source": (*workspace).paintSource,
		"chat":   (*workspace).paintChat,
		"agent":  (*workspace).paintAgent,
		"status": (*workspace).paintStatus,
		"review": (*workspace).paintReview,
	}
	panes := make([]paneContribution, 0, len(contract.Slots))
	for _, slot := range contract.Slots {
		if draw := renderers[slot.ID]; draw != nil {
			panes = append(panes, paneContribution{PaneSlot: slot, draw: draw})
		}
	}
	return panes
}

func contribution(kind string) (paneContribution, bool) {
	for _, c := range builtins {
		if c.ID == kind {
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

func (w *workspace) bindingLabel(id string) string {
	b := w.prefs.Panes[id]
	if b.Disabled || !b.active() {
		return b.description()
	}
	n := node{Pane: id}
	if e := w.boundDashboard(&n); e != nil {
		return e.Title
	}
	if e := w.boundForm(&n); e != nil {
		return e.Name
	}
	return "Unavailable"
}

func (w *workspace) returnToPaneBindings(kind string) {
	w.menuAt("Pane bindings")
	for i, c := range builtins {
		if c.ID == kind {
			w.choice = i
			return
		}
	}
}

func (w *workspace) chooseCurrentBinding(c paneContribution) {
	if !w.openPaneChoices(c, w.prefs.Panes[c.ID]) {
		w.openPaneChoices(c, paneBinding{})
	}
}

func (w *workspace) bindingOptions() []option {
	var rows []option
	for _, c := range builtins {
		rows = append(rows, option{c.Label, w.bindingLabel(c.ID), func() {
			w.chooseCurrentBinding(c)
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
	rows, selected := w.paneChoices(c.ID, target)
	if selected < 0 {
		return false
	}
	parent := w.menu == "Pane bindings"
	w.menuAt("Bind " + c.Label)
	if parent {
		w.mods.bindingParent = c.ID
	}
	w.mods.bindingRows = rows
	w.choice = selected
	return true
}

func (w *workspace) choicesForPane(kind string) []option {
	if c, ok := contribution(kind); ok && w.menu == "Bind "+c.Label && w.mods.bindingRows != nil {
		return w.mods.bindingRows
	}
	rows, _ := w.paneChoices(kind, paneBinding{})
	return rows
}

func (c paneContribution) bindingFor(e *mod.Entry) paneBinding {
	if e.SchemaVersion == c.FormSchema {
		return paneBinding{Form: e.ID, Path: e.Path}
	}
	return paneBinding{Dashboard: e.ID, Path: e.Path}
}

func (w *workspace) paneChoices(kind string, target paneBinding) ([]option, int) {
	selected := -1
	if target == (paneBinding{}) {
		selected = 0 // Built-in
	} else if target.Disabled {
		selected = 1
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
			w.returnToPaneBindings(kind)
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
		if !c.Accepts(version) {
			continue
		}
		if w.bindingEntry(id, path, version) == nil {
			continue
		}
		label, detail := e.Title, "Mod · "+id
		b := c.bindingFor(&e)
		if version == c.FormSchema {
			label, detail = e.Name, "Form · "+id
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
				w.notice = "Mod changed · reopen " + c.Label + " bindings"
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
	slot, ok := contribution(n.Pane)
	if !ok || slot.FormSchema == 0 || b.Disabled || b.Dashboard != "" || b.Form == "" {
		return nil
	}
	return w.bindingEntry(b.Form, b.Path, slot.FormSchema)
}

func (w *workspace) boundDashboard(n *node) *mod.Entry {
	b := w.binding(n)
	if b.Disabled || b.Form != "" || b.Dashboard == "" {
		return nil
	}
	slot, ok := contribution(n.Pane)
	if !ok || slot.DashboardSchema == 0 {
		return nil
	}
	return w.bindingEntry(b.Dashboard, b.Path, slot.DashboardSchema)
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
	p.line(r, 0, c.Label+reason, p.Muted, p.Canvas, true)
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
