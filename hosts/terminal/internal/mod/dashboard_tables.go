package mod

import (
	"errors"
	"slices"
)

// TableSnapshot holds independent copies of a dashboard table's saved data.
type TableSnapshot struct {
	Label   string
	Columns []string
	Rows    [][]string
}

// DashboardTables lists tables in display order, including inactive tabs.
// Labels are optional and need not be unique.
func (m Manifest) DashboardTables() ([]TableSnapshot, error) {
	if m.SchemaVersion != dashboardVersion || Validate(m) != nil {
		return nil, errors.New("Choose a valid dashboard")
	}
	tables := []TableSnapshot{}
	hasDashboardComponent(m.View, func(c Component) bool {
		if c.Kind == dashboardTable {
			rows := make([][]string, len(c.Rows))
			for i, row := range c.Rows {
				rows[i] = slices.Clone(row)
			}
			tables = append(tables, TableSnapshot{Label: c.Label, Columns: slices.Clone(c.Columns), Rows: rows})
		}
		return false
	})
	return tables, nil
}
