package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Cache the host-generated suggestions only for this immutable outline.
// Ambiguous targets cannot be edited by a name-based instruction.
func outlineRemovals(parts []mod.DashboardItem) []string {
	commands := make([]string, len(parts))
	counts := make(map[string]int)
	for i, item := range parts {
		commands[i] = outlineRemoval(item)
		counts[commands[i]]++
	}
	for i, cmd := range commands {
		// Removable items are leaves. An only child has a parent immediately
		// before it and no following sibling at its own depth.
		depth := parts[i].Depth
		first := i == 0 || parts[i-1].Depth < depth
		last := i+1 == len(parts) || parts[i+1].Depth < depth
		if counts[cmd] != 1 || first && last {
			commands[i] = ""
		}
	}
	return commands
}

func (w *workspace) outlineSuggestion() string {
	info := &w.mods.inspection
	if info.selected < 0 || info.selected >= len(info.removals) || info.provider != w.provider() || !info.source.matches(w.selectedMod()) {
		return ""
	}
	if w.bindingEntry(info.source.id, info.source.path, dashboardSchema) == nil {
		return ""
	}
	return info.removals[info.selected]
}

func (w *workspace) stageOutlineRemoval() {
	request := w.outlineSuggestion()
	if request == "" || !w.canPreviewTemplate() {
		return
	}
	ref := w.mods.inspection.source
	entry, err := w.verifiedDashboardSource(ref.id)
	if err != nil || !ref.matches(entry) {
		w.notice = revisionChanged
		return
	}
	selected := w.mods.inspection.selected
	if w.reviseMod(*entry) {
		b := &w.mods.builder
		d := &b.preview.dashboard
		d.tabs, d.selected = outlineTabs(b.preview.entry.View, selected)
		b.instruction.set(request)
	}
}
