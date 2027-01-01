package studio

// Task titles are data. Pass the exact row to the comparison editor without
// interpolating it into Chat text, where mentions could resolve as files.
func (w *workspace) askAboutSelection(s taskSelection, filter string, choice int) {
	w.stageTaskComparison(taskReturn{target: s, filter: filter, choice: choice}, "", func() (questionSnapshot, error) { return w.questionSource(s.board.id, s.row.Title) })
}

func (w *workspace) askAboutTaskView(prompt string) {
	s := w.mods.taskTarget
	if s.marks == 0 && len(w.options()) == 0 {
		w.notice = "No matching tasks"
		return
	}
	filter := w.query.text()
	w.stageTaskComparison(taskReturn{target: s, filter: filter, choice: w.choice}, prompt, func() (questionSnapshot, error) { return w.selectedTaskSource(s.board.id, s.query(filter)) })
}

func (w *workspace) stageTaskComparison(back taskReturn, prompt string, capture func() (questionSnapshot, error)) {
	s := back.target
	if !w.canAskAboutTasks(s) {
		w.notice = "Check the task pane and built-in Comparison in F5"
		return
	}
	if w.busy != "" || w.confirm != nil || w.chat.waiting || len(w.chat.queue) > 0 {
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
	w.openQuestionEditor(selected, &source, prompt)
	if w.menu == "Ask agents" {
		w.parallel.form.taskBack = &back
	}
}

func (w *workspace) taskOriginCurrent(s taskSelection) bool {
	if s.boundPane != "" {
		return w.active().Pane == s.boundPane && s.board.matches(w.boundDashboard(w.active()))
	}
	if s.fromChat {
		return w.active().Pane == "chat" && !w.binding(w.active()).active()
	}
	return s.board.matches(w.dashboardEntry(w.active()))
}

// A bound task list may offer only its reviewed rows. Generic pane
// context stays unavailable, including an underlying Chat draft.
func (w *workspace) canAskAboutTasks(s taskSelection) bool {
	return !w.prefs.Panes["agent"].active() && w.taskOriginCurrent(s)
}

func (w *workspace) comparisonAvailable(f comparisonForm) bool {
	if f.linkedReview != nil {
		// currentQuestionSource has already rechecked the dashboard and selection.
		return !w.prefs.Panes["agent"].active()
	}
	if f.taskBack != nil {
		return w.canAskAboutTasks(f.taskBack.target)
	}
	return w.canAskAgents()
}
