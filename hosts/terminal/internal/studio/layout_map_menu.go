package studio

import (
	"fmt"
	"github.com/gdamore/tcell/v2"
)

const layoutMapMenu = "Layout preview"

type layoutMapSelection struct {
	name, filter, request string
	fromPicker            bool
}

func (w *workspace) previewLayoutRequest(text string) bool {
	name, matched, err := parseLayoutPreview(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if _, ok := w.prefs.Layouts[name]; !ok {
		w.notice = "Unknown layout · Try “Show my layouts”"
		return true
	}
	w.menuAt(layoutMapMenu)
	w.layoutMap = layoutMapSelection{name: name}
	return true
}

func (w *workspace) previewLayoutChoice() {
	rows := w.options()
	if w.choice < 0 || w.choice >= len(rows) {
		return
	}
	selection := layoutMapSelection{name: rows[w.choice].label, filter: w.query.text(), request: w.layoutMap.request, fromPicker: true}
	w.menuAt(layoutMapMenu)
	w.layoutMap = selection
}

func (w *workspace) restoreLayoutPicker() {
	previous := w.layoutMap
	w.menuAt(savedLayoutsMenu)
	w.layoutMap.request = previous.request
	w.query.set(previous.filter)
	for i, row := range w.options() {
		if row.label == previous.name {
			w.choice = i
			break
		}
	}
}

func (w *workspace) mapKey(key tcell.Key) {
	layout, ok := w.prefs.Layouts[w.layoutMap.name]
	if !ok {
		return
	}
	count := len(layout.leaves())
	switch key {
	case tcell.KeyTab, tcell.KeyDown, tcell.KeyRight:
		w.choice = (w.choice + 1) % count
	case tcell.KeyBacktab, tcell.KeyUp, tcell.KeyLeft:
		w.choice = (w.choice + count - 1) % count
	}
}

func (w *workspace) paintLayoutMap(p painter) {
	r := w.frame.area
	layout, ok := w.prefs.Layouts[w.layoutMap.name]
	if !ok {
		p.line(r, 0, "Layout unavailable", p.Warning, p.Canvas, false)
		return
	}
	count := len(layout.leaves())
	index := min(count-1, max(0, w.choice))
	p.line(r, 0, fmt.Sprintf("Layout preview · %d / %d", index+1, count), p.Text, p.Canvas, true)
	names := wrap(w.layoutMap.name, r.w-4)
	for i, name := range names {
		p.line(r, 1+i, name, p.Muted, p.Canvas, false)
	}
	offset := len(names) + 2
	drawLayoutMap(p, rect{r.x, r.y + offset, r.w, r.h - offset}, layout, index)
}
