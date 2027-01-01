package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Match by position because table and column labels may repeat.
type tableFacet struct {
	table, column int
	value         string
}

func (f *tableFacet) matches(table int, row []string) bool {
	if f == nil {
		return true
	}
	return table >= 0 && f.table == table && f.column >= 0 && f.column < len(row) && row[f.column] == f.value
}

// Keep first appearance order and distinguish empty cells from absent ones.
func tableValues(t mod.TableSnapshot, column int) []string {
	if column < 0 || column >= len(t.Columns) {
		return nil
	}
	var values []string
	seen := make(map[string]bool)
	for _, row := range t.Rows {
		if column >= len(row) || seen[row[column]] {
			continue
		}
		seen[row[column]] = true
		values = append(values, row[column])
	}
	return values
}
