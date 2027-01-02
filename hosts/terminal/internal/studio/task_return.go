package studio

type taskReturn struct {
	target taskSelection
	filter string
	choice int
}

// Rebuild the rows so selections always use fresh dashboard callbacks.
func (w *workspace) restoreTaskList(back *taskReturn) bool {
	if back == nil {
		return false
	}
	s := back.target
	if !w.taskOriginCurrent(s) {
		w.notice = "Task pane changed · Open tasks again"
		return false
	}
	e := w.taskBoard(s)
	if e == nil {
		return false
	}
	w.openTaskList(e, s.fromChat, s.scope, s.boardQuery)
	if w.menu != taskListMenu {
		return false
	}
	w.mods.taskTarget.marks = s.marks
	w.mods.taskTarget.priorSearch = s.priorSearch
	w.query.set(back.filter)
	w.choice = max(0, min(back.choice, len(w.options())-1))
	return true
}
