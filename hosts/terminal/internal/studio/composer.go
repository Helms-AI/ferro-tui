package studio

import (
	"strings"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

const inputLimit = 16_384
const draftTab = "    "

func draftCells(g *uniseg.Graphemes) int {
	if g.Str() == "\t" {
		return len(draftTab)
	}
	return g.Width()
}
func displayDraft(runes []rune) string { return strings.ReplaceAll(string(runes), "\t", draftTab) }

// A row's offsets index the editor's runes. Terminal columns are measured
// separately, so a wide glyph and a combining sequence both stay intact.
type draftRow struct {
	start, end int
}

type draftLayout struct {
	rows  []draftRow
	caret int
}

// Inserting a joiner or deleting a separator may merge adjacent glyphs.
func (e *editor) alignCaret() {
	if e.pos > 0 && e.pos < len(e.runes) && e.runes[e.pos] >= utf8.RuneSelf {
		e.pos--
		e.pos = e.neighbor(1)
	}
}

func (e editor) neighbor(direction int) int {
	g := uniseg.NewGraphemes(e.text())
	start := 0
	for g.Next() {
		end := start + utf8.RuneCountInString(g.Str())
		if direction < 0 && end >= e.pos {
			return start
		}
		if direction > 0 && end > e.pos {
			return end
		}
		start = end
	}
	return len(e.runes)
}

func (e editor) layout(columns int) draftLayout {
	if columns < 2 {
		columns = inputLimit * 2
	}
	var result draftLayout
	start, pos, cells := 0, 0, 0
	word, prefixCells := 0, 0
	endRow := func(end, next int) {
		result.rows = append(result.rows, draftRow{start, end})
		if next <= e.pos {
			result.caret = len(result.rows)
		}
		start, cells = next, 0
	}
	g := uniseg.NewGraphemes(e.text())
	for g.Next() {
		count := utf8.RuneCountInString(g.Str())
		if g.Str() == "\n" {
			endRow(pos, pos+count)
		} else {
			size := draftCells(g)
			space := g.Str() == " " || g.Str() == "\t"
			if cells > 0 && cells+size > columns {
				// Carry a partial word to the next row without rescanning it.
				// A token longer than the viewport still splits between graphemes.
				if !e.literal && !space && word > start && cells-prefixCells+size <= columns {
					tail := cells - prefixCells
					endRow(word, word)
					cells = tail
				} else {
					endRow(pos, pos)
				}
			}
			cells += size
			if space {
				word, prefixCells = pos+count, cells
			}
		}
		pos += count
	}
	result.rows = append(result.rows, draftRow{start, pos})
	return result
}

func (e *editor) vertical(delta int) {
	layout := e.layout(e.columns)
	target := layout.caret + delta
	if target < 0 || target >= len(layout.rows) {
		return
	}
	if e.goal == 0 {
		// Keep the desired column across intervening shorter lines.
		e.goal = 1 + width(displayDraft(e.runes[layout.rows[layout.caret].start:e.pos]))
	}
	row := layout.rows[target]
	e.pos = row.start
	g := uniseg.NewGraphemes(string(e.runes[row.start:row.end]))
	cells := 0
	for g.Next() {
		cells += draftCells(g)
		next := e.pos + utf8.RuneCountInString(g.Str())
		// A soft wrap's final offset is the next row's first position.
		if cells >= e.goal || (target+1 < len(layout.rows) && next == layout.rows[target+1].start) {
			break
		}
		e.pos = next
	}
}

func (p painter) composer(r rect, e *editor, hint string, focused bool) int {
	return p.chatComposer(false, r, e, hint, focused)
}
func (p painter) chatComposer(compact bool, r rect, e *editor, hint string, focused bool) int {
	label := "Message"
	if compact {
		label = "Ask"
	}
	// Keep compact panes usable. Tall panes lend up to half their rows
	// to the message without pushing the entire conversation off screen.
	limit := 4
	if r.h >= 18 && !compact {
		limit = r.h / 2
	}
	return p.paintInput(r, e, label, hint, focused, limit, anchorBottom)
}

type inputAnchor uint8

const (
	anchorBottom inputAnchor = iota
	anchorTop
)

func (p painter) paintInput(r rect, e *editor, label, hint string, focused bool, limit int, anchor inputAnchor) int {
	if r.h <= 0 {
		return 0
	}
	if focused {
		e.alignCaret()
	}
	columns := r.w - len(label) - 6
	layout := e.layout(columns)
	height := min(limit, len(layout.rows), r.h)
	first := min(e.firstRow, layout.caret, len(layout.rows)-height)
	first = max(first, layout.caret-height+1)
	if anchor == anchorBottom {
		r.y += r.h - height
	}
	r.h = height
	p.fill(r, p.Surface)
	p.line(r, 0, label, p.Text, p.Surface, true)
	x := r.x + len(label) + 3
	if len(e.runes) == 0 {
		p.text(x, r.y, columns, hint, p.Muted, p.Surface, false)
	}
	for i, row := range layout.rows[first : first+height] {
		p.text(x, r.y+i, columns, displayDraft(e.runes[row.start:row.end]), p.Text, p.Surface, false)
	}
	if len(layout.rows) > height {
		y := first * (height - 1) / (len(layout.rows) - height)
		p.text(r.x+r.w-1, r.y+y, 1, "┃", p.Muted, p.Surface, false)
	}
	if focused {
		e.columns, e.firstRow = columns, first
		row := layout.rows[layout.caret]
		col := width(displayDraft(e.runes[row.start:e.pos]))
		p.s.ShowCursor(x+col, r.y+layout.caret-first)
	}
	return height
}
