package mod

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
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
	statuses, ok := taskStatuses[q.Scope]
	if !ok {
		return nil, errors.New("Choose open, active, pending or completed tasks")
	}
	tasks, err := m.DashboardTasks()
	if err != nil {
		return nil, err
	}
	filter := []byte(strings.ToLower(q.Filter))
	row := make([]byte, 0, 128)
	return slices.DeleteFunc(tasks, func(task TaskSnapshot) bool {
		if !slices.Contains(statuses, task.Status) {
			return true
		}
		if len(filter) == 0 {
			return false
		}
		// Reuse one buffer for the same lowercase title and status shown in task search.
		row = row[:0]
		for _, r := range task.Title {
			row = utf8.AppendRune(row, unicode.ToLower(r))
		}
		row = append(row, ' ')
		for _, r := range task.Status {
			row = utf8.AppendRune(row, unicode.ToLower(r))
		}
		return !bytes.Contains(row, filter)
	}), nil
}
