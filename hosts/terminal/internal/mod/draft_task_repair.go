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

// Prepare a detached replacement only for an unambiguous, fully recoverable table.
func (m *Manifest) taskTableRepair() (*Component, Component, error) {
	if Validate(*m) != nil {
		return nil, Component{}, errors.New("Choose a valid dashboard")
	}
	pos, multiple := m.findComponent(isTaskTable)
	if multiple {
		return nil, Component{}, errors.New("Choose a dashboard with only one Tasks table")
	}
	if pos.siblings == nil {
		return nil, Component{}, ErrNoTaskTable
	}
	table := &(*pos.siblings)[pos.index]
	columns := taskColumns()
	if !slices.EqualFunc(table.Columns, columns, func(got, want string) bool { return strings.EqualFold(strings.TrimSpace(got), want) }) {
		return nil, Component{}, errors.New("Use Task and Status columns in that order")
	}
	fixed := *table
	fixed.Label, fixed.Columns = taskTableLabel, columns
	fixed.Rows = slices.Clone(table.Rows)
	changed := table.Label != fixed.Label || !slices.Equal(table.Columns, columns)
	for i, row := range table.Rows {
		status := strings.Join(strings.Fields(row[1]), " ")
		index := slices.IndexFunc(taskStatuses[""], func(s string) bool { return strings.EqualFold(status, s) })
		if index < 0 {
			return nil, Component{}, fmt.Errorf("Tasks row %d · Use To do, In progress or Done", i+1)
		}
		canonical := taskStatuses[""][index]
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
