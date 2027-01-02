package studio

import (
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

type comparisonQuestion struct {
	workflowReview          bool
	names                   []string
	source, title, question string
	scope                   mod.TaskScope
}

// Both Chat and the follow-up editor must keep the same requests local.
func parseComparisonQuestion(text string) (q comparisonQuestion, matched bool, err error) {
	if q, matched, err := parseWorkflowReview(text); matched {
		return q, true, err
	}
	if q, matched, err := parseMission(text); matched {
		return q, true, err
	}
	q.names, q.source, q.title, q.question, matched, err = parseTaskQuestion(text)
	if !matched {
		q.names, q.source, q.question, q.scope, matched, err = parseScopedTaskQuestion(text)
	}
	if !matched {
		q.names, q.source, q.question, matched, err = parseWorkflowQuestion(text)
	}
	if !matched {
		q.names, q.question, matched, err = parseAgentQuestion(text)
	}
	return q, matched, err
}

// Named comparisons only stage a question. The existing recipient editor
// and host review own file resolution, approval and dispatch.
func (w *workspace) stageAgentQuestion(text string) bool {
	intent, matched, err := parseComparisonQuestion(text)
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
	selected, err := w.questionTargets(intent.names)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	var snapshot *questionSnapshot
	if intent.source != "" {
		source, err := w.captureQuestionSource(intent.source, intent.title, intent.scope)
		if err != nil {
			w.notice = err.Error()
			return true
		}
		if intent.workflowReview {
			if source.reviewQuestion == "" {
				w.notice = "Set a review question in the workflow editor first"
				return true
			}
			w.openWorkflowReview(selected, &source)
			return true
		}
		snapshot = &source
	}
	w.openQuestionEditor(selected, snapshot, intent.question)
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
		if w.active().Pane == "chat" && !w.binding(w.active()).active() && (source == nil || source.component == 0) {
			f.original = w.draft.text()
		}
		f.roster = slices.Clone(w.agents)
		w.query.set(q)
	}
}

func (w *workspace) currentQuestionSource(f comparisonForm) bool {
	if f.draftReview != nil {
		return w.currentDraftReview(f.draftReview)
	}
	if f.linkedReview != nil && !w.currentWorkflowLink(*f.linkedReview) {
		w.notice = "Dashboard changed · Review the link again"
		return false
	}
	if f.source == nil || !f.include {
		// Excluding the rendered data does not detach a Mod-authored prompt.
		if origin := f.reviewOrigin; origin != nil {
			current, err := w.verifiedWorkflowSource(origin.id)
			if err != nil || !origin.matches(current) {
				w.notice = "Workflow changed · Reopen the review question"
				return false
			}
		}
		return true
	}
	if f.source.component != 0 {
		return w.currentComponent(*f.source)
	}
	if f.source.taskView {
		current, err := w.selectedTaskSource(f.source.id, mod.TaskQuery{Scope: f.source.scope, Filter: f.source.filter, Marked: f.source.marks})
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
