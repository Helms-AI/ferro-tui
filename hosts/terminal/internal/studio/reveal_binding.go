package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Resolve against the last catalog scan only. Footer painting must never
// read a manifest or initialize pane state.
func (w *workspace) revealSelection() (int, *mod.Entry, string) {
	if w.menu != "Pane bindings" || w.choice < 0 || w.choice >= len(builtins) {
		return -1, nil, ""
	}
	slot := builtins[w.choice]
	binding := w.prefs.Panes[slot.ID]
	if binding.Disabled {
		return -1, nil, "Pane disabled · Enter to choose a binding"
	}
	if !binding.active() {
		return -1, nil, "Built-in pane · Enter to choose a Mod"
	}
	leaves := w.layout.leaves()
	target := -1
	for i, n := range leaves {
		if n.Pane == slot.ID && (target < 0 || i == w.focus) {
			target = i
		}
	}
	if target < 0 {
		return -1, nil, slot.Label + " is not in this layout"
	}
	e := w.boundDashboard(leaves[target])
	if e == nil {
		e = w.boundForm(leaves[target])
	}
	if e == nil {
		return -1, nil, "Binding unavailable · Enter to choose another"
	}
	return target, e, ""
}

func (w *workspace) revealTarget() string {
	if _, e, _ := w.revealSelection(); e != nil {
		return builtins[w.choice].ID
	}
	return ""
}

func (w *workspace) revealBinding() {
	target, e, notice := w.revealSelection()
	if e == nil {
		if notice != "" {
			w.notice = notice
		}
		return
	}
	if !e.Current() {
		w.notice = "Mod changed · Reopen pane bindings"
		return
	}
	w.focus, w.zoom = target, false
	w.menuAt("")
	w.notice = ""
}
