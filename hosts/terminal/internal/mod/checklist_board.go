package mod

import "errors"

// ProjectBoardWithTasks seeds the bundled Work tab without registering the
// preview, invoking its actions or adding commands from checklist text.
func ProjectBoardWithTasks(title string, tasks []TaskSnapshot) (Manifest, error) {
	if len(tasks) == 0 || len(tasks) > 32 {
		return Manifest{}, errors.New("Choose a checklist with 1–32 tasks")
	}
	templates, err := DashboardTemplates()
	if err != nil {
		return Manifest{}, err
	}
	for _, board := range templates {
		if board.Title != "Project board" {
			continue
		}
		board.Title = title
		table, err := board.dashboardTasks(true)
		if err != nil {
			return Manifest{}, err
		}
		table.Rows = make([][]string, len(tasks))
		for i, task := range tasks {
			table.Rows[i] = []string{task.Title, task.Status}
		}
		if _, err := board.savedTasks(); err != nil {
			return Manifest{}, err
		}
		return board, nil
	}
	return Manifest{}, errors.New("Project board template unavailable")
}
