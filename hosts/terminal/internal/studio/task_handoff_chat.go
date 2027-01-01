package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const taskHandoffVerb = `(?i)^(?:please\s+)?(?:create|make|build)\s+(?:a\s+)?handoff\s+from\s+`

var (
	handoffStart     = regexp.MustCompile(taskHandoffVerb + `(?:[\pL-]+\s+)?tasks\b`)
	handoffSource    = regexp.MustCompile(taskHandoffVerb + taskScopePattern + `\s+tasks` + dashboardBrowserTarget)
	errHandoffSource = errors.New("Try “Create a handoff from open tasks on Project board”")
)

func parseTaskHandoff(text string) (board string, scope mod.TaskScope, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	if !handoffStart.MatchString(text) {
		return "", "", false, nil
	}
	prefix := handoffSource.FindStringSubmatch(text)
	if prefix == nil {
		return "", "", true, errHandoffSource
	}
	board, err = boardBrowserTarget(text, prefix[0], errHandoffSource)
	if err != nil {
		return "", "", true, err
	}
	return board, taskScopeFor(prefix[1]), true, nil
}

// The handoff is an independent form draft. Source permissions, chat data
// and the original board identity stay out of the saved workflow.
func (w *workspace) buildTaskHandoff(text string) bool {
	board, scope, matched, err := parseTaskHandoff(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.menu != "" || w.active().Pane != "chat" || w.binding(w.active()).active() || !w.canPreviewTemplate() {
		return true
	}
	source, err := w.verifiedDashboardSource(board)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.mods.catalogIndex().duplicatePaths[source.Path] {
		w.notice = "Multiple Mods share this file · Check F9"
		return true
	}
	draft, err := source.Manifest.TaskHandoff(scope)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if !w.previewFormTemplate(draft) {
		w.notice = "Cannot preview the task handoff"
		return true
	}
	w.draft.set("")
	return true
}

func (w *workspace) handoffTaskView() {
	target := w.mods.taskTarget
	if len(w.options()) == 0 {
		w.notice = "No matching tasks · Check the filter"
		return
	}
	if !w.taskOriginCurrent(target) {
		w.notice = "Task pane changed · Open tasks again"
		return
	}
	board := w.taskBoard(target)
	if board == nil {
		return
	}
	form, err := board.Manifest.TaskViewHandoff(mod.TaskQuery{Scope: target.scope, Filter: w.query.text()})
	if err != nil {
		w.notice = err.Error()
		return
	}
	if !w.previewFormTemplate(form) {
		w.notice = "Cannot preview the task handoff"
		return
	}
	if target.fromChat {
		w.draft.set("")
	}
}
