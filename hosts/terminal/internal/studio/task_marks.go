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
}

func (w *workspace) taskListHint(cols int) string {
	s := w.mods.taskTarget
	hint := "^T Mark"
	if s.marks != 0 {
		hint = fmt.Sprintf("%d marked · ^T Toggle", s.marks.Count())
		if width(hint)+width(string(s.scope))+3 > cols {
			hint = fmt.Sprintf("%d marked · ^T", s.marks.Count())
		}
	}
	if s.scope != "" {
		return string(s.scope) + " · " + hint
	}
	return hint
}
