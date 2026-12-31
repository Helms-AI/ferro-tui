package studio

// Record only numeric boundaries for the bounded transcript. Evicting old
// turns while a reply completes must move the anchor by their rendered height.
type turnBreak struct{ lines, bytes int }

func (a *textAnchor) rebase(removed int) {
	delta := removed - a.removed
	a.removed = removed
	if delta <= 0 || a.offset == 0 {
		return
	}
	if delta > len(a.breaks) {
		a.line, a.cell, a.received = 0, 0, 0
		return
	}
	cut := a.breaks[delta-1]
	a.line -= cut.lines
	a.received -= cut.bytes
	if a.line < 0 {
		a.line, a.cell = 0, 0
	}
}

func (w *workspace) jumpToLatest() {
	w.menuAt("")
	n := w.active()
	n.local().finder = nil
	n.local().jump = exchangeJump{}
	n.local().scroll = 0
}

// Reserve a row for the indicator only when the viewport leaves the tail.
// Compute offsets against the full height so the cue cannot trap a reader
// one line away from following the stream again.
func (p painter) readRows(r rect, state *paneState, rows []formattedRow, received int) {
	anchor := state.reading
	start := anchor.start(rows, state.scroll, r.h)
	limit := max(0, len(rows)-r.h)
	more := false
	if state.scroll > 0 && limit > 0 && start < limit {
		more = anchor.more || anchor.offset > 0 && received > anchor.received
		if r.h >= 2 {
			cue := "Ctrl+End Latest"
			if more {
				cue = "New output below · Ctrl+End"
				if width(cue) > r.w-4 {
					cue = "↓ New · Ctrl+End"
				}
			}
			if width(cue) <= r.w-4 {
				p.line(r, r.h-1, cue, p.Muted, p.Canvas, false)
				r.h--
			}
		}
	}
	start = p.formatted(r, rows, start)
	state.mapCitations(r, rows, start)
	state.scroll = max(0, limit-start)
	anchor.line, anchor.cell, anchor.offset = rows[start].line, rows[start].cell, state.scroll
	anchor.received, anchor.more, anchor.live = received, more, nil
	state.reading = anchor
}
