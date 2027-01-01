package studio

import "path/filepath"

const modProblem = "Mod problem"

// Keep the diagnostic ahead of long paths and independent of the activity log.
func (w *workspace) drawModProblem(p painter, r rect) {
	e := w.selectedMod()
	if e == nil {
		p.line(r, 0, "Mod no longer registered", p.Muted, p.Canvas, false)
		return
	}
	if e.Problem == "" {
		p.line(r, 0, "Problem resolved", p.Text, p.Canvas, false)
		return
	}
	p.line(r, 0, "Mod paused", p.Warning, p.Canvas, true)
	var rows []line
	for _, s := range wrap(e.Problem, r.w-4) {
		rows = append(rows, line{s, p.Text, false})
	}
	path := clean(e.Path)
	if width(path) > r.w-4 {
		dir, file := filepath.Split(path)
		if dir != "" && file != "" {
			path = dir + "\n" + file
		}
	}
	for _, s := range wrap(path, r.w-4) {
		rows = append(rows, line{s, p.Muted, false})
	}
	w.scroll = p.lines(rect{r.x, r.y + 2, r.w, r.h - 2}, rows, w.scroll, false)
}
