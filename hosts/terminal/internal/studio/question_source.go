package studio

import (
	"errors"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

type questionSnapshot struct {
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
	e, err := w.verifiedDashboardSource(name)
	if err != nil {
		return questionSnapshot{}, err
	}
	if w.mods.catalogIndex().duplicatePaths[e.Path] {
		return questionSnapshot{}, errors.New("Multiple Mods share this file · Check F9")
	}
	rows, err := e.Manifest.ScopedDashboardTasks(scope)
	if err != nil {
		return questionSnapshot{}, err
	}
	var body strings.Builder
	for i, row := range rows {
		if i != 0 {
			body.WriteString("\n\n")
		}
		body.WriteString("Task: " + row.Title + "\nStatus: " + row.Status)
	}
	return questionSnapshot{id: e.ID, path: e.Path, digest: e.Digest, label: string(scope), body: body.String(), scope: scope}, nil
}
