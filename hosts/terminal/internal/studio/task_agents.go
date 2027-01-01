package studio

// Task titles are data. Pass the exact row to the comparison editor without
// interpolating it into Chat text, where mentions could resolve as files.
func (w *workspace) askAboutSelection(s taskSelection, filter string, choice int) {
	w.stageTaskComparison(taskReturn{target: s, filter: filter, choice: choice}, func() (questionSnapshot, error) { return w.questionSource(s.board.id, s.row.Title) })
}

func (w *workspace) askAboutTaskView() {
	s := w.mods.taskTarget
	if len(w.options()) == 0 {
		w.notice = "No matching tasks"
		return
	}
	filter := w.query.text()
	w.stageTaskComparison(taskReturn{target: s, filter: filter, choice: w.choice}, func() (questionSnapshot, error) { return w.taskViewSource(s.board.id, s.scope, filter) })
}

func (w *workspace) stageTaskComparison(back taskReturn, capture func() (questionSnapshot, error)) {
	s := back.target
	if !w.taskOriginCurrent(s) || !w.canAskAgents() || w.busy != "" || w.confirm != nil || w.chat.waiting || len(w.chat.queue) > 0 {
		w.notice = "Finish pending work and open tasks again"
		return
	}
	selected, err := w.questionTargets(nil)
	if err != nil {
		w.notice = err.Error()
		return
	}
	source, err := capture()
	if err != nil || source.id != s.board.id || source.path != s.board.path || source.digest != s.board.digest || w.mods.catalogIndex().duplicatePaths[source.path] || w.draft.text() != s.draft {
		w.notice = "Dashboard or draft changed · Open tasks again"
		return
	}
	w.openQuestionEditor(selected, &source, "")
	if w.menu == "Ask agents" {
		w.parallel.form.taskBack = &back
	}
}

func (w *workspace) taskOriginCurrent(s taskSelection) bool {
	if s.fromChat {
		return w.active().Pane == "chat"
	}
	return s.board.matches(w.dashboardEntry(w.active()))
}
