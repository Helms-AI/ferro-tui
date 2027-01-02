package studio

import (
	"fmt"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Search narrows the picker, while a marked set can span multiple searches.
// The source digest and scope identify the original ordered list.
func (s taskSelection) query(filter string) mod.TaskQuery {
	if s.marks != 0 {
		filter = ""
	}
	return mod.TaskQuery{Scope: s.scope, Filter: filter, Marked: s.marks}
}

func (w *workspace) taskIndex(title string) int {
	for i, row := range w.mods.formChoices {
		if row.label == title {
			return i
		}
	}
	return -1
}

func (w *workspace) markTask() {
	rows := w.options()
	if w.choice < 0 || w.choice >= len(rows) {
		return
	}
	s := &w.mods.taskTarget
	s.marks = s.marks.Toggle(w.taskIndex(rows[w.choice].label))
	w.notice = ""
	if s.priorSearch != nil {
		if s.marks == 0 {
			w.toggleMarkedReview()
			return
		}
		w.choice = max(0, min(w.choice, len(w.options())-1))
	}
}

type taskSearch struct {
	filter string
	choice int
}

func (w *workspace) toggleMarkedReview() {
	s := &w.mods.taskTarget
	w.notice = ""
	if prior := s.priorSearch; prior != nil {
		s.priorSearch = nil
		w.query.set(prior.filter)
		w.choice = max(0, min(prior.choice, len(w.options())-1))
		return
	}
	if s.marks == 0 {
		w.notice = "Mark a task with Ctrl+T first"
		return
	}
	s.priorSearch = &taskSearch{filter: w.query.text(), choice: w.choice}
	w.query.set("")
	w.choice = 0
}

func (w *workspace) taskListHint(cols int) string {
	s := w.mods.taskTarget
	hint := "^T Mark"
	if s.priorSearch != nil {
		hint = fmt.Sprintf("%d marked · ^T Remove · ^G Back", s.marks.Count())
	} else if s.marks != 0 {
		hint = fmt.Sprintf("%d marked · ^T Toggle · ^G View", s.marks.Count())
	}
	if s.scope != "" && width(hint)+width(string(s.scope))+3 <= cols {
		return string(s.scope) + " · " + hint
	}
	return hint
}
