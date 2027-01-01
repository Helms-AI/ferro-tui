package studio

func (w *workspace) workflowActions() *contextActions {
	origin := w.active()
	f := w.mods.forms[origin.Mod]
	if f == nil || f.result == "" || !w.canAskAgents() || len(w.agents) == 0 {
		return nil
	}
	brief, err := w.workflowQuestionSource(origin.Mod)
	if err != nil {
		return nil
	}
	actions := &contextActions{}
	add := func(label, prompt string) {
		actions.options = append(actions.options, option{label, "Review", func() {
			if w.menu != "Commands" || w.mods.contextActions != actions {
				return
			}
			if w.active() != origin || origin.Mod != brief.id || !w.canAskAgents() || w.confirm != nil || w.busy != "" || w.chat.waiting || len(w.chat.queue) > 0 {
				w.notice = "Workspace changed · Reopen commands"
				return
			}
			current, err := w.workflowQuestionSource(brief.id)
			if err != nil || current != brief {
				w.notice = "Workflow changed · Render and reopen commands"
				return
			}
			selected, err := w.questionTargets(nil)
			if err != nil {
				w.notice = err.Error()
				return
			}
			w.openQuestionEditor(selected, &brief, prompt)
		}})
	}
	add("Plan a mission from workflow", missionBrief+workflowObjective)
	if brief.reviewQuestion != "" {
		add("Review workflow question", brief.reviewQuestion)
	}
	return actions
}
