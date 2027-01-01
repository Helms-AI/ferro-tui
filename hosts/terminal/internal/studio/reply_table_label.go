package studio

import (
	"fmt"
	"strings"
)

// Only the first line can supply a label. Never use a data row as a fallback.
func replyTableLabel(index int, raw string) (label, detail string) {
	raw = strings.TrimRight(raw, "\r\n")
	rows := max(0, strings.Count(raw, "\n")-1)
	unit := "rows"
	if rows == 1 {
		unit = "row"
	}
	fallback := fmt.Sprintf("Table %d", index+1)
	detail = fmt.Sprintf("%s · %d %s", fallback, rows, unit)
	header, _, ok := strings.Cut(raw, "\n")
	cells := tablePasteCells(strings.TrimSuffix(header, "\r"))
	if !ok || len(cells) == 0 || len(cells) > 8 {
		return fallback, detail
	}
	for i, cell := range cells {
		cells[i] = strings.TrimSpace(cell)
		if cells[i] == "" || len(cell) > 80 {
			return fallback, detail
		}
	}
	return strings.Join(cells, " · "), detail
}
