package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

const taskListMenu = "Project tasks"
const taskActionsMenu = "Task actions"

type taskSelection struct {
	board libraryRef
	row   mod.TaskSnapshot
	draft string
}

func (w *workspace) browseTasks(text string) bool {
	board, matched, err := parseTaskBrowser(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.menu != "" || w.active().Pane != "chat" || !w.canPreviewTemplate() {
		return true
	}
	e, err := w.verifiedDashboardSource(board)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	tasks, err := e.Manifest.DashboardTasks()
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if len(tasks) == 0 {
		w.notice = "Add a task first"
		return true
	}
	ref := libraryRef{e.Name, e.ID, e.Path, e.Digest}
	w.menuAt(taskListMenu)
	rows := make([]option, len(tasks))
	for i, row := range tasks {
		selection := taskSelection{ref, row, w.draft.text()}
		rows[i] = option{row.Title, row.Status, func() {
			if w.menu == taskListMenu && i < len(w.mods.formChoices) && &w.mods.formChoices[i] == &rows[i] {
				w.chooseTask(selection)
			}
		}}
	}
	w.mods.formChoices = rows
	return true
}

func (w *workspace) chooseTask(s taskSelection) {
	previous, filter, choice := w.mods.formChoices, w.query.text(), w.choice
	w.menuAt(taskActionsMenu)
	w.mods.taskTitle = s.row.Title
	var rows []option
	current := func(i int) bool {
		return w.menu == taskActionsMenu && i < len(w.mods.formChoices) && &w.mods.formChoices[i] == &rows[i]
	}
	add := func(label string, edit mod.TaskEdit) {
		i := len(rows)
		rows = append(rows, option{label, "Preview", func() {
			if !current(i) || !w.canPreviewTemplate() {
				return
			}
			e, err := w.verifiedDashboardSource(s.board.id)
			if err != nil || !s.board.matches(e) || w.mods.catalogIndex().duplicatePaths[e.Path] || w.draft.text() != s.draft {
				w.notice = "Dashboard or draft changed · Open tasks again"
				return
			}
			if w.reviseMod(*e) {
				b := &w.mods.builder
				b.instruction.set(label + " " + s.row.Title)
				if w.previewTaskChange(edit, s.row.Title) {
					w.draft.set("")
				}
			}
		}})
	}
	if s.row.Status == "To do" {
		add("Start task", mod.TaskStart)
	}
	if s.row.Status != "Done" {
		add("Complete task", mod.TaskComplete)
	}
	if s.row.Status != "To do" {
		add("Reopen task", mod.TaskReopen)
	}
	if _, err := w.questionTargets(nil); err == nil && w.canAskAgents() {
		index := len(rows)
		rows = append(rows, option{"Ask agents", "Review", func() {
			if current(index) {
				w.askAboutSelection(s)
			}
		}})
	}
	rows = append(rows, option{"Back to tasks", "", func() {
		if !current(len(rows) - 1) {
			return
		}
		w.menuAt(taskListMenu)
		w.mods.formChoices = previous
		w.query.set(filter)
		w.choice = choice
	}})
	w.mods.formChoices = rows
}
