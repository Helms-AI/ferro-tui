package studio

import "strings"

func (w *workspace) formFooter(cols int) string {
	id := w.active().Mod
	e, f := w.modNamed(id), w.mods.forms[id]
	if e == nil || f == nil || !e.Supports(w.provider().ID) {
		return "F9 Manage Mods"
	}
	if f.reselect {
		return "↑↓ Choose an action"
	}
	action := "Enter Run"
	if f.primary.Action == "render" {
		action = "Enter Preview"
	}
	parts := []string{"↑↓ Move", action}
	if cols >= 72 {
		parts = []string{"↑↓ Move", "←→ Change", action}
	}
	parts = append(parts, "Ctrl+E Edit")
	ready := strings.TrimSpace(f.result) != "" && f.staleResult(w.runs.revision) == ""
	if cols >= 108 && !w.prefs.Panes["chat"].active() && ready {
		parts = append(parts, "Ctrl+G Stage result")
	}
	if cols >= 72 && w.canAskAgents() {
		if ready && e.ReviewQuestion != "" && len(w.agents) > 0 && cols >= 80 {
			parts = append(parts, "Ctrl+P → Review workflow")
		} else {
			parts = append(parts, "Ctrl+K Ask")
		}
	}
	if cols >= 108 {
		parts = append(parts, "F9 Mods")
	}
	return strings.Join(parts, "  ")
}
