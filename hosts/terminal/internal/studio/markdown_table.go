package studio

import (
	"strconv"
	"strings"

	table "github.com/yuin/goldmark/extension/ast"
)

// A wide table keeps its alignment. When even one column would clip,
// render each record vertically with a label next to every value.
func (d *markdownDocument) table(node *table.Table, first, indent string) {
	widths := make([]int, len(node.Alignments))
	var rows [][]spans
	for tr := node.FirstChild(); tr != nil; tr = tr.NextSibling() {
		role := ink(0)
		if len(rows) == 0 {
			role = strong
		}
		cells := make([]spans, 0, len(widths))
		for cell := tr.FirstChild(); cell != nil && len(cells) < len(widths); cell = cell.NextSibling() {
			parts := d.inline(cell, role)
			widths[len(cells)] = max(widths[len(cells)], parts.width())
			cells = append(cells, parts)
		}
		rows = append(rows, cells)
	}
	if len(rows) == 0 {
		return
	}
	size := 3*(len(widths)-1) + max(width(first), width(indent))
	for _, cells := range widths {
		size += cells
	}
	if size > d.cols && len(rows) > 1 {
		labelBytes := 0
		for _, header := range rows[0] {
			n := 0
			for _, part := range header {
				n += len(part.text)
			}
			labelBytes += max(n, len("Column 00"))
		}
		if !d.reserve(labelBytes * (len(rows) - 1)) {
			return
		}
		d.line++ // The header becomes field labels.
		for i, cells := range rows[1:] {
			line, at := d.line, len(d.rows)
			for j, value := range cells {
				header := rows[0][j]
				if header.width() == 0 {
					header = spans{{"Column " + strconv.Itoa(j+1), strong}}
				}
				record := append(spans{}, header...)
				record = append(record, span{": ", muted})
				d.write(first, indent, append(record, value...))
				first = indent
			}
			if i < len(rows)-2 {
				d.blank()
			}
			// Keep a record on the same logical line in both table layouts.
			offset := 0
			for k := at; k < len(d.rows); k++ {
				d.rows[k].line, d.rows[k].cell = line, offset
				offset += max(1, d.rows[k].parts.width())
			}
			d.line = line + 1
		}
		return
	}
	for _, cells := range rows {
		var parts spans
		for i, value := range cells {
			if i != 0 {
				parts = append(parts, span{" │ ", muted})
			}
			pad := widths[i] - value.width()
			left := 0
			switch node.Alignments[i] {
			case table.AlignRight:
				left = pad
			case table.AlignCenter:
				left = pad / 2
			}
			parts = append(parts, span{strings.Repeat(" ", left), 0})
			parts = append(parts, value...)
			parts = append(parts, span{strings.Repeat(" ", pad-left), 0})
		}
		d.write(first, indent, parts)
		first = indent
	}
}
