package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

func (w *workspace) canAskOutline() bool {
	info := &w.mods.inspection
	if !w.canAskAgents() || w.busy != "" || w.confirm != nil || w.chat.waiting || len(w.chat.queue) != 0 ||
		info.provider != w.provider() || !info.source.matches(w.selectedMod()) ||
		info.selected < 0 || info.selected >= len(info.parts) {
		return false
	}
	if w.outlineContext(info.parts[info.selected]) == "" {
		return false
	}
	_, err := w.questionTargets(nil)
	return err == nil
}

func (w *workspace) askOutline() {
	if !w.canAskOutline() {
		return
	}
	info := &w.mods.inspection
	source := questionSnapshot{id: info.source.id, path: info.source.path, digest: info.source.digest,
		label: "Dashboard component", body: w.outlineContext(info.parts[info.selected]),
		component: info.selected + 1, provider: info.provider}
	if !w.currentComponent(source) {
		return
	}
	selected, err := w.questionTargets(nil)
	if err != nil {
		w.notice = err.Error()
		return
	}
	w.openQuestionEditor(selected, &source, "How does this work? Suggest one improvement.")
}

// A one-based position refers only to the verified version. The host keeps
// the source identity and sends only the reviewed public description.
func (w *workspace) currentComponent(source questionSnapshot) bool {
	e, err := w.verifiedDashboardSource(source.id)
	if err == nil && e.Path == source.path && e.Digest == source.digest && w.provider() == source.provider && !w.mods.catalogIndex().duplicatePaths[e.Path] {
		items, err := mod.DashboardItems(e.Manifest)
		if err == nil && source.component > 0 && source.component <= len(items) && source.body != "" && w.outlineContext(items[source.component-1]) == source.body {
			return true
		}
	}
	w.notice = "Dashboard changed · Inspect the component again"
	return false
}
