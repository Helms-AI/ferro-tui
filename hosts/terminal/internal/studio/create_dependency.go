package studio

// Only offer creation when a normal save can produce the exact target ID.
func (r linkRepair) canCreate() bool {
	return r.status == "Missing" && r.broken.id != "mod" && modID(r.broken.id) == r.broken.id
}

func (w *workspace) missingDependencyCurrent(r linkRepair) bool {
	if w.dependencyOwner(r.source) == nil {
		return false
	}
	target, status := w.repairTarget(r.source.id, r.broken)
	if target != nil || status != r.status || r.provider != w.provider() {
		w.notice = "Links changed · Check dependencies again"
		return false
	}
	return true
}

func (w *workspace) createDependency() {
	r, ok := w.selectedRepair(w.options())
	if !ok || !r.canCreate() || !w.missingDependencyCurrent(r) {
		return
	}
	if r.broken.dashboard && !r.broken.metrics {
		e := w.bindingEntry(r.source.id, r.source.path, dashboardSchema)
		r = w.missingReference(e, r.from)
		if !r.canCreate() {
			return
		}
	}
	back := w.mods.dependencies
	back.query, back.choice = w.query.text(), w.choice
	w.pickStarter(r.broken.id, r.broken.dashboard, &r)
	if w.menu == starterMenu || w.menu == dashboardStarterMenu {
		w.mods.dependencies = back
	}
}
