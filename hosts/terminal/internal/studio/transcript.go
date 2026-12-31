package studio

import "sort"

// A pane stays at the same logical point in the conversation until the user
// scrolls back to the end. Other panes following this stream are independent.
type textAnchor struct {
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

func (t *turn) display(cols int, summary summarizeReply) []formattedRow {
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
	}
	t.rendered = &messageRows{cols, t.body, rows}
	return rows
}

func (p painter) transcript(r rect, state *paneState, history, pending []turn, summary summarizeReply, receipts ...*modReceipt) {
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
	receipts = f.modReceipts(receipts, 0)
	for batch, turns := range [][]turn{history, pending} {
		for i := range turns {
			t := &turns[i]
			label := heading
			if t.who == "You" || t.incomplete {
				label = strong | muted
			}
			f.write("", "", spans{{clean(t.who), label}})
			for _, row := range t.display(f.cols, summary) {
				row.line += f.line
				f.rows = append(f.rows, row)
			}
			f.line = f.rows[len(f.rows)-1].line + 1
			if t.incomplete && t.who != "You" {
				f.write("", "", spans{{"Incomplete", warning | strong}})
			}
			f.blank()
			if batch == 0 {
				receipts = f.modReceipts(receipts, i+1)
			}
		}
	}
	if len(f.rows) == 0 {
		return
	}
	start := p.formatted(r, f.rows, state.reading.start(f.rows, state.scroll, r.h))
	state.scroll = max(0, len(f.rows)-r.h-start)
	state.reading = textAnchor{line: f.rows[start].line, cell: f.rows[start].cell, offset: state.scroll}
	if live != nil {
		state.reading.live = live.rendered
	}
}
