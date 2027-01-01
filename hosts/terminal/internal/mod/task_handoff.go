package mod

import (
	_ "embed"
	"errors"
	"fmt"
	"strings"
)

//go:embed task_handoff.json
var taskHandoffSource string

var bundledTaskHandoff = bundledForm("Task handoff", taskHandoffSource)

// TaskHandoff snapshots a named task scope into a new render-only form draft.
func (m Manifest) TaskHandoff(scope TaskScope) (Manifest, error) {
	tasks, err := m.ScopedDashboardTasks(scope)
	if err != nil {
		return Manifest{}, err
	}
	return taskHandoffForm(string(scope), tasks)
}

// TaskViewHandoff snapshots only the tasks matching a saved task list view.
func (m Manifest) TaskViewHandoff(q TaskQuery) (Manifest, error) {
	tasks, err := m.QueryTasks(q)
	if err != nil {
		return Manifest{}, err
	}
	if len(tasks) == 0 {
		return Manifest{}, errors.New("No matching tasks")
	}
	return taskHandoffForm("Selected tasks", tasks)
}

func taskHandoffForm(heading string, tasks []TaskSnapshot) (Manifest, error) {
	var text strings.Builder
	fmt.Fprintf(&text, "## %s\n\n", heading)
	for _, task := range tasks {
		// Saved titles must remain literal when the form is filled in.
		if slot.MatchString(task.Title) {
			return Manifest{}, errors.New("Remove field placeholders from task titles before creating a handoff")
		}
		fmt.Fprintf(&text, "- %s · %s\n", task.Title, task.Status)
	}
	form, err := bundledTaskHandoff()
	if err != nil {
		return Manifest{}, err
	}
	text.WriteByte('\n')
	text.WriteString(form.Template)
	form.Template = text.String()
	var draft Draft
	if err := draft.Push(form); err != nil {
		return Manifest{}, err
	}
	return form, nil
}
