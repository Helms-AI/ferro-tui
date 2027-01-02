package mod

import (
	"errors"
	"slices"
	"strings"
)

// ErrNoTaskTable identifies a valid dashboard without a Tasks table.
var ErrNoTaskTable = errors.New("Add a task first")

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

func isTaskTable(c *Component) bool {
	return c.Kind == dashboardTable && dashboardTitleKey(c.Label) == dashboardTitleKey(taskTableLabel)
}

func (m *Manifest) dashboardTasks(create bool) (*Component, error) {
	pos, multiple := m.findComponent(isTaskTable)
	if multiple {
		return nil, errors.New("Choose a dashboard with only one Tasks table")
	}
	columns := taskColumns()
	if pos.siblings != nil {
		table := &(*pos.siblings)[pos.index]
		if table.Label != taskTableLabel || !slices.Equal(table.Columns, columns) {
			return nil, errors.New("Use a Tasks table with Task and Status columns")
		}
		return table, table.validateTasks()
	}
	if !create {
		return nil, ErrNoTaskTable
	}
	view := &m.View
	if len(m.View) == 1 && m.View[0].Kind == dashboardTabs {
		view = &m.View[0].Children[0].Children
	}
	*view = append(*view, Component{Kind: dashboardTable, Label: taskTableLabel, Columns: columns})
	return &(*view)[len(*view)-1], nil
}

// TaskSnapshot contains only the selected task's saved title and status.
type TaskSnapshot struct{ Title, Status string }

func (m Manifest) savedTasks() (*Component, error) {
	if m.SchemaVersion != dashboardVersion || Validate(m) != nil {
		return nil, errors.New("Choose a valid dashboard")
	}
	return m.dashboardTasks(false)
}

// DashboardTasks returns independent task snapshots in saved row order.
func (m Manifest) DashboardTasks() ([]TaskSnapshot, error) {
	table, err := m.savedTasks()
	if err != nil {
		return nil, err
	}
	tasks := make([]TaskSnapshot, len(table.Rows))
	for i, row := range table.Rows {
		tasks[i] = TaskSnapshot{Title: row[0], Status: row[1]}
	}
	return tasks, nil
}

// TaskScope selects a named subset of saved dashboard tasks.
type TaskScope string

const (
	TasksOpen      TaskScope = "Open tasks"
	TasksActive    TaskScope = "Active tasks"
	TasksPending   TaskScope = "Pending tasks"
	TasksCompleted TaskScope = "Completed tasks"
)

// OpenDashboardTasks returns the remaining tasks in saved row order.
func (m Manifest) OpenDashboardTasks() ([]TaskSnapshot, error) {
	return m.ScopedDashboardTasks(TasksOpen)
}

// ScopedDashboardTasks validates the entire table before filtering in saved order.
func (m Manifest) ScopedDashboardTasks(scope TaskScope) ([]TaskSnapshot, error) {
	var empty string
	switch scope {
	case TasksOpen:
		empty = "No open tasks · Add or reopen a task first"
	case TasksActive:
		empty = "No active tasks · Start a task first"
	case TasksPending:
		empty = "No pending tasks · Add or reopen a task first"
	case TasksCompleted:
		empty = "No completed tasks · Complete a task first"
	default:
		return nil, errors.New("Choose open, active, pending or completed tasks")
	}
	tasks, err := m.QueryTasks(TaskQuery{Scope: scope})
	if err != nil {
		return nil, err
	}
	if len(tasks) == 0 {
		return nil, errors.New(empty)
	}
	return tasks, nil
}

// DashboardTask reads one unambiguous task without creating a table.
func (m Manifest) DashboardTask(title string) (TaskSnapshot, error) {
	table, err := m.savedTasks()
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

func (table *Component) taskRow(title string) ([]string, error) {
	if !label(title) {
		return nil, errors.New("Use a task name of 1–80 bytes")
	}
	taskKey := dashboardTitleKey(title)
	for _, row := range table.Rows {
		if dashboardTitleKey(row[0]) == taskKey {
			return row, nil
		}
	}
	return nil, nil
}

func (table *Component) validateTaskTitles() error {
	seen := make(map[string]bool, len(table.Rows))
	for _, row := range table.Rows {
		key := dashboardTitleKey(row[0])
		if !label(row[0]) || seen[key] {
			return errors.New("Use distinct, nonempty task names")
		}
		seen[key] = true
	}
	return nil
}

// Validate the entire table before exposing any row to readers or edits.
func (table *Component) validateTasks() error {
	if err := table.validateTaskTitles(); err != nil {
		return err
	}
	for _, row := range table.Rows {
		if !slices.Contains(taskStatuses[""], row[1]) {
			return errors.New("Use To do, In progress or Done in the Status column")
		}
	}
	return nil
}
