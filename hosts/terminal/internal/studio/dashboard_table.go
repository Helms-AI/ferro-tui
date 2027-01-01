package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

func (d *dashboardView) table(p painter, c mod.Component, x, y, cols int) int {
	widths := dashboardColumnWidths(c, cols)
	if widths != nil {
		y = d.tableRow(c.Columns, widths, x, y, p.Muted, true)
	}
	for _, row := range c.Rows {
		first := y
		if widths == nil {
			for _, part := range dashboardRecordLines(c.Columns, row, cols-1) {
				d.cells = append(d.cells, dashboardCell{x: x, y: y, cols: cols, text: part, color: p.Text})
				y++
			}
		} else {
			y = d.tableRow(row, widths, x, y, p.Text, false)
		}
		if d.taskTitle != "" && c.Label == "Tasks" && len(row) == 2 && sameTask(row[0], d.taskTitle) {
			d.scroll = max(0, min(first, max(y-d.height, d.scroll)))
		}
	}
	return y
}

// Advance by the tallest cell so the next row and any interactive controls
// below it retain their own hit targets.
func (d *dashboardView) tableRow(values []string, widths []int, x, y int, color string, header bool) int {
	end := y + 1
	for i, value := range values {
		if i >= len(widths) {
			break
		}
		cols := widths[i]
		for j, part := range wrap(value, cols-1) {
			d.cells = append(d.cells, dashboardCell{x: x, y: y + j, cols: cols, text: part, color: color, bold: header})
			end = max(end, y+j+1)
		}
		x += cols
	}
	return end
}
