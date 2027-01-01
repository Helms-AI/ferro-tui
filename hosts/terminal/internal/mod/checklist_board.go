package mod

import "errors"

// ProjectBoardWithTasks seeds the bundled Work tab without registering the
// preview, invoking its actions or adding commands from checklist text.
func ProjectBoardWithTasks(title string, tasks []TaskSnapshot) (Manifest, error) {
	templates, err := DashboardTemplates()
	if err != nil {
		return Manifest{}, err
	}
	for _, board := range templates {
		if board.Title != "Project board" {
			continue
		}
		board.Title = title
		if err := board.appendChecklist(tasks); err != nil {
			return Manifest{}, err
		}
		if err := Validate(board); err != nil {
			return Manifest{}, err
		}
		return board, nil
	}
	return Manifest{}, errors.New("Project board template unavailable")
}
