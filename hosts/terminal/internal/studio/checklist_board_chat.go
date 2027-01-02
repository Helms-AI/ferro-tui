package studio

import (
	"errors"
	"regexp"
	"strconv"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var checklistStart = regexp.MustCompile(`(?i)^(?:please +)?turn +(?:this|the +last) +checklist +into +a +project +board\b`)
var errChecklistTitle = errors.New("Try “Turn this checklist into a project board called Checkout”")

func parseChecklistBoard(text string) (string, bool, error) {
	return parseReplyDesign(text, checklistStart, "Project board", errChecklistTitle)
}

func (w *workspace) buildChecklistBoard(text string) bool {
	title, matched, err := parseChecklistBoard(text)
	existing := !matched
	if existing {
		title, matched, err = parseChecklistAppend(text)
	}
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
	if w.previewChecklist(title, w.history[n-1].body, existing) {
		w.draft.set("")
	}
	return true
}

func (w *workspace) previewChecklist(title, body string, existing bool) bool {
	tasks, err := checklistTasks(body)
	if err != nil {
		w.notice = err.Error()
		return false
	}
	if existing {
		w.previewChecklistAppend(title, tasks)
		return false
	}
	m, err := mod.ProjectBoardWithTasks(title, tasks)
	if err != nil {
		w.notice = err.Error()
		return false
	}
	return w.previewDashboardTemplate(m)
}

func (w *workspace) previewChecklistAppend(name string, tasks []mod.TaskSnapshot) {
	target, ok := w.replyBoard(name)
	if !ok {
		return
	}
	if w.addChecklistPreview(target, tasks, w.draft.text()) {
		w.draft.set("")
	}
}
func (w *workspace) addChecklistPreview(target libraryRef, tasks []mod.TaskSnapshot, request string) bool {
	b := w.previewBoardChange(target, request, func(d *mod.Draft) error { return d.AddChecklist(tasks) })
	if b == nil {
		return false
	}
	b.revealTask(b.preview.entry.Manifest, tasks[0].Title)
	b.turns[len(b.turns)-1].result = "Tasks added · " + strconv.Itoa(len(tasks))
	return true
}
