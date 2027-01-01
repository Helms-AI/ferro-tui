package mod

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// TaskTableIssue reports a safe diagnosis without exposing or changing saved rows.
func (m Manifest) TaskTableIssue() (message string, repairable bool) {
	if m.SchemaVersion != dashboardVersion {
		return "", false
	}
	table, _, err := m.taskTableRepair()
	if errors.Is(err, ErrNoTaskTable) {
		return "", false
	}
	if err != nil {
		return err.Error(), false
	}
	if table == nil {
		return "", false
	}
	return "Normalize Tasks headings and statuses", true
}

// RepairTaskTable normalizes casing and whitespace as one undoable edit.
func (d *Draft) RepairTaskTable() error {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != dashboardVersion {
		return errors.New("Open a dashboard preview first")
	}
	table, fixed, err := m.taskTableRepair()
	if err != nil {
		return err
	}
	if table == nil {
		return errors.New("Tasks table already uses standard headings and statuses")
	}
	*table = fixed
	return d.Push(m)
}

func canonicalTaskStatus(value string) (string, bool) {
	status := strings.Join(strings.Fields(value), " ")
	for _, candidate := range taskStatuses[""] {
		if strings.EqualFold(status, candidate) {
			return candidate, true
		}
	}
	return "", false
}

// Imported tables may need several status mappings before strict validation.
func (m *Manifest) importedTaskTable() (*Component, error) {
	if Validate(*m) != nil {
		return nil, errors.New("Choose a valid dashboard")
	}
	pos, multiple := m.findComponent(isTaskTable)
	if multiple {
		return nil, errors.New("Choose a dashboard with only one Tasks table")
	}
	if pos.siblings == nil {
		return nil, ErrNoTaskTable
	}
	table := &(*pos.siblings)[pos.index]
	columns := taskColumns()
	if !slices.EqualFunc(table.Columns, columns, func(got, want string) bool { return strings.EqualFold(strings.TrimSpace(got), want) }) {
		return nil, errors.New("Use Task and Status columns in that order")
	}
	return table, nil
}

// Prepare a detached replacement only for an unambiguous, fully recoverable table.
func (m *Manifest) taskTableRepair() (*Component, Component, error) {
	table, err := m.importedTaskTable()
	if err != nil {
		return nil, Component{}, err
	}
	columns := taskColumns()
	fixed := *table
	fixed.Label, fixed.Columns = taskTableLabel, columns
	fixed.Rows = slices.Clone(table.Rows)
	changed := table.Label != fixed.Label || !slices.Equal(table.Columns, columns)
	for i, row := range table.Rows {
		canonical, ok := canonicalTaskStatus(row[1])
		if !ok {
			return nil, Component{}, fmt.Errorf("Tasks row %d · Use To do, In progress or Done", i+1)
		}

		if row[1] != canonical {
			fixed.Rows[i] = []string{row[0], canonical}
			changed = true
		}
	}
	if err := fixed.validateTasks(); err != nil {
		return nil, Component{}, err
	}
	if !changed {
		return nil, Component{}, nil
	}
	return table, fixed, nil
}
