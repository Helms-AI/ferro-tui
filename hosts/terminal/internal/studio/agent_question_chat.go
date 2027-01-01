package studio

import "slices"

// Named comparisons only stage a question. The existing recipient editor
// and host review own file resolution, approval and dispatch.
func (w *workspace) stageAgentQuestion(text string) bool {
	names, workflow, q, matched, err := parseWorkflowQuestion(text)
	if !matched {
		names, q, matched, err = parseAgentQuestion(text)
	}
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.menu != "" || w.active().Pane != "chat" || w.confirm != nil || !w.canAskAgents() {
		w.notice = "Open the built-in Chat and Comparison panes first"
		return true
	}
	if w.busy != "" || w.chat.waiting || len(w.chat.queue) > 0 {
		w.notice = "Finish pending Chat requests first"
		return true
	}
	selected, err := w.questionTargets(names)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if workflow != "" {
		source, err := w.workflowQuestionSource(workflow)
		if err != nil {
			w.notice = err.Error()
			return true
		}
		w.parallel.form = comparisonForm{context: contextItem{source.label, source.body}, workflow: &source}
		w.menuAt("Ask agents")
	} else {
		w.askAgents()
	}
	if w.menu == "Ask agents" {
		f := &w.parallel.form
		f.selected = selected
		f.include = f.workflow != nil
		f.original = w.draft.text()
		f.roster = slices.Clone(w.agents)
		w.query.set(q)
	}
	return true
}

func (w *workspace) currentQuestionWorkflow(f comparisonForm) bool {
	if f.workflow == nil || !f.include {
		return true
	}
	current, err := w.workflowQuestionSource(f.workflow.id)
	if err != nil || current != *f.workflow {
		w.notice = "Workflow changed · Review the result and ask again"
		return false
	}
	return true
}
