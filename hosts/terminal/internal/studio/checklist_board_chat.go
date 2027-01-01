package studio

import (
	"errors"
	"regexp"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var checklistStart = regexp.MustCompile(`(?i)^(?:please +)?turn +(?:this|the +last) +checklist +into +a +project +board\b`)
var errChecklistTitle = errors.New("Try “Turn this checklist into a project board called Checkout”")

func parseChecklistBoard(text string) (string, bool, error) {
	return parseReplyDesign(text, checklistStart, "Project board", errChecklistTitle)
}

func (w *workspace) buildChecklistBoard(text string) bool {
	title, matched, err := parseChecklistBoard(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.menu != "" || w.active().Pane != "chat" || !w.canPreviewTemplate() {
		return true
	}
	n := len(w.history)
	if n < 2 || !completedExchange(&w.history[n-2], &w.history[n-1]) {
		w.notice = "Finish a Chat exchange with a checklist first"
		return true
	}
	tasks, err := checklistTasks(w.history[n-1].body)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	m, err := mod.ProjectBoardWithTasks(title, tasks)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.previewDashboardTemplate(m) {
		w.draft.set("")
	}
	return true
}
