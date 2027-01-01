package mod

import (
	"errors"
	"slices"
	"strings"
)

// TaskStatusMapping pairs an exact imported value with a standard task status.
type TaskStatusMapping struct {
	From string
	To   string
}

// MapTaskStatus replaces every exact match in one edit. Other imported statuses
// remain untouched so each mapping can be reviewed and undone independently.
func (d *Draft) MapTaskStatus(mapping TaskStatusMapping) (int, error) {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != dashboardVersion {
		return 0, errors.New("Open a dashboard preview first")
	}
	if strings.TrimSpace(mapping.From) == "" || !safe(mapping.From, 160) {
		return 0, errors.New("Choose a nonempty imported status")
	}
	if _, known := canonicalTaskStatus(mapping.From); known {
		return 0, errors.New("Choose a nonstandard status to map")
	}
	if !slices.Contains(taskStatuses[""], mapping.To) {
		return 0, errors.New("Choose To do, In progress or Done")
	}
	table, err := m.importedTaskTable()
	if err != nil {
		return 0, err
	}
	if err := table.validateTaskTitles(); err != nil {
		return 0, err
	}
	count := 0
	for _, row := range table.Rows {
		if row[1] == mapping.From {
			row[1] = mapping.To
			count++
		}
	}
	if count == 0 {
		return 0, errors.New("No matching status in the Tasks table")
	}
	if err := d.Push(m); err != nil {
		return 0, err
	}
	return count, nil
}
