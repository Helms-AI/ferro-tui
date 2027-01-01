package mod

import (
	"errors"
	"slices"
	"strings"
)

// TaskEdit is a local change to a dashboard table, never a command.
type TaskEdit string

const (
	TaskAdd      TaskEdit = "add"
	TaskStart    TaskEdit = "start"
	TaskComplete TaskEdit = "complete"
	TaskReopen   TaskEdit = "reopen"

	taskToDo       = "To do"
	taskInProgress = "In progress"
	taskDone       = "Done"
)

// EditDashboardTask records one task change without altering dashboard actions.
func (d *Draft) EditDashboardTask(edit TaskEdit, title string) error {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != dashboardVersion {
		return errors.New("Open a dashboard preview first")
	}
	var state string
	switch edit {
	case TaskAdd, TaskReopen:
		state = taskToDo
	case TaskStart:
		state = taskInProgress
	case TaskComplete:
		state = taskDone
	default:
		return errors.New("Choose add, start, complete or reopen")
	}
	table, err := m.dashboardTasks(edit == TaskAdd)
	if err != nil {
		return err
	}
	target, err := table.taskRow(title)
	if err != nil {
		return err
	}
	switch {
	case edit == TaskAdd && target != nil:
		return errors.New("Task already on dashboard")
	case edit == TaskAdd:
		table.Rows = append(table.Rows, []string{strings.TrimSpace(title), state})
	case target == nil:
		return errors.New("Choose an existing task")
	case target[1] == state:
		return errors.New("Task already has this status")
	default:
		target[1] = state
	}
	return d.Push(m)
}

func (m *Manifest) dashboardTasks(create bool) (*Component, error) {
	pos, multiple := m.findComponent(func(c *Component) bool { return c.Kind == dashboardTable && dashboardTitleKey(c.Label) == "tasks" })
	if multiple {
		return nil, errors.New("Choose a dashboard with only one Tasks table")
	}
	columns := []string{"Task", "Status"}
	if pos.siblings != nil {
		table := &(*pos.siblings)[pos.index]
		if table.Label != "Tasks" || !slices.Equal(table.Columns, columns) {
			return nil, errors.New("Use a Tasks table with Task and Status columns")
		}
		return table, nil
	}
	if !create {
		return nil, errors.New("Add a task first")
	}
	view := &m.View
	if len(m.View) == 1 && m.View[0].Kind == dashboardTabs {
		view = &m.View[0].Children[0].Children
	}
	*view = append(*view, Component{Kind: dashboardTable, Label: "Tasks", Columns: columns})
	return &(*view)[len(*view)-1], nil
}

// TaskSnapshot contains only the selected task's saved title and status.
type TaskSnapshot struct{ Title, Status string }

// DashboardTask reads one unambiguous task without creating a table.
func (m Manifest) DashboardTask(title string) (TaskSnapshot, error) {
	if m.SchemaVersion != dashboardVersion || Validate(m) != nil {
		return TaskSnapshot{}, errors.New("Choose a valid dashboard")
	}
	table, err := m.dashboardTasks(false)
	if err != nil {
		return TaskSnapshot{}, err
	}
	row, err := table.taskRow(title)
	if err != nil {
		return TaskSnapshot{}, err
	}
	if row == nil {
		return TaskSnapshot{}, errors.New("Choose an existing task")
	}
	return TaskSnapshot{Title: row[0], Status: row[1]}, nil
}

// Validate all rows, even after a match, to catch ambiguous task names.
func (table *Component) taskRow(title string) ([]string, error) {
	if !label(title) {
		return nil, errors.New("Use a task name of 1–80 bytes")
	}
	taskKey := dashboardTitleKey(title)
	seen := make(map[string]bool)
	var target []string
	for _, row := range table.Rows {
		key := dashboardTitleKey(row[0])
		if !label(row[0]) || seen[key] {
			return nil, errors.New("Use distinct, nonempty task names")
		}
		seen[key] = true
		switch row[1] {
		case taskToDo, taskInProgress, taskDone:
		default:
			return nil, errors.New("Use To do, In progress or Done in the Status column")
		}
		if key == taskKey {
			target = row
		}
	}

	return target, nil
}
