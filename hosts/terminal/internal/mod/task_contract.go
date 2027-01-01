package mod

import "slices"

const taskTableLabel = "Tasks"

func taskColumns() []string { return []string{"Task", "Status"} }

var taskStatuses = map[TaskScope][]string{
	"":             {taskToDo, taskInProgress, taskDone},
	TasksOpen:      {taskToDo, taskInProgress},
	TasksActive:    {taskInProgress},
	TasksPending:   {taskToDo},
	TasksCompleted: {taskDone},
}

// TaskContract describes a saved task table and its supported views.
type TaskContract struct {
	Version         int        `json:"version"`
	DashboardSchema int        `json:"dashboard_schema"`
	Table           string     `json:"table"`
	Columns         []string   `json:"columns"`
	MaxRows         int        `json:"max_rows"`
	Views           []TaskView `json:"views"`
}

// TaskView describes a host navigation destination and the statuses it selects.
type TaskView struct {
	Destination DestinationID `json:"destination"`
	Label       string        `json:"label"`
	Statuses    []string      `json:"statuses"`
}

// TaskCapabilities returns an independent snapshot of the task contract.
func TaskCapabilities() TaskContract {
	c := TaskContract{Version: 1, DashboardSchema: dashboardVersion, Table: taskTableLabel, Columns: taskColumns(), MaxRows: dashboardMaxRows}
	for _, dest := range dashboardDestinations {
		scope, ok := dest.taskScope()
		if !ok {
			continue
		}
		c.Views = append(c.Views, TaskView{Destination: dest.ID, Label: dest.Label, Statuses: slices.Clone(taskStatuses[scope])})
	}
	return c
}
