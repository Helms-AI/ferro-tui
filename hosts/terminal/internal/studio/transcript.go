package studio

import "sort"

// A pane stays at the same logical point in the conversation until the user
// scrolls back to the end. Other panes following this stream are independent.
type textAnchor struct {
	removed            int
	breaks             []turnBreak
	received           int
	more               bool
	line, cell, offset int
	live               *messageRows
}

func (a textAnchor) start(rows []formattedRow, offset, height int) int {
	if offset == 0 || a.offset == 0 {
		return len(rows) - height - offset
	}
	next := sort.Search(len(rows), func(i int) bool {
		return rows[i].line > a.line || rows[i].line == a.line && rows[i].cell > a.cell
	})
	return max(0, next-1) - (offset - a.offset)
}

// The width-specific layout lives with the turn. Eviction and /new discard
// its cache as well. Sending, parsing and staging always use the original body.
type messageRows struct {
	cols int
	body string
	rows []formattedRow
}

type summarizeReply func(string) string

func (t *turn) display(cols int, summary summarizeReply, streaming bool) []formattedRow {
	if v := t.rendered; v != nil && v.cols == cols && v.body == t.body {
		return v.rows
	}
	var rows []formattedRow
	if t.who == "You" {
		f := textFlow{cols: cols}
		f.plain(t.body)
		rows = f.rows
	} else {
		doc := t.body
		if summary != nil && !t.incomplete {
			doc = summary(doc)
		}
		rows = renderResponse(doc, cols)
		if !streaming && !t.incomplete {
			annotateCitations(rows, doc)
		}
	}
	t.rendered = &messageRows{cols, t.body, rows}
	return rows
}

func (p painter) transcript(r rect, state *paneState, history, pending []turn, summary summarizeReply, receipts ...*modReceipt) {
	p.chatTranscript(false, r, state, history, pending, summary, receipts...)
}
func (p painter) chatTranscript(compact bool, r rect, state *paneState, history, pending []turn, summary summarizeReply, receipts ...*modReceipt) {
	if r.h <= 0 || r.w < 6 {
		return
	}
	// A stream is reconstructed from the current builder on each paint.
	// A cursor blink or status update should not reparse an unchanged reply.
	var live *turn
	if len(pending) > 0 && pending[len(pending)-1].who != "You" {
		live = &pending[len(pending)-1]
		live.rendered = state.reading.live
	}
	f := textFlow{cols: r.w - 4}
	var bodies []rowRange
	var prompts []int
	receipts = f.modReceipts(receipts, 0)
	received := 0
	state.reading.breaks = state.reading.breaks[:0]
	for batch, turns := range [][]turn{history, pending} {
		for i := range turns {
			t := &turns[i]
			received += len(t.body)
			label := heading
			if t.who == "You" && (state.jump.step != 0 || state.jump.index > 0) {
				prompts = append(prompts, len(f.rows))
			}
			if t.who == "You" || t.incomplete {
				label = strong | muted
			}
			f.write("", "", spans{{clean(t.who), label}})
			first := len(f.rows)
			for _, row := range t.display(f.cols, summary, batch == 1) {
				row.line += f.line
				f.rows = append(f.rows, row)
			}
			f.line = f.rows[len(f.rows)-1].line + 1
			if state.finder != nil {
				bodies = append(bodies, rowRange{first, len(f.rows)})
			}
			if t.incomplete && t.who != "You" {
				parts := spans{{"Incomplete", warning | strong}}
				if t.recovery != "" {
					parts = append(parts, span{" · " + string(t.recovery), muted})
				}
				f.write("", "", parts)
			} else if summary := t.report.summary(f.cols); summary != "" {
				f.write("", "", spans{{summary, muted}})
			}
			if !compact {
				f.blank()
			}
			if batch == 0 {
				receipts = f.modReceipts(receipts, i+1)
				if state.scroll > 0 || state.jump.step != 0 || state.jump.index > 0 {
					state.reading.breaks = append(state.reading.breaks, turnBreak{f.line, received})
				}
			}
		}
	}
	if len(f.rows) == 0 {
		return
	}
	if finder := state.finder; finder != nil {
		start := state.reading.start(f.rows, state.scroll, r.h)
		if hit, ok := finder.highlight(f.rows, bodies); ok {
			start = hit - r.h/3
		}
		p.formatted(r, f.rows, start)
	} else {
		state.jump.position(state, f.rows, prompts, r.h)
		p.readRows(r, state, f.rows, received)
	}
	if live != nil {
		state.reading.live = live.rendered
	}
}
