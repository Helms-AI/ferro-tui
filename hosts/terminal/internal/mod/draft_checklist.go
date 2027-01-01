package mod

import "errors"

// AddChecklist appends all tasks in one undoable change to the current dashboard.
func (d *Draft) AddChecklist(tasks []TaskSnapshot) error {
	board, ok := d.Current()
	if !ok || board.SchemaVersion != dashboardVersion {
		return errors.New("Open a dashboard preview first")
	}
	if err := board.appendChecklist(tasks); err != nil {
		return err
	}
	return d.Push(board)
}

// Operate only on a private preview copy. Check the combined table so a
// duplicate in either the incoming checklist or existing rows stops the edit.
func (board *Manifest) appendChecklist(tasks []TaskSnapshot) error {
	if len(tasks) == 0 || len(tasks) > 32 {
		return errors.New("Choose a checklist with 1–32 tasks")
	}
	table, err := board.dashboardTasks(true)
	if err != nil {
		return err
	}
	if len(table.Rows)+len(tasks) > 32 {
		return errors.New("Use up to 32 tasks in total")
	}
	for _, task := range tasks {
		if !label(task.Title) {
			return errors.New("Use a task name of 1–80 bytes")
		}
		table.Rows = append(table.Rows, []string{task.Title, task.Status})
	}
	return table.validateTasks()
}
