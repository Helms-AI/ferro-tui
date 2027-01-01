package studio

import (
	"slices"

	"github.com/gdamore/tcell/v2"
)

func (w *workspace) reviewingMarks() bool {
	return w.markingLibrary() && len(w.mods.launcher.review) > 0
}

// Retain the original callbacks and source checks, including for hidden rows.
func (w *workspace) markedOptions() []option {
	l := &w.mods.launcher
	rows := make([]option, 0, len(l.marked))
	for _, ref := range l.marked {
		i := slices.Index(w.mods.library, ref)
		if i < 0 || i >= len(w.mods.librarySearch.rows) {
			return nil
		}
		row := w.mods.librarySearch.rows[i]
		row.label = ref.name
		rows = append(rows, row)
	}
	return rows
}

func (w *workspace) reviewMark(index int) {
	l := &w.mods.launcher
	if index < 0 || index >= len(l.marked) {
		return
	}
	if len(l.review) == 0 {
		l.review = w.markedOptions()
		if len(l.review) == 0 {
			w.notice = "Selection changed · reopen the picker"
			return
		}
		l.back = w.choice
	}
	w.choice = index
}

func (w *workspace) markOrderKey(key tcell.Key) bool {
	if !w.markingLibrary() {
		return false
	}
	l := &w.mods.launcher
	if len(l.review) == 0 {
		if key != tcell.KeyCtrlR || len(l.marked) == 0 {
			return false
		}
		w.reviewMark(0)
		return true
	}
	if key == tcell.KeyEscape || key == tcell.KeyCtrlR {
		l.review, w.choice = nil, l.back
		return true
	}
	i := w.choice
	if i < 0 || i >= len(l.marked) {
		return true
	}
	switch key {
	case tcell.KeyLeft, tcell.KeyRight:
		j := i + 1
		if key == tcell.KeyLeft {
			j = i - 1
		}
		if j >= 0 && j < len(l.marked) {
			l.marked[i], l.marked[j] = l.marked[j], l.marked[i]
			l.review[i], l.review[j] = l.review[j], l.review[i]
			w.choice = j
			w.notice = ""
		}
	case tcell.KeyTab:
		search := &w.mods.librarySearch
		ref := l.marked[i]
		j := slices.Index(w.mods.library, ref)
		if j < 0 || j >= len(search.rows) {
			return true
		}
		w.notice = ""
		l.marked = slices.Delete(l.marked, i, i+1)
		l.review = slices.Delete(l.review, i, i+1)
		search.rows[j].label = ref.name
		if k := slices.Index(search.indices, j); k >= 0 {
			search.matches[k].label = ref.name
		}
		w.choice = min(i, len(l.marked)-1)
		if len(l.marked) == 0 {
			l.review, w.choice = nil, l.back
		}
	default:
		return false
	}
	return true
}
