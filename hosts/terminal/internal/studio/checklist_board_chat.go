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
	tasks, err := checklistTasks(w.history[n-1].body)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if existing {
		w.previewChecklistAppend(title, tasks)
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

// Build the whole revision separately. A failed import must leave Chat
// editable without opening an unchanged board or clearing the request.
func (w *workspace) previewChecklistAppend(name string, tasks []mod.TaskSnapshot) {
	e, err := w.verifiedDashboardSource(name)
	if err != nil {
		w.notice = err.Error()
		return
	}
	if w.mods.catalogIndex().duplicatePaths[e.Path] {
		w.notice = "Multiple Mods share this file · Check F9"
		return
	}
	var history mod.Draft
	if err := history.Push(revisionManifest(*e)); err != nil {
		w.notice = err.Error()
		return
	}
	if err := history.AddChecklist(tasks); err != nil {
		w.notice = err.Error()
		return
	}
	if !w.reviseMod(*e) {
		return
	}
	b := &w.mods.builder
	b.history = history
	next, _ := history.Current()
	b.showRevision(w.draft.text(), next)
	b.revealTask(next, tasks[0].Title)
	b.turns[len(b.turns)-1].result = "Tasks added · " + strconv.Itoa(len(tasks))
	w.draft.set("")
}
