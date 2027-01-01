package studio

import "fmt"

const layoutCheckMenu = "Layout check"

func (w *workspace) inspectLayout(text string) bool {
	name, matched, err := parseLayoutInspect(text)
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
	w.menuAt(layoutCheckMenu)
	w.query.set(name)
	return true
}

func (w *workspace) drawLayoutCheck(p painter, r rect) {
	p.line(r, 0, layoutCheckMenu, p.Text, p.Canvas, true)
	name := w.query.text()
	layout, ok := w.prefs.Layouts[name]
	if !ok {
		p.line(r, 1, "Layout unavailable", p.Warning, p.Canvas, false)
		return
	}
	var rows []line
	add := func(text, tone string) {
		for _, part := range wrap(text, r.w-4) {
			rows = append(rows, line{part, tone, false})
		}
	}
	count := len(layout.leaves())
	label := "1 pane"
	if count != 1 {
		label = fmt.Sprintf("%d panes", count)
	}
	add(name+" · "+label, p.Text)
	warnings := w.layoutWarnings(layout)
	if len(warnings) == 0 {
		add("No issues in the local catalog", p.Muted)
	} else {
		for _, issue := range warnings {
			add(issue, p.Warning)
		}
	}
	add("Open with /load "+name, p.Muted)
	w.scroll = p.lines(rect{r.x, r.y + 1, r.w, r.h - 1}, rows, w.scroll, false)
}
