package studio

import (
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Named comparisons only stage a question. The existing recipient editor
// and host review own file resolution, approval and dispatch.
func (w *workspace) stageAgentQuestion(text string) bool {
	names, sourceName, title, q, matched, err := parseTaskQuestion(text)
	var scope mod.TaskScope
	if !matched {
		names, sourceName, q, scope, matched, err = parseScopedTaskQuestion(text)
	}
	if !matched {
		names, sourceName, q, matched, err = parseWorkflowQuestion(text)
	}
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
	var snapshot *questionSnapshot
	if sourceName != "" {
		source, err := w.captureQuestionSource(sourceName, title, scope)
		if err != nil {
			w.notice = err.Error()
			return true
		}
		snapshot = &source
	}
	w.openQuestionEditor(selected, snapshot, q)
	return true
}

func (w *workspace) openQuestionEditor(selected map[string]bool, source *questionSnapshot, q string) {
	if source != nil {
		w.parallel.form = comparisonForm{context: contextItem{source.label, source.body}, source: source}
		w.menuAt("Ask agents")
	} else {
		w.askAgents()
	}
	if w.menu == "Ask agents" {
		f := &w.parallel.form
		f.selected = selected
		f.include = f.source != nil
		if w.active().Pane == "chat" && (source == nil || source.component == 0) {
			f.original = w.draft.text()
		}
		f.roster = slices.Clone(w.agents)
		w.query.set(q)
	}
}

func (w *workspace) currentQuestionSource(f comparisonForm) bool {
	if f.source == nil || !f.include {
		return true
	}
	if f.source.component != 0 {
		return w.currentComponent(*f.source)
	}
	if f.source.taskView {
		current, err := w.taskViewSource(f.source.id, f.source.scope, f.source.filter)
		if err != nil || current != *f.source {
			w.notice = "Dashboard changed · Review matching tasks again"
			return false
		}
		return true
	}
	current, err := w.captureQuestionSource(f.source.id, f.source.task, f.source.scope)
	if err != nil || current != *f.source {
		w.notice = "Workflow changed · Review the result and ask again"
		if f.source.scope != "" {
			w.notice = "Dashboard changed · Review " + strings.ToLower(string(f.source.scope)) + " and ask again"
		} else if f.source.task != "" {
			w.notice = "Dashboard changed · Review the task and ask again"
		}
		return false
	}
	return true
}
