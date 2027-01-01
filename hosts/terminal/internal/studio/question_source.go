package studio

type questionSnapshot struct{ id, path, digest, label, body, task string }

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
