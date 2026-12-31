package studio

import (
	"fmt"
	"github.com/gdamore/tcell/v2"
)

func (w *workspace) reviewingMod() bool {
	return w.menu == "Review" && w.proposal.kind == "ferro-mod" && w.chat.action != nil
}

func (r *chatModReview) textField() *editor {
	if len(r.entry.Fields) == 0 {
		return nil
	}
	field := r.entry.Fields[r.index]
	if field.Kind != "text" {
		return nil
	}
	return r.inputs[field.ID]
}

func (w *workspace) reviewModKey(k *tcell.EventKey) {
	r := w.chat.action
	count := max(1, len(r.entry.Fields))
	switch k.Key() {
	case tcell.KeyTab, tcell.KeyDown:
		r.index = (r.index + 1) % count
	case tcell.KeyBacktab, tcell.KeyUp:
		r.index = (r.index + count - 1) % count
	case tcell.KeyCtrlD:
		w.dropModReview("Mod proposal discarded")
	case tcell.KeyEnter:
		w.confirmModReview(r)
	default:
		if len(r.entry.Fields) > 0 {
			field := r.entry.Fields[r.index]
			buf := r.inputs[field.ID]
			prior := buf.text()
			editModField(field, buf, k)
			if prior != buf.text() {
				r.issue = ""
			}
		}
	}
}

func (w *workspace) drawChatMod(p painter, box rect) {
	r := w.chat.action
	box.y++
	box.h--
	p.line(box, 0, "Review Mod · "+r.offer.provider.Name, p.Muted, p.Canvas, false)
	p.line(box, 1, fit(r.entry.Name, box.w/2-4)+" → "+fit(r.command.Label, box.w/2-4), p.Text, p.Canvas, true)
	effect := "Run Ferro · " + r.command.Action
	switch r.command.Action {
	case "render":
		effect = "Render in a local pane"
	case "exec":
		effect = "Run the pinned local program"
	}
	p.line(box, 2, effect, p.Focus, p.Canvas, false)
	if r.issue != "" {
		p.line(box, 3, r.issue, p.Warning, p.Canvas, true)
	}
	size := len(r.entry.Fields)
	room := min(size, max(1, box.h-5))
	start := rangeStart(size, r.index, room)
	for i := range room {
		field := r.entry.Fields[start+i]
		buf := r.inputs[field.ID]
		cell := rect{box.x, box.y + 4 + i, box.w, 1}
		label := fit(field.Label, box.w/2)
		active := r.index == start+i
		if active && field.Kind == "text" {
			p.entry(cell, label, *buf, "", true)
		} else {
			bg := p.Canvas
			if active {
				bg = p.Surface
				p.fill(cell, bg)
			}
			value := buf.text()
			switch field.Kind {
			case "toggle":
				value = "Off"
				if buf.text() == "true" {
					value = "On"
				}
			case "select":
				value += " ⌄"
			}
			p.line(cell, 0, label+"   "+fit(value, box.w-width(label)-7), p.Text, bg, active)
		}
		if active {
			p.text(cell.x, cell.y, 1, "▌", p.Focus, p.Surface, true)
		}
	}
	if room < size {
		p.line(box, 4+room, fmt.Sprintf("Field %d of %d", r.index+1, size), p.Muted, p.Canvas, false)
	} else if box.h >= 6+room {
		p.line(box, 5+room, "Results stay local until shared.", p.Muted, p.Canvas, false)
	}
}
