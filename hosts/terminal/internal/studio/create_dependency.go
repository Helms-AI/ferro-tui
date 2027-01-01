package studio

// Only offer creation when a normal save can produce the exact target ID.
func (r linkRepair) canCreate() bool {
	return r.status == "Missing" && r.broken.id != "mod" && modID(r.broken.id) == r.broken.id
}

func (w *workspace) missingDependencyCurrent(r linkRepair) bool {
	d := w.mods.dependencies
	if d == nil || d.owner != r.source || w.dependencyOwner(d) == nil {
		return false
	}
	target, status := w.repairTarget(d.owner.id, r.broken)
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
	back := w.mods.dependencies
	back.query, back.choice = w.query.text(), w.choice
	w.pickStarter(r.broken.id, r.broken.dashboard, &r)
	if w.menu == starterMenu || w.menu == dashboardStarterMenu {
		w.mods.dependencies = back
	}
}
