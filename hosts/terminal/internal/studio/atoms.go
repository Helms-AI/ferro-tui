package studio

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
	"strings"
	"unicode"
)

type painter struct {
	s tcell.Screen
	palette
	w, h int
}

func style(fg, bg string, bold bool) tcell.Style {
	return tcell.StyleDefault.Foreground(tcell.GetColor(fg)).Background(tcell.GetColor(bg)).Bold(bold)
}
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return ' '
		}
		return r
	}, s)
}
func width(s string) int { return uniseg.StringWidth(s) }
func fit(s string, limit int) string {
	if limit <= 0 {
		return ""
	}
	if width(s) <= limit {
		return s
	}
	g := uniseg.NewGraphemes(s)
	var head, tail strings.Builder
	used, total := 0, width(s)
	for g.Next() {
		used += g.Width()
		if used <= limit/2 {
			head.WriteString(g.Str())
		} else if total-used+g.Width() <= limit-1-limit/2 {
			tail.WriteString(g.Str())
		}
	}
	return head.String() + "…" + tail.String()
}
func wrap(s string, limit int) []string {
	limit = max(2, limit)
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(s, "\t", "    "), "\n") {
		line = clean(line)
		for len(line) > 0 {
			g := uniseg.NewGraphemes(line)
			n, cut, space := 0, 0, 0
			for g.Next() {
				if n+g.Width() > limit {
					break
				}
				n += g.Width()
				_, cut = g.Positions()
				if g.Str() == " " && n >= limit/2 {
					space = cut
				}
			}
			if cut == 0 {
				// A single cluster may be wider than a compact cell. Consume
				// it whole so an unrenderable label cannot stall the event loop.
				_, end := g.Positions()
				if end == len(line) {
					line = "…"
					break
				}
				out = append(out, "…")
				line = line[end:]
				continue
			}
			if cut == len(line) {
				break
			}
			if space > 0 {
				cut = space
			}
			out = append(out, line[:cut])
			line = line[cut:]
		}
		out = append(out, line)
	}
	return out
}
func (p painter) fill(r rect, bg string) {
	st := style(p.Text, bg, false)
	for y := r.y; y < r.y+r.h; y++ {
		for x := r.x; x < r.x+r.w; x++ {
			p.s.SetContent(x, y, ' ', nil, st)
		}
	}
}
func (p painter) text(x, y, space int, s, fg, bg string, bold bool) {
	if space <= 0 || y >= p.h || y < 0 {
		return
	}
	st := style(fg, bg, bold)
	g := uniseg.NewGraphemes(fit(clean(s), min(space, p.w-x)))
	for g.Next() {
		r := g.Runes()
		if g.Width() == 0 {
			continue
		}
		p.s.SetContent(x, y, r[0], r[1:], st)
		x += g.Width()
	}
}
func (p painter) line(r rect, row int, text, fg, bg string, strong bool) {
	if row >= 0 && row < r.h {
		p.text(r.x+2, r.y+row, r.w-4, text, fg, bg, strong)
	}
}
func title(kind string) string {
	switch kind {
	case "chat":
		return "Conversation"
	case "status":
		return "Workspace"
	case "files":
		return "Ferro files"
	case "source":
		return "Source"
	case "output":
		return "Output"
	case "tools":
		return "Toolbox"
	case "review":
		return "Review"
	}
	return kind
}

type line struct {
	s, color string
	strong   bool
}

func (p painter) lines(r rect, rows []line, offset int, tail bool) int {
	offset = min(offset, max(0, len(rows)-r.h))
	start := offset
	if tail {
		start = max(0, len(rows)-r.h-offset)
	}
	for i := 0; i < r.h && start+i < len(rows); i++ {
		l := rows[start+i]
		p.line(r, i, l.s, l.color, p.Canvas, l.strong)
	}
	if len(rows) > r.h {
		y := start * (r.h - 1) / (len(rows) - r.h)
		p.text(r.x+r.w-1, r.y+y, 1, "┃", p.Muted, p.Canvas, false)
	}
	return offset
}
func (p painter) entry(r rect, label string, e editor, hint string, focused bool) {
	p.fill(r, p.Surface)
	p.line(r, 0, label, p.Text, p.Surface, true)
	limit := r.w - width(label) - 6
	x := r.x + width(label) + 3
	before := clean(string(e.runes[:e.pos]))
	after := clean(string(e.runes[e.pos:]))
	if width(before) >= limit {
		g := uniseg.NewGraphemes(before)
		n := width(before)
		for n >= limit-1 && g.Next() {
			n -= g.Width()
			_, i := g.Positions()
			if n < limit-1 {
				before = "…" + before[i:]
			}
		}
	}
	fg := p.Text
	if e.text() == "" {
		after = hint
		fg = p.Muted
	}
	p.text(x, r.y, limit, before+fit(after, limit-width(before)), fg, p.Surface, false)
	if focused {
		p.s.ShowCursor(x+width(before), r.y)
	}
}
func rangeStart(length, sel, room int) int { return min(max(0, length-room), max(0, sel-room/2)) }
func (p painter) list(r rect, rows []option, sel int, focus bool) {
	p.listWithPriority(r, rows, sel, focus, "")
}

func (p painter) listWithPriority(r rect, rows []option, sel int, focus bool, priority string) {
	start := rangeStart(len(rows), sel, r.h)
	for y := 0; y < r.h && start+y < len(rows); y++ {
		i := start + y
		row := rows[i]
		bg, fg := p.Canvas, p.Text
		if sel == i {
			bg = p.Surface
			p.fill(rect{r.x, r.y + y, r.w, 1}, bg)
			if focus {
				p.text(r.x, r.y+y, 1, "▌", p.Focus, bg, true)
			}
		}
		detail := row.detail
		if priority != "" && detail == priority {
			row.label = fit(row.label, r.w-width(detail)-6)
		} else if width(row.label)+width(detail)+6 > r.w {
			detail = ""
		}
		p.line(r, y, row.label, fg, bg, i == sel)
		p.text(r.x+r.w-2-width(detail), r.y+y, width(detail), detail, p.Muted, bg, false)
	}
	if len(rows) > r.h {
		p.text(r.x+r.w-1, r.y+start*(r.h-1)/(len(rows)-r.h), 1, "┃", p.Muted, p.Canvas, false)
	}
}
