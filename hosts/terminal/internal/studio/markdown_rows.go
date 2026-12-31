package studio

import (
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

// Formatted rows are display data only. Keep theme tokens out of the cache
// so switching palettes never leaves fragments in a previous theme.
type ink uint16

const (
	strong ink = 1 << iota
	emphasis
	heading
	muted
	literal
	link
	warning
	added
	removed
	findHighlight
)

type span struct {
	text string
	ink  ink
}
type spans []span

func (s spans) width() int {
	cells := 0
	for _, part := range s {
		cells += width(part.text)
	}
	return cells
}

type formattedRow struct {
	refs []citationHit
	// Continued list lines have a visual indentation outside the message.
	indent int
	parts  spans
	// Logical row and cell offset are independent of the current pane width.
	line, cell int
}

type textFlow struct {
	cols, line int
	rows       []formattedRow
}

func (f *textFlow) blank() {
	if n := len(f.rows); n > 0 && len(f.rows[n-1].parts) > 0 {
		f.rows = append(f.rows, formattedRow{line: f.line})
		f.line++
	}
}

// Take one run of whole graphemes, preferring a word boundary when a
// paragraph wraps. Code lines instead keep their literal indentation.
func splitSpan(text string, room int, prose bool) (string, int) {
	if room <= 0 {
		return "", 0
	}
	cells, end, lastSpace, atSpace := 0, 0, 0, 0
	g := uniseg.NewGraphemes(text)
	for g.Next() {
		if cells+g.Width() > room {
			if prose && lastSpace != 0 {
				return text[:lastSpace], atSpace
			}
			break
		}
		cells += g.Width()
		_, end = g.Positions()
		if g.Str() == " " {
			lastSpace, atSpace = end, cells
		}
	}
	return text[:end], cells
}

func (f *textFlow) write(prefix, indent string, parts spans) {
	// Preserve at least two cells for a wide character even in nested lists.
	first, next := fit(prefix, f.cols-2), fit(indent, f.cols-2)
	cell := 0
	line := formattedRow{line: f.line}
	used, leading := 0, 0
	start := func(label string) {
		leading = width(label)
		used = leading
		line = formattedRow{line: f.line, cell: cell}
		if label != "" {
			if cell > 0 {
				line.indent = 1
			}
			line.parts = append(line.parts, span{label, muted})
		}
	}
	flush := func() { f.rows = append(f.rows, line); start(next) }
	start(first)
	for _, part := range parts {
		value := part.text
		// Keep an inline symbol or path in one piece if it fits on a fresh row.
		if used > leading {
			token := value
			if part.ink&literal == 0 {
				token, _, _ = strings.Cut(value, " ")
			}
			if n := width(token); n > f.cols-used && n <= f.cols-width(next) {
				flush()
			}
		}
		for value != "" {
			chunk, n := splitSpan(value, f.cols-used, part.ink&literal == 0)
			if chunk == "" && used == leading {
				// Three- and four-cell dashes cannot fit in a two-cell pane.
				g := uniseg.NewGraphemes(value)
				g.Next()
				value = value[len(g.Str()):]
				line.parts = append(line.parts, span{"…", muted})
				used++
				cell += g.Width()
			} else if chunk != "" {
				line.parts = append(line.parts, span{chunk, part.ink})
				used += n
				cell += n
				value = value[len(chunk):]
			}
			if value != "" {
				flush()
			}
		}
	}
	f.rows = append(f.rows, line)
	f.line++
}

func (p painter) spanStyle(format ink) tcell.Style {
	fg, bg := p.Text, p.Canvas
	if format&literal != 0 {
		bg = p.Surface
	}
	switch {
	case format&warning != 0:
		fg = p.Warning
	case format&removed != 0:
		fg = p.Danger
	case format&(heading|added) != 0:
		fg = p.Good
	case format&muted != 0:
		fg = p.Muted
	}
	return style(fg, bg, format&(strong|heading) != 0).Italic(format&emphasis != 0).Underline(format&link != 0).Reverse(format&findHighlight != 0)
}

func (p painter) formatted(r rect, rows []formattedRow, start int) int {
	if r.h <= 0 || r.w < 6 {
		return 0
	}
	limit := max(0, len(rows)-r.h)
	start = min(limit, max(0, start))
	for y, row := range rows[start:min(start+r.h, len(rows))] {
		x := r.x + 2
		for _, part := range row.parts {
			st := p.spanStyle(part.ink)
			g := uniseg.NewGraphemes(part.text)
			for g.Next() {
				size := g.Width()
				if size < 1 || x+size > r.x+r.w-2 {
					continue
				}
				rs := g.Runes()
				p.s.SetContent(x, r.y+y, rs[0], rs[1:], st)
				x += size
			}
		}
	}
	if limit > 0 {
		y := start * (r.h - 1) / limit
		p.text(r.x+r.w-1, r.y+y, 1, "┃", p.Muted, p.Canvas, false)
	}
	return start
}

// markdown paints a standalone document, such as a Mod's result, with
// top-based scrolling. Chat uses the same rows with a tail-following viewport.
func (p painter) markdown(r rect, body string, scroll int) int {
	if r.w < 6 || r.h <= 0 {
		return 0
	}
	return p.formatted(r, renderResponse(body, r.w-4), scroll)
}

func (f *textFlow) plain(body string) {
	for s := range strings.SplitSeq(body, "\n") {
		f.write("", "", spans{{clean(strings.ReplaceAll(s, "\t", "    ")), 0}})
	}
}
