package studio

// Keep only the active draft's latest wrap. Rows store semantic ink, so
// scrolling and palette changes can reuse them without retaining screen cells.
type briefLayout struct {
	cols           int
	question, body string
	rows           []formattedRow
}

func (b *briefLayout) layout(cols int, question, body string) []formattedRow {
	if b.cols == cols && b.question == question && b.body == body {
		return b.rows
	}
	rows := renderResponse(body, cols)
	if question != "" {
		// Treat the question as literal text outside the Markdown document.
		flow := textFlow{cols: cols}
		flow.write("", "", spans{{"Agent question", strong}})
		flow.plain(question)
		flow.blank()
		rows = append(flow.rows, rows...)
	}
	*b = briefLayout{cols: cols, question: question, body: body, rows: rows}
	return rows
}
