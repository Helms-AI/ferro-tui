package studio

import (
	"errors"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

type questionSnapshot struct {
	taskView                            bool
	filter                              string
	component                           int
	provider                            agent.Provider
	id, path, digest, label, body, task string
	scope                               mod.TaskScope
}

// A task is a projection of a single saved row. Only the title and status
// are data for the provider. The board identity stays in the host.
func (w *workspace) questionSource(name, task string) (questionSnapshot, error) {
	if task == "" {
		return w.workflowQuestionSource(name)
	}
	e, err := w.verifiedDashboardSource(name)
	if err != nil {
		return questionSnapshot{}, err
	}
	row, err := e.Manifest.DashboardTask(task)
	if err != nil {
		return questionSnapshot{}, err
	}
	return questionSnapshot{id: e.ID, path: e.Path, digest: e.Digest, label: "Project task", task: row.Title, body: "Task: " + row.Title + "\nStatus: " + row.Status}, nil
}

// Keep task titles in the reviewed context. They are never interpreted as
// commands, recipient names or file mentions in the user's question.
func (w *workspace) captureQuestionSource(name, task string, scope mod.TaskScope) (questionSnapshot, error) {
	if scope == "" {
		return w.questionSource(name, task)
	}
	return w.taskRowsSource(name, scope, "")
}

// Only the displayed task rows enter the brief. Preserve the exact filter
// separately so the host can repeat the selection at send time.
func (w *workspace) taskViewSource(name string, scope mod.TaskScope, query string) (questionSnapshot, error) {
	snapshot, err := w.taskRowsSource(name, scope, query)
	if err != nil {
		return questionSnapshot{}, err
	}
	snapshot.taskView = true
	snapshot.filter = query
	snapshot.label = "Selected tasks"
	return snapshot, nil
}

func (w *workspace) taskRowsSource(name string, scope mod.TaskScope, query string) (questionSnapshot, error) {
	e, err := w.verifiedDashboardSource(name)
	if err != nil {
		return questionSnapshot{}, err
	}
	if w.mods.catalogIndex().duplicatePaths[e.Path] {
		return questionSnapshot{}, errors.New("Multiple Mods share this file · Check F9")
	}
	var rows []mod.TaskSnapshot
	if scope == "" {
		rows, err = e.Manifest.DashboardTasks()
	} else {
		rows, err = e.Manifest.ScopedDashboardTasks(scope)
	}
	if err != nil {
		return questionSnapshot{}, err
	}
	var body strings.Builder
	needle := strings.ToLower(query)
	for _, row := range rows {
		if !matchesMenuFilter(row.Title, row.Status, needle) {
			continue
		}
		if body.Len() != 0 {
			body.WriteString("\n\n")
		}
		body.WriteString("Task: " + row.Title + "\nStatus: " + row.Status)
	}
	if body.Len() == 0 {
		return questionSnapshot{}, errors.New("No matching tasks · Check the filter")
	}
	return questionSnapshot{id: e.ID, path: e.Path, digest: e.Digest, label: string(scope), body: body.String(), scope: scope}, nil
}
