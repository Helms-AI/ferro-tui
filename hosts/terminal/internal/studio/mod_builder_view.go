package studio

import (
	"fmt"
	"github.com/gdamore/tcell/v2"
)

// This split is transient. It never becomes a saved workspace node or gives a
// generated layout permission to open an arbitrary installed Mod.
func (b *modBuilder) columns(width int) (chat, preview int) {
	if b.history.Revision() == 0 {
		return width, 0
	}
	if width < 84 {
		if b.focus {
			return 0, width
		}
		return width, 0
	}
	return width / 2, width - width/2 - 1
}
func (w *workspace) drawBuilder(p painter) {
	b := &w.mods.builder
	area := rect{0, 0, p.w, p.h}
	foot := "Enter Review    Esc Back"
	switch b.stage {
	case builderReview:
		p.line(area, 0, "Send to "+b.request.Provider.Name+"?", p.Text, p.Canvas, true)
		p.line(area, 1, "Design only · No conversation or inputs", p.Muted, p.Canvas, false)
		// Review the full text, including any retained form definition.
		w.designLines(p, rect{0, 0, p.w, p.h - 1}, b.request.Prompt)
		foot = "Enter Send  PgDn More  Esc Edit"
	case builderDiscard:
		p.line(area, 1, "Discard this draft?", p.Text, p.Canvas, true)
		p.line(area, 3, "Your changes have not been saved.", p.Muted, p.Canvas, false)
		foot = "y Discard    Esc Resume"
	default:
		left, right := b.columns(p.w)
		if left > 0 {
			col := rect{0, 0, left, p.h - 2}
			p.line(col, 0, "Chat  /  Mod builder", p.Text, p.Canvas, !b.focus)
			var rows []line
			if len(b.turns) == 0 {
				rows = append(rows, line{"Describe a form to preview here.", p.Muted, false})
			} else {
				for _, s := range b.turns {
					for _, part := range wrap("You  "+s, left-5) {
						rows = append(rows, line{part, p.Text, false})
					}
					rows = append(rows, line{"Form updated", p.Good, false})
				}
			}
			p.lines(rect{0, 2, left, p.h - 6}, rows, 0, true)
			if b.stage == builderWaiting {
				p.line(col, p.h-3, "Designing with "+b.request.Provider.Name+"…", p.Good, p.Canvas, true)
			} else {
				p.entry(rect{0, p.h - 3, left, 1}, "Ask", b.instruction, "Describe your changes", !b.focus)
			}
		}
		if right > 0 {
			x := p.w - right
			if left > 0 {
				p.fill(rect{x - 1, 0, 1, p.h - 2}, p.Edge)
			}
			p.line(rect{x, 0, right, 1}, 0, fmt.Sprintf("Draft %d · %s", b.history.Revision(), b.preview.entry.Title), p.Accent, p.Canvas, true)
			b.preview.draw(p, rect{x, 2, right, p.h - 4}, b.focus)
		}
		if b.history.Revision() > 0 {
			foot = "Tab Preview  ^S Keep  ^Z/^Y  Esc"
			if b.focus {
				foot = "Tab Chat  ↑↓ Move  ←→ Edit  ^S Keep"
			}
			if p.w >= 76 {
				foot = "Tab Switch   Ctrl+S Keep   Ctrl+Z Undo   Ctrl+Y Redo   Esc Back"
			}
		}
		if b.stage == builderWaiting {
			foot = "Esc Cancel request"
		}
		if w.notice != "" {
			p.line(area, p.h-2, w.notice, p.Warning, p.Canvas, false)
		} else if right == 0 && b.history.Revision() > 0 {
			p.line(area, p.h-2, "Preview ready · "+b.preview.entry.Title, p.Good, p.Canvas, false)
		}
	}
	bottom := rect{0, p.h - 1, p.w, 1}
	p.fill(bottom, p.Rail)
	p.line(bottom, 0, foot, p.Text, p.Rail, false)
}

func (w *workspace) builderMouse(width, height, x, y int, click bool, direction tcell.Key) {
	b := &w.mods.builder
	if b.stage == builderReview && !click {
		w.builderKey(tcell.NewEventKey(direction, 0, 0))
		return
	}
	if b.stage != builderChat || y >= height-2 {
		return
	}
	left, right := b.columns(width)
	if x < left && click {
		b.focus = false
	}
	if right > 0 && x >= width-right {
		b.focus = true
		if click {
			b.preview.click(y - 2)
		} else {
			b.preview.key(tcell.NewEventKey(direction, 0, 0))
		}
	}
}
