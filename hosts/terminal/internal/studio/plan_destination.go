package studio

func (w *workspace) choosePlanDestination(p *planPicker) {
	if !w.currentPlans(p) {
		return
	}
	if len(p.marked) == 0 {
		w.notice = "Mark tasks with Ctrl+T first"
		return
	}
	refs := w.dashboardSnapshot()
	if len(refs) == 0 {
		w.notice = "No saved dashboards · Enter previews a new board"
		return
	}
	p.filter, p.choice = w.query.text(), w.choice
	w.menuAt(boardChoiceMenu)
	w.mods.library = refs
	w.mods.plans = p
	w.mods.libraryChoice = func(ref libraryRef) {
		if w.menu != boardChoiceMenu || w.mods.plans != p || !w.currentPlans(p) {
			return
		}
		w.addChecklistPreview(ref, p.marked, "Add selected agent tasks")
	}
}

func (w *workspace) returnToPlans(p *planPicker) {
	if !w.currentPlans(p) {
		w.dismissMenuTo("")
		return
	}
	w.menuAt(planPickerMenu)
	w.mods.plans = p
	w.query.set(p.filter)
	w.choice = p.choice
}

func (w *workspace) hasPlanDestination() bool {
	return w.availablePaneCounts()[dashboardSchema] > 0
}
