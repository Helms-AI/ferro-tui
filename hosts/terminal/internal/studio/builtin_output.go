package studio

import (
	"fmt"
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

// Output receives display data only. The host resolves freshness and keeps
// navigation state separate for diagnostics, full reports and plain panes.
type outputSnapshot struct {
	heading, body           string
	items                   []runner.Diagnostic
	selected, offset        int
	hasResult, raw, compact bool
}

func (w *workspace) outputSnapshot() outputSnapshot {
	list := w.diagnostics
	s := outputSnapshot{heading: w.resultName, hasResult: w.resultName != "", body: w.output,
		items: slices.Clone(list.items), selected: list.selected, offset: list.offset, raw: list.raw, compact: w.prefs.CompactDiagnostics}
	if r := w.runs.displayed; r != nil && w.staleReport(*r) {
		s.heading = "Stale · " + r.label
	}
	return s
}

func (s outputSnapshot) title() string {
	if s.heading == "" {
		return title("output")
	}
	return s.heading
}

func (s outputSnapshot) lines(p painter, r rect) []line {
	body, color := s.body, p.Text
	if !s.hasResult {
		body, color = "Select a tool and press Enter to see its output.", p.Muted
	}
	wrapped := wrap(body, r.w-4)
	rows := make([]line, len(wrapped))
	for i, text := range wrapped {
		rows[i] = line{text, color, false}
	}
	return rows
}

func (w *workspace) paintOutput(p painter, r rect, n *node, focus bool) {
	s := w.outputSnapshot()
	if len(s.items) == 0 {
		state := n.local()
		state.scroll = p.lines(r, s.lines(p, r), state.scroll, false)
		return
	}
	page, offset := s.drawDiagnostics(p, r, focus)
	if focus {
		w.diagnostics.page, w.diagnostics.offset = page, offset
	}
}

func (s outputSnapshot) drawDiagnostics(p painter, r rect, focus bool) (page, offset int) {
	if s.raw {
		p.line(r, r.h-1, "r Diagnostics", p.Muted, p.Canvas, false)
		r.h--
		return r.h, p.lines(r, s.lines(p, r), s.offset, false)
	}
	layout := diagnosticRows(r.h, s.compact)
	room := layout.room
	start := rangeStart(len(s.items), s.selected, room)
	for row := 0; row < room && start+row < len(s.items); row++ {
		index := start + row
		item := s.items[index]
		block := rect{r.x, r.y + layout.stride*row, r.w, layout.stride}
		bg, fg := p.Canvas, p.Muted
		if index == s.selected {
			bg, fg = p.Surface, p.Text
			p.fill(block, bg)
			if focus {
				p.text(block.x, block.y, 1, "▌", p.Focus, bg, true)
			}
		}
		if s.compact {
			p.line(block, 0, location(item)+"  "+item.Message, fg, bg, index == s.selected)
		} else {
			p.line(block, 0, location(item), fg, bg, index == s.selected)
			p.line(block, 1, item.Message, p.Text, bg, false)
		}
	}
	cue := "r Full output"
	if len(s.items) > 1 {
		cue = fmt.Sprintf("%d / %d   %s", s.selected+1, len(s.items), cue)
	}
	p.line(r, r.h-1, cue, p.Muted, p.Canvas, false)
	return room, s.offset
}
