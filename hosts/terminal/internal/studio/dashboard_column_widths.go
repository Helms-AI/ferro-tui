package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Each column owns its leading gutter. A nil result selects stacked rows.
func dashboardColumnWidths(c mod.Component, cols int) []int {
	var need [8]int // Schema 2 permits at most eight columns.
	n := len(c.Columns)
	if n == 0 || n > len(need) || cols < 10*n {
		return nil
	}
	widest := 0
	for i, heading := range c.Columns {
		cells := width(heading)
		for _, row := range c.Rows {
			if i < len(row) {
				cells = max(cells, width(row[i]))
			}
		}
		need[i] = cells + 1
		widest = max(widest, need[i])
	}

	// Fit shorter columns first. Reserve space for wrapping in the rest,
	// even if a status needs more than its equal share.
	widths := make([]int, n)
	left := n
	for left > 1 {
		shortest := -1
		for i := range widths {
			if widths[i] == 0 && (shortest < 0 || need[i] < need[shortest]) {
				shortest = i
			}
		}
		want := need[shortest]
		if want == widest || want > cols-6*(left-1) {
			break
		}
		widths[shortest] = want
		cols -= want
		left--
	}
	for i, v := range widths {
		if v == 0 {
			widths[i] = cols / left
			cols -= widths[i]
			left--
		}
	}
	return widths
}
