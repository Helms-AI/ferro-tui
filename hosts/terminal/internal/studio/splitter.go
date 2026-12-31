package studio

import (
	"fmt"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
)

// A divider's geometry is local to the containing split, not the terminal.
type divider struct {
	rect
	owner                   *node
	origin, span, low, high int
}

func (d divider) size(ratio int) int     { return max(d.low, min(d.high, d.span*ratio/100)) }
func (d divider) movable() bool          { return d.size(15) != d.size(85) }
func (d divider) contains(x, y int) bool { return x >= d.x && x < d.x+d.w && y >= d.y && y < d.y+d.h }
func (d divider) coordinate(x, y int) int {
	if d.owner.Split == "row" {
		return x
	}
	return y
}

// The wire format stores whole percentages. Pick the nearest representable
// boundary, rounding up for exact cell positions on short panes.
func (d divider) ratioAt(cell int) int {
	target := max(d.low, min(d.high, cell-d.origin))
	ratio := max(15, min(85, (100*target+d.span-1)/d.span))
	if ratio > 15 && target-d.size(ratio-1) < d.size(ratio)-target {
		return ratio - 1
	}
	return ratio
}

type splitDrag struct {
	divider
	original       int
	startX, startY int
	moved          bool
}

func (d *splitDrag) move(x, y int) {
	cell := d.coordinate(x, y)
	d.moved = d.moved || cell != d.coordinate(d.startX, d.startY)
	d.owner.Ratio = d.ratioAt(cell)
	if d.size(d.owner.Ratio) == d.size(d.original) {
		d.owner.Ratio = d.original
	}
}
func (d *splitDrag) hint(width int, saved bool) string {
	a := d.size(d.owner.Ratio)
	unit := "cols"
	if d.owner.Split == "column" {
		unit = "rows"
	}
	sizes := fmt.Sprintf("%d / %d %s", a, d.span-a-1, unit)
	const cancel = "   Esc Cancel"
	release := "   Release to save"
	if !saved {
		release = "   Release to resize"
	}
	if len(sizes+release+cancel) > width-2 {
		release = ""
	}
	return sizes + release + cancel
}

type splitClick struct {
	owner *node
	x, y  int
	when  time.Time
}
type pointerState struct {
	down bool
	drag *splitDrag
	dock *dockIntent
	last splitClick
}

func (p *pointerState) cancel() {
	p.dock = nil
	if p.drag != nil {
		p.drag.owner.Ratio = p.drag.original
		p.drag = nil
	}
	p.last = splitClick{}
}

// Only a new press can activate a control. A captured divider continues to
// receive motion and the final release even across headers and adjacent panes.
func (w *workspace) trackPointer(e *tcell.EventMouse) bool {
	p := &w.pointer
	x, y := e.Position()
	if p.dock != nil && p.dock.keyboard {
		if e.Buttons()&tcell.Button1 != 0 {
			p.cancel()
			p.down = true
		}
		if e.Buttons() == tcell.ButtonNone {
			p.down = false
		}
		return true
	}
	if e.Buttons() == tcell.ButtonNone {
		p.down = false
		if d := p.dock; d != nil {
			p.dock = nil
			w.releaseDock(d, x, y)
			return true
		}
		d := p.drag
		if d == nil {
			return true
		}
		p.drag = nil
		d.move(x, y)
		same := !d.moved && d.startX == x && d.startY == y
		if same && p.last.owner == d.owner && p.last.x == x && p.last.y == y && e.When().Sub(p.last.when) <= 400*time.Millisecond {
			d.owner.Ratio = 50
			p.last = splitClick{}
		} else if same {
			p.last = splitClick{d.owner, x, y, e.When()}
		} else {
			p.last = splitClick{}
		}
		if d.owner.Ratio != d.original {
			w.remember()
		}
		return true
	}
	if e.Buttons()&tcell.Button1 == 0 {
		return p.down
	}
	if p.down {
		if p.dock != nil {
			p.dock.point(w, x, y)
		}
		if p.drag != nil {
			p.drag.move(x, y)
		}
		return true
	}
	p.down = true
	if w.menu == "" && w.confirm == nil && !w.zoom {
		if len(w.frame.panes) > 1 {
			for _, t := range w.frame.panes {
				if y == t.y && x >= t.x && x < t.x+t.w {
					p.last = splitClick{}
					p.dock = &dockIntent{source: t.pane, from: t.index, to: -1}
					return true
				}
			}
		}
		for _, d := range w.frame.dividers {
			if d.contains(x, y) {
				if d.movable() {
					p.drag = &splitDrag{divider: d, original: d.owner.Ratio, startX: x, startY: y}
				}
				return true
			}
		}
	}
	p.last = splitClick{}
	return false
}

func (p painter) drawDivider(d divider, active bool) {
	fg := p.Edge
	vertical, horizontal := "│", "─"
	if active {
		fg = p.Focus
		vertical, horizontal = "┃", "━"
	}
	if d.owner.Split == "row" {
		for y := d.y; y < d.y+d.h; y++ {
			p.text(d.x, y, 1, vertical, fg, p.Canvas, active)
		}
		if !active && d.movable() {
			p.text(d.x, d.y+d.h/2, 1, "┊", p.Muted, p.Canvas, false)
		}
	} else {
		p.text(d.x, d.y, d.w, strings.Repeat(horizontal, d.w), fg, p.Canvas, active)
		if !active && d.movable() {
			p.text(d.x+d.w/2-1, d.y, 3, "┄┄┄", p.Muted, p.Canvas, false)
		}
	}
}
