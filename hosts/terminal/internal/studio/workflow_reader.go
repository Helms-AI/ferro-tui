package studio

import (
	"sort"

	"github.com/gdamore/tcell/v2"
)

// A reader belongs to one picker source. Cache only the current width.
type workflowReader struct {
	source            string
	rows              []formattedRow
	cols, height, top int
	line, cell        int
}

func (r *workflowReader) draw(p painter, area rect, marked bool) {
	label, mark := "Not marked", "[ ]"
	if marked {
		label, mark = "Marked", "[x]"
	}
	heading := "Your prompt · " + label
	if width(heading) > area.w-4 {
		heading = "Your prompt " + mark
	}
	p.line(area, 0, heading, p.Text, p.Canvas, true)
	if area.h < 2 || area.w < 6 {
		return
	}
	if r.cols != area.w-4 {
		r.cols = area.w - 4
		flow := textFlow{cols: r.cols}
		flow.plain(r.source)
		r.rows = flow.rows
	}
	r.height = area.h - 1
	// Keep the original cell anchor across repeated resizes. A wider line
	// can start well before that cell, which must not shift the next reflow.
	r.top = sort.Search(len(r.rows), func(i int) bool {
		row := r.rows[i]
		return row.line > r.line || row.line == r.line && row.cell > r.cell
	}) - 1
	r.top = p.formatted(rect{area.x, area.y + 1, area.w, r.height}, r.rows, r.top)
}

func (r *workflowReader) move(key tcell.Key) {
	if len(r.rows) == 0 {
		return
	}
	limit := max(0, len(r.rows)-r.height)
	page := max(1, r.height-1)
	switch key {
	case tcell.KeyUp:
		r.top--
	case tcell.KeyDown:
		r.top++
	case tcell.KeyPgUp:
		r.top -= page
	case tcell.KeyPgDn:
		r.top += page
	case tcell.KeyHome:
		r.top = 0
	case tcell.KeyEnd:
		r.top = limit
	default:
		return
	}
	r.top = max(0, min(limit, r.top))
	row := r.rows[r.top]
	r.line, r.cell = row.line, row.cell
}
