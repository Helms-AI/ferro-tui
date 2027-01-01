package studio

const dependencyDepthLimit = 12

func (w *workspace) selectedDependency(rows []option) (libraryRef, bool) {
	d := w.mods.dependencies
	if d == nil || w.choice < 0 || w.choice >= len(rows) {
		return libraryRef{}, false
	}
	child, ok := d.children[rows[w.choice].label]
	return child, ok
}

// Follow only an edge that resolved when this list opened. Unlike navigation
// in the dashboard itself this never activates the target or reads its output.
func (w *workspace) followDependency() {
	child, ok := w.selectedDependency(w.options())
	if !ok {
		return
	}
	d := w.mods.dependencies
	if w.dependencyOwner(d.owner) == nil {
		return
	}
	depth := 0
	for p := d; p != nil; p = p.parent {
		if p.owner.id == child.id {
			w.notice = "Already in this path · Esc to go back"
			return
		}
		depth++
	}
	if depth >= dependencyDepthLimit {
		w.notice = "Path limit reached · Start a new dependency search"
		return
	}
	e := w.bindingEntry(child.id, child.path, dashboardSchema)
	if e == nil || !child.matches(e) || !e.Current() {
		w.notice = "Linked dashboard changed · Check dependencies again"
		return
	}
	d.query, d.choice = w.query.text(), w.choice
	w.showDependencies(e)
	w.mods.dependencies.parent = d
}
