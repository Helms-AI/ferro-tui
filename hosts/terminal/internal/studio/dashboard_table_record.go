package studio

// Wrap fields independently so each label begins on a fresh line.
// Allocate by record size, never by the pane width.
func dashboardRecordLines(columns, row []string, cols int) []string {
	n := min(len(columns), len(row))
	lines := make([]string, 0, n)
	for i := 0; i < n; i++ {
		lines = append(lines, wrap(columns[i]+" · "+row[i], cols)...)
	}
	return lines
}
