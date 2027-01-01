package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"maps"
)

// Saved layouts retain the original pane. Settings select a presentation,
// never a new source of permissions or an executable.
type paneBinding struct {
	Disabled  bool   `json:"disabled,omitempty"`
	Dashboard string `json:"dashboard,omitempty"`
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

func (b paneBinding) active() bool { return b.Disabled || b.Dashboard != "" }
func (b paneBinding) description() string {
	if b.Disabled {
		return "Disabled"
	}
	if b.Dashboard != "" {
		return b.Dashboard
	}
	return "Built-in"
}

func (w *workspace) bindingOptions() []option {
	var rows []option
	for _, c := range builtins {
		rows = append(rows, option{c.label, w.prefs.Panes[c.id].description(), func() { w.menuAt("Bind " + c.label) }})
	}
	return rows
}
func (w *workspace) choicesForPane(kind string) []option {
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
			w.prefs = next
			for _, n := range w.layout.leaves() {
				if n.Pane == kind {
					n.local().dashboard = nil
				}
			}
			w.menuAt("Pane bindings")
		}
	}
	rows := []option{{"Built-in", "Restore original pane", set(paneBinding{})}, {"Disabled", "Keep layout", set(paneBinding{Disabled: true})}}
	for _, e := range w.mods.entries {
		if e.SchemaVersion == 2 && e.Supports(w.provider().ID) {
			rows = append(rows, option{e.Title, "Mod · " + e.ID, set(paneBinding{Dashboard: e.ID, Path: e.Path})})
		}
	}
	return rows
}

func (w *workspace) boundDashboard(n *node) *mod.Entry {
	b := w.binding(n)
	if b.Disabled || b.Dashboard == "" {
		return nil
	}
	e := w.modNamed(b.Dashboard)
	if e == nil || e.Path != b.Path || e.SchemaVersion != 2 || !e.Supports(w.provider().ID) {
		return nil
	}
	return e
}

func (w *workspace) drawBound(p painter, r rect, n *node, focus bool) {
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
