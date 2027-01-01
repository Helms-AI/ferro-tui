package studio

import "slices"

// Named comparisons only stage a question. The existing recipient editor
// and host review own file resolution, approval and dispatch.
func (w *workspace) stageAgentQuestion(text string) bool {
	names, q, matched, err := parseAgentQuestion(text)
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
	w.askAgents()
	if w.menu == "Ask agents" {
		f := &w.parallel.form
		f.selected = selected
		f.include = false
		f.original = w.draft.text()
		f.roster = slices.Clone(w.agents)
		w.query.set(q)
	}
	return true
}
