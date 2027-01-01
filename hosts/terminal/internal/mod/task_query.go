package mod

import (
	"errors"
	"slices"
	"strings"
)

// TaskQuery selects saved tasks by status and a literal, case-insensitive
// substring of the title and status. An empty scope includes every status.
type TaskQuery struct {
	Scope  TaskScope
	Filter string
}

// QueryTasks validates the entire board and returns matches in saved order.
// A valid query with no matching tasks succeeds with an empty result.
func (m Manifest) QueryTasks(q TaskQuery) ([]TaskSnapshot, error) {
	var status string
	switch q.Scope {
	case "", TasksOpen:
	case TasksActive:
		status = taskInProgress
	case TasksPending:
		status = taskToDo
	case TasksCompleted:
		status = taskDone
	default:
		return nil, errors.New("Choose open, active, pending or completed tasks")
	}
	tasks, err := m.DashboardTasks()
	if err != nil {
		return nil, err
	}
	filter := strings.ToLower(q.Filter)
	return slices.DeleteFunc(tasks, func(task TaskSnapshot) bool {
		if q.Scope == TasksOpen && task.Status != taskToDo && task.Status != taskInProgress {
			return true
		}
		if status != "" && task.Status != status {
			return true
		}
		return filter != "" && !strings.Contains(strings.ToLower(task.Title+" "+task.Status), filter)
	}), nil
}
