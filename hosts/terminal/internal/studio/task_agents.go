package studio

// Task titles are data. Pass the exact row to the comparison editor without
// interpolating it into Chat text, where mentions could resolve as files.
func (w *workspace) askAboutSelection(s taskSelection) {
	if !w.taskOriginCurrent(s) || !w.canAskAgents() || w.busy != "" || w.confirm != nil || w.chat.waiting || len(w.chat.queue) > 0 {
		w.notice = "Finish pending work and open tasks again"
		return
	}
	selected, err := w.questionTargets(nil)
	if err != nil {
		w.notice = err.Error()
		return
	}
	source, err := w.questionSource(s.board.id, s.row.Title)
	if err != nil || source.id != s.board.id || source.path != s.board.path || source.digest != s.board.digest || w.mods.catalogIndex().duplicatePaths[source.path] || w.draft.text() != s.draft {
		w.notice = "Dashboard or draft changed · Open tasks again"
		return
	}
	w.openQuestionEditor(selected, &source, "")
}

func (w *workspace) taskOriginCurrent(s taskSelection) bool {
	if s.fromChat {
		return w.active().Pane == "chat"
	}
	return s.board.matches(w.dashboardEntry(w.active()))
}
