package studio

import "github.com/gdamore/tcell/v2"

// A pane move is a preview until the pointer is released or Enter is pressed.
// Source and target refer to the painted tree, even when some leaves are hidden.
type dockIntent struct {
	selector        *paneModRef
	stack           []dockTarget
	target          dockTarget
	source          *node
	from, to        int
	side            string
	keyboard, moved bool
	blocked         string
	request         string
}

type dockPlan struct {
	temporary bool
	restore   []int
	root      node
	focus     int
	blocked   string
}

func (d dockIntent) plan(w *workspace) dockPlan {
	if d.stack != nil {
		if d.selector != nil {
			return d.openBesidePlan(w)
		}
		return d.stackPlan(w)
	}
	leaves := w.layout.leaves()
	if d.from < 0 || d.to < 0 || d.from >= len(leaves) || d.to >= len(leaves) || d.from == d.to ||
		leaves[d.from] != d.source || w.menu != "" || w.confirm != nil || w.zoom {
		return dockPlan{blocked: "Target unavailable"}
	}
	if d.target.node != nil {
		target, index, problem := w.visibleDockTarget(d.target.kind, d.selector)
		if problem != "" || target != d.target || index != d.to || d.source.Pane != "chat" || w.focus != d.from {
			return dockPlan{blocked: "Pane changed · Review the move again"}
		}
	}
	root := w.layout.dockingTree()
	parts := root.leaves()
	dest, focus := d.to, d.to
	switch d.side {
	case "swap":
		*parts[d.from], *parts[d.to] = *parts[d.to], *parts[d.from]
		dest = d.from
	case "left", "right", "above", "below":
		// Removing the source also removes its old parent. Re-index the
		// destination before splitting it so sibling and ancestor drops work.
		moving := *parts[d.from]
		root.close(d.from)
		if dest > d.from {
			dest--
		}
		anchor := root.leaves()[dest]
		target := *anchor
		axis := "row"
		if d.side == "above" || d.side == "below" {
			axis = "column"
		}
		focus = dest
		*anchor = node{Split: axis, Ratio: 50, A: &moving, B: &target}
		if d.side == "right" || d.side == "below" {
			anchor.A, anchor.B = anchor.B, anchor.A
			focus++
		} else {
			dest++
		}
		if d.request != "" && len(leaves) == 2 && w.layout.Split == axis {
			anchor.Ratio = w.layout.Ratio
			if focus != d.from {
				anchor.Ratio = 100 - anchor.Ratio
			}
		}
	default:
		return dockPlan{blocked: "Target unavailable"}
	}
	if root.validate(0) != nil || len(root.leaves()) != len(leaves) {
		return dockPlan{blocked: "Layout limit reached"}
	}
	visible := root.tiles(w.frame.area, focus)
	for _, t := range visible {
		if t.index == dest && len(visible) >= len(w.frame.panes) {
			return dockPlan{root: root, focus: focus}
		}
	}
	return dockPlan{blocked: "Need more room"}
}

func (w *workspace) applyDock(d *dockIntent) {
	plan := d.plan(w)
	if plan.blocked != "" {
		w.notice = plan.blocked
		return
	}
	if d.request != "" && w.draft.text() != d.request {
		w.notice = "Draft changed · Review the move again"
		return
	}
	if d.stack == nil && d.request != "" && plan.focus == d.from && w.layout.Split == plan.root.Split && len(w.layout.leaves()) == 2 {
		w.draft.set("")
		w.notice = "Chat is already on this side"
		return
	}
	w.lastChatMove = nil
	if d.request != "" {
		w.lastChatMove = recordChatMove(w, &plan)
	}
	if plan.temporary {
		w.name = ""
		if e := w.modNamed(d.selector.ref.id); e != nil && w.mods.forms[e.ID] == nil {
			w.reconcileForm(*e)
		}
	}
	w.layout, w.focus = plan.root, plan.focus
	if d.request != "" {
		w.draft.set("")
	}
	w.notice = ""
	w.remember()
}

// In a corner, prefer the closer edge as a fraction of that axis. This
// keeps the top and bottom targets reachable in a wide, shallow pane.
func dockSide(r rect, x, y int) string {
	left, top := x-r.x, y-r.y
	right, bottom := r.w-left-1, r.h-top-1
	dx, dy := min(left, right), min(top, bottom)
	if dx*4 >= r.w && dy*4 >= r.h {
		return "swap"
	}
	if dx*r.h < dy*r.w {
		if left < right {
			return "left"
		}
		return "right"
	}
	if top < bottom {
		return "above"
	}
	return "below"
}

func (d *dockIntent) point(w *workspace, x, y int) {
	d.to, d.side, d.blocked = -1, "", ""
	for _, t := range w.frame.panes {
		if x < t.x || y < t.y || x >= t.x+t.w || y >= t.y+t.h {
			continue
		}
		if t.index == d.from {
			if y != t.y {
				d.moved = true
			}
			return
		}
		d.moved = true
		d.to, d.side = t.index, dockSide(t.rect, x, y)
		d.blocked = d.plan(w).blocked
		return
	}
	d.moved = true
}

func (w *workspace) releaseDock(d *dockIntent, x, y int) {
	d.point(w, x, y)
	if d.to >= 0 {
		w.applyDock(d)
	} else if !d.moved && d.from < len(w.layout.leaves()) && w.layout.leaves()[d.from] == d.source {
		w.focus = d.from
	}
}

// Keyboard docking uses the same destinations and validation as a pointer
// drop. The palette occupies the old frame, so reconstruct the visible panes.
func (w *workspace) dockFocused(direction string) {
	w.menu = ""
	if w.zoom || w.confirm != nil || w.frame.area.w <= 0 {
		w.notice = "Show another pane to dock"
		return
	}
	w.frame = layoutFrame{area: w.frame.area}
	w.frame.place(&w.layout, w.frame.area, w.focus, 0)
	if len(w.frame.panes) < 2 {
		w.notice = "Show another pane to dock"
		return
	}
	d := &dockIntent{source: w.active(), from: w.focus, to: w.focus, side: direction, keyboard: true}
	d.cycle(w, 1)
	w.pointer.dock = d
}

func (d *dockIntent) cycle(w *workspace, step int) {
	if d.target.node != nil || d.stack != nil {
		return
	}
	tiles := w.frame.panes
	for i, t := range tiles {
		if t.index != d.to {
			continue
		}
		for k := 1; k <= len(tiles); k++ {
			dest := tiles[(i+k*step+len(tiles))%len(tiles)]
			if dest.index == d.from {
				continue
			}
			d.to = dest.index
			d.blocked = d.plan(w).blocked
			return
		}
	}
}

func (w *workspace) dockKey(k *tcell.EventKey) bool {
	d := w.pointer.dock
	if d == nil {
		return false
	}
	if w.pasting {
		return true
	}
	if d.keyboard {
		switch k.Key() {
		case tcell.KeyTab, tcell.KeyDown, tcell.KeyRight:
			d.cycle(w, 1)
			return true
		case tcell.KeyBacktab, tcell.KeyUp, tcell.KeyLeft:
			d.cycle(w, -1)
			return true
		case tcell.KeyEnter:
			if d.blocked != "" {
				return true
			}
			w.pointer.dock = nil
			w.applyDock(d)
			return true
		}
	}
	w.pointer.cancel()
	return k.Key() == tcell.KeyEscape
}

func (d *dockIntent) hint() string {
	if d.stack != nil {
		return "Enter Place   Esc Cancel"
	}
	if d.target.node != nil {
		return "Enter Place   Esc Cancel"
	}
	if d.keyboard {
		if d.blocked != "" {
			return "Tab Target   Esc Cancel"
		}
		return "Tab Target   Enter Place   Esc Cancel"
	}
	if d.to < 0 {
		return "Drag to a pane   Esc Cancel"
	}
	if d.blocked != "" {
		return "Try another target   Esc Cancel"
	}
	if d.side == "swap" {
		return "Release to swap   Esc Cancel"
	}
	return "Release to dock " + d.side + "   Esc Cancel"
}

// The row immediately under each title is reserved for pane chrome.
func (d *dockIntent) draw(p painter, t tile) {
	if d == nil {
		return
	}
	label := ""
	fg := p.Muted
	switch t.index {
	case d.from:
		label = "Moving pane"
		if d.stack != nil {
			if d.selector != nil {
				label = "Open " + d.side + " · " + d.selector.ref.name
			} else {
				label = "Chat " + d.side + " · Output below"
			}
		}
	case d.to:
		fg = p.Text
		if d.blocked != "" {
			label = d.blocked
			fg = p.Warning
		} else {
			switch d.side {
			case "left":
				label = "← Dock left"
			case "right":
				label = "→ Dock right"
			case "above":
				label = "↑ Dock above"
			case "below":
				label = "↓ Dock below"
			case "swap":
				label = "↔ Swap panes"
			}
		}
	default:
		return
	}
	bar := rect{t.x, t.y + 1, t.w, 1}
	p.fill(bar, p.Surface)
	p.line(bar, 0, label, fg, p.Surface, true)
	if t.index == d.to {
		p.text(bar.x, bar.y, 1, "▌", p.Focus, p.Surface, true)
	}
}
