package studio

import "path/filepath"

// toolsSnapshot carries display data only. The host resolves and authorizes
// the selected command when the user requests it.
type toolsSnapshot struct {
	rows            []option
	selected        int
	program, detail string
}

func (w *workspace) toolsSnapshot() toolsSnapshot {
	if w.tool < 0 || w.tool >= len(w.commands) {
		return toolsSnapshot{}
	}
	c := w.commands[w.tool]
	s := toolsSnapshot{
		rows: make([]option, len(w.commands)), selected: w.tool,
		program: filepath.Base(c.Program), detail: c.Detail,
	}
	for i, command := range w.commands {
		s.rows[i].label = command.Label
		if !w.ready[command.ID] {
			s.rows[i].detail = "Missing"
		} else if command.Risk == "private" {
			s.rows[i].detail = "Private"
		}
	}
	if !w.ready[c.ID] {
		s.detail = "Unavailable · Run ferro-tui setup"
	}
	return s
}

// Reserve a spacer and program name above the wrapped detail. In a very
// short pane keep the selection visible instead of drawing a partial footer.
func (s toolsSnapshot) layout(r rect) (list rect, footer []string) {
	if r.h < 4 {
		return r, nil
	}
	footer = wrap(s.detail, r.w-4)
	footer = footer[:min(len(footer), max(1, r.h-5))]
	r.h -= len(footer) + 2
	return r, footer
}

func (s toolsSnapshot) draw(p painter, r rect, focus bool) {
	if r.w <= 4 || r.h <= 0 {
		return
	}
	if len(s.rows) == 0 {
		p.line(r, 0, "No tools available", p.Muted, p.Canvas, false)
		return
	}
	list, footer := s.layout(r)
	p.list(list, s.rows, s.selected, focus)
	if len(footer) == 0 {
		return
	}
	p.line(r, list.h+1, s.program, p.Text, p.Canvas, true)
	for i, text := range footer {
		p.line(r, list.h+2+i, text, p.Muted, p.Canvas, false)
	}
}

func (s toolsSnapshot) hit(r rect, row int) (int, bool) {
	if row < 0 || row >= r.h || r.w <= 4 || len(s.rows) == 0 {
		return 0, false
	}
	list, _ := s.layout(r)
	if row >= min(len(s.rows), list.h) {
		return 0, false
	}
	return rangeStart(len(s.rows), s.selected, list.h) + row, true
}
