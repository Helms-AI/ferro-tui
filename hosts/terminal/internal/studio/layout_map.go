package studio

import (
	"strconv"
	"strings"
)

// Use the live split geometry, but never mount panes or expose drag handles.
func drawLayoutMap(p painter, r rect, layout node, focus int) {
	if r.w <= 0 || r.h <= 0 {
		return
	}
	var frame layoutFrame
	frame.place(&layout, r, focus, 0)
	for _, d := range frame.dividers {
		if d.owner.Split == "row" {
			for y := d.y; y < d.y+d.h; y++ {
				p.text(d.x, y, 1, "│", p.Edge, p.Canvas, false)
			}
		} else {
			p.text(d.x, d.y, d.w, strings.Repeat("─", d.w), p.Edge, p.Canvas, false)
		}
	}
	for _, tile := range frame.panes {
		active := tile.index == focus
		fg, bg := p.Muted, p.Canvas
		if active {
			fg, bg = p.Text, p.Selected
		}
		p.fill(tile.rect, bg)
		label := strconv.Itoa(tile.index + 1)
		if tile.w > width(label)+3 {
			label = fit(label+" · "+layoutMapLabel(tile.pane), tile.w)
		}
		x := tile.x + (tile.w-width(label))/2
		p.text(x, tile.y+tile.h/2, tile.w, label, fg, bg, active)
	}
}

func layoutMapLabel(n *node) string {
	switch n.Pane {
	case "agent":
		return agentLabel(n.Agent)
	case "mod":
		if modRef.MatchString(n.Mod) {
			return "Mod " + n.Mod
		}
		return "Mod"
	default:
		slot, _ := contribution(n.Pane)
		return slot.Label
	}
}
