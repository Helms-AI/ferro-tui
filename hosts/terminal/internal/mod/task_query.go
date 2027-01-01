package mod

import (
	"bytes"
	"errors"
	"math/bits"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// TaskMarks tracks zero-based positions in saved status order before text filtering.
type TaskMarks uint32

// Toggle returns updated marks, ignoring indices outside the task table.
func (m TaskMarks) Toggle(index int) TaskMarks {
	if index < 0 || index >= dashboardMaxRows {
		return m
	}
	return m ^ (1 << index)
}

// Contains reports whether the scoped row is marked.
func (m TaskMarks) Contains(index int) bool {
	return index >= 0 && index < dashboardMaxRows && m&(1<<index) != 0
}

// Count returns the number of marked rows.
func (m TaskMarks) Count() int { return bits.OnesCount32(uint32(m)) }

// TaskQuery selects saved tasks by status and either marked positions or a
// literal, case-insensitive substring of the title and status. An empty scope
// includes every status.
type TaskQuery struct {
	Scope  TaskScope
	Filter string
	Marked TaskMarks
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
	if q.Marked != 0 {
		if q.Filter != "" {
			return nil, errors.New("Choose marked tasks or a search filter")
		}
		selected := make([]TaskSnapshot, 0, q.Marked.Count())
		index := 0
		for _, task := range tasks {
			if !slices.Contains(statuses, task.Status) {
				continue
			}
			if q.Marked.Contains(index) {
				selected = append(selected, task)
			}
			index++
		}
		if len(selected) != q.Marked.Count() {
			return nil, errors.New("Marked tasks changed · select them again")
		}
		return selected, nil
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
