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
	return m.taskHandoff(scope, nil)
}

// TaskHandoffWith snapshots a task scope using a verified saved workflow.
func (m Manifest) TaskHandoffWith(scope TaskScope, workflow Entry) (Manifest, error) {
	return m.taskHandoff(scope, &workflow)
}

func (m Manifest) taskHandoff(scope TaskScope, workflow *Entry) (Manifest, error) {
	tasks, err := m.ScopedDashboardTasks(scope)
	if err != nil {
		return Manifest{}, err
	}
	return taskHandoffForm(string(scope), tasks, workflow)
}

// TaskViewHandoff snapshots only the tasks matching a saved task list view.
func (m Manifest) TaskViewHandoff(q TaskQuery) (Manifest, error) {
	return m.taskViewHandoff(q, nil)
}

// TaskViewHandoffWith snapshots selected tasks using a verified saved workflow.
func (m Manifest) TaskViewHandoffWith(q TaskQuery, workflow Entry) (Manifest, error) {
	return m.taskViewHandoff(q, &workflow)
}

func (m Manifest) taskViewHandoff(q TaskQuery, workflow *Entry) (Manifest, error) {
	tasks, err := m.QueryTasks(q)
	if err != nil {
		return Manifest{}, err
	}
	if len(tasks) == 0 {
		return Manifest{}, errors.New("No matching tasks")
	}
	return taskHandoffForm("Selected tasks", tasks, workflow)
}

func taskHandoffForm(heading string, tasks []TaskSnapshot, workflow *Entry) (Manifest, error) {
	var text strings.Builder
	fmt.Fprintf(&text, "## %s\n\n", heading)
	for _, task := range tasks {
		// Saved titles must remain literal when the form is filled in.
		if slot.MatchString(task.Title) {
			return Manifest{}, errors.New("Remove field placeholders from task titles before creating a handoff")
		}
		fmt.Fprintf(&text, "- %s · %s\n", task.Title, task.Status)
	}
	var form Manifest
	var err error
	if workflow == nil {
		form, err = bundledTaskHandoff()
	} else {
		form, err = workflow.FormTemplate("Task handoff")
	}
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
