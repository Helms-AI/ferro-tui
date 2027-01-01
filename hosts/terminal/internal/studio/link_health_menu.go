package studio

const linkHealthMenu = "Broken links"

func (w *workspace) browseBrokenLinks() {
	w.menuAt(linkHealthMenu)
	w.mods.library = w.dashboardsNeedingRepair()
}

func (w *workspace) diagnoseBrokenLink(ref libraryRef) {
	e, err := w.verifiedDashboardSource(ref.id)
	if err != nil || !ref.matches(e) || w.mods.catalogIndex().duplicatePaths[e.Path] {
		w.notice = "Dashboard changed · Recheck links"
		return
	}
	w.mods.path = e.Path
	w.mods.diagnosis = ref
	back := w.captureDiagnosisReturn()
	w.menuAt(diagnosisMenu)
	w.inspectTaskTable(e)
	w.mods.diagnosisBack = back
}
