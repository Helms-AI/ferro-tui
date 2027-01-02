package studio

import (
	"fmt"
	"maps"
	"slices"
)

const savedLayoutsMenu = "Saved layouts"

func (w *workspace) openLayoutRequest(text string) bool {
	name, matched, err := parseLayoutOpen(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if name == "" {
		w.menuAt(savedLayoutsMenu)
		w.layoutMap.request = w.draft.text()
		return true
	}
	w.switchSavedLayout(name, w.draft.text())
	return true
}

func (w *workspace) layoutChoices() []option {
	rows := make([]option, 0, len(w.prefs.Layouts))
	request := w.layoutMap.request
	for _, name := range slices.Sorted(maps.Keys(w.prefs.Layouts)) {
		layout := w.prefs.Layouts[name]
		detail := "1 pane"
		if count := len(layout.leaves()); count > 1 {
			detail = fmt.Sprintf("%d panes", count)
		}
		if w.name == name {
			detail = "Current"
		}
		rows = append(rows, option{name, detail, func() { w.switchSavedLayout(name, request) }})
	}
	return rows
}
