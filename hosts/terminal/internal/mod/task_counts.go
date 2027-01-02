package mod

// TaskCounts summarizes one dashboard revision without retaining task titles.
// Its zero value means no valid task table was available.
type TaskCounts struct {
	active, pending, completed int
	available                  bool
}

// TaskCounts validates the saved table once for all status links.
func (m Manifest) TaskCounts() TaskCounts {
	tasks, err := m.DashboardTasks()
	if err != nil {
		return TaskCounts{}
	}
	counts := TaskCounts{available: true}
	for _, task := range tasks {
		switch task.Status {
		case taskInProgress:
			counts.active++
		case taskToDo:
			counts.pending++
		case taskDone:
			counts.completed++
		}
	}
	return counts
}

// Count returns the matching row count, including zero. Empty scope selects all tasks.
func (c TaskCounts) Count(scope TaskScope) (int, bool) {
	switch scope {
	case "":
		return c.active + c.pending + c.completed, c.available
	case TasksOpen:
		return c.active + c.pending, c.available
	case TasksActive:
		return c.active, c.available
	case TasksPending:
		return c.pending, c.available
	case TasksCompleted:
		return c.completed, c.available
	default:
		return 0, false
	}
}
