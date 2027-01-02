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
	add := func(label string, open func(map[string]bool, *questionSnapshot)) {
		actions.options = append(actions.options, option{label, "Review", func() {
			if w.menu != "Commands" || w.mods.contextActions != actions {
				return
			}
			if w.active() != origin || origin.Mod != brief.id || !w.canAskAgents() || w.confirm != nil || w.busy != "" || w.chat.waiting || len(w.chat.queue) > 0 {
				w.notice = "Workspace changed · Reopen commands"
				return
			}
			selected, ok := w.workflowRecipients(brief)
			if !ok {
				return
			}
			open(selected, &brief)
		}})
	}
	add("Plan a mission from workflow", func(selected map[string]bool, source *questionSnapshot) {
		w.openQuestionEditor(selected, source, missionBrief+workflowObjective)
	})
	if brief.reviewQuestion != "" {
		add("Review workflow question", w.openWorkflowReview)
	}
	return actions
}

func (w *workspace) openWorkflowReview(selected map[string]bool, brief *questionSnapshot) {
	w.openQuestionEditor(selected, brief, brief.reviewQuestion)
	if w.menu == "Ask agents" && w.parallel.form.source == brief {
		w.parallel.form.reviewOrigin = &libraryRef{id: brief.id, path: brief.path, digest: brief.digest}
	}
}

func (w *workspace) workflowRecipients(brief questionSnapshot) (map[string]bool, bool) {
	current, err := w.workflowQuestionSource(brief.id)
	if err != nil || current != brief {
		w.notice = "Workflow changed · Render and reopen commands"
		return nil, false
	}
	selected, err := w.questionTargets(nil)
	if err != nil {
		w.notice = err.Error()
		return nil, false
	}
	return selected, true
}
