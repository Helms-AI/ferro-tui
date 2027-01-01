package studio

func (w *workspace) selectedRepair(rows []option) (linkRepair, bool) {
	d := w.mods.dependencies
	if d == nil || w.choice < 0 || w.choice >= len(rows) {
		return linkRepair{}, false
	}
	r, ok := d.repairs[rows[w.choice].label]
	return r, ok
}

func (w *workspace) repairDependency() {
	r, ok := w.selectedRepair(w.options())
	if !ok {
		return
	}
	back := w.mods.dependencies
	back.query, back.choice = w.query.text(), w.choice
	w.chooseReplacement(r)
	if w.menu == replacementMenu {
		w.mods.dependencies = back
	}
}
