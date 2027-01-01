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

type handoffRequest struct {
	board, workflow string
	scope           mod.TaskScope
}

var handoffDesign = regexp.MustCompile(`(?i)^` + sectionTitlePattern + ` +using +workflow +` + sectionTitlePattern + `$`)

func parseTaskHandoff(text string) (handoffRequest, bool, error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	if !handoffStart.MatchString(text) {
		return handoffRequest{}, false, nil
	}
	prefix := handoffSource.FindStringSubmatch(text)
	if prefix == nil || clean(text) != text {
		return handoffRequest{}, true, errHandoffSource
	}
	req := handoffRequest{scope: taskScopeFor(prefix[1])}
	if pair := handoffDesign.FindStringSubmatch(text[len(prefix[0]):]); pair != nil {
		board, validBoard := taskQuestionName(pair[1])
		workflow, validWorkflow := taskQuestionName(pair[2])
		if !validBoard || !validWorkflow {
			return handoffRequest{}, true, errHandoffSource
		}
		req.board, req.workflow = board, workflow
		return req, true, nil
	}
	board, err := boardBrowserTarget(text, prefix[0], errHandoffSource)
	if err != nil {
		return handoffRequest{}, true, err
	}
	req.board = board
	return req, true, nil
}

func (w *workspace) draftTaskHandoff(board mod.Manifest, req handoffRequest) (mod.Manifest, error) {
	if req.workflow == "" {
		return board.TaskHandoff(req.scope)
	}
	workflow, err := w.verifiedWorkflowSource(req.workflow)
	if err != nil {
		return mod.Manifest{}, err
	}
	return board.TaskHandoffWith(req.scope, *workflow)
}

// The handoff is an independent form draft. Source permissions, chat data
// and the original board identity stay out of the saved workflow.
func (w *workspace) buildTaskHandoff(text string) bool {
	req, matched, err := parseTaskHandoff(text)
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
	source, err := w.verifiedDashboardSource(req.board)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.mods.catalogIndex().duplicatePaths[source.Path] {
		w.notice = "Multiple Mods share this file · Check F9"
		return true
	}
	draft, err := w.draftTaskHandoff(source.Manifest, req)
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
	if target.marks == 0 && len(w.options()) == 0 {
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
	form, err := board.Manifest.TaskViewHandoff(target.query(w.query.text()))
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
