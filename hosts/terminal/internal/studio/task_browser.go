package studio

import (
	"errors"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const taskListMenu = "Project tasks"
const taskActionsMenu = "Task actions"

type taskSelection struct {
	priorSearch *taskSearch
	marks       mod.TaskMarks
	boardQuery  *string // nil when opened directly, empty for an unfiltered picker
	boundPane   string
	scope       mod.TaskScope
	board       libraryRef
	row         mod.TaskSnapshot
	draft       string
	fromChat    bool
}

func (w *workspace) browseTasks(text string) bool {
	board, scope, matched, err := parseTaskView(text)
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
	w.openTaskList(e, true, scope, nil)
	return true
}

func (w *workspace) openTaskList(e *mod.Entry, fromChat bool, scope mod.TaskScope, boardQuery *string) {
	var tasks []mod.TaskSnapshot
	var err error
	if scope != "" {
		tasks, err = e.Manifest.ScopedDashboardTasks(scope)
		if err != nil {
			w.notice = err.Error()
			return
		}
	} else {
		tasks, err = e.Manifest.DashboardTasks()
	}
	if err != nil && !errors.Is(err, mod.ErrNoTaskTable) {
		w.notice = err.Error()
		return
	}
	target := taskSelection{boardQuery: boardQuery, scope: scope, board: libraryRef{e.Name, e.ID, e.Path, e.Digest}, draft: w.draft.text(), fromChat: fromChat}
	if !fromChat && w.binding(w.active()).active() {
		target.boundPane = w.active().Pane
	}
	if len(tasks) == 0 {
		w.enterTask(target, "")
		w.notice = "Add a task first"
		return
	}
	w.menuAt(taskListMenu)
	w.mods.taskTarget = target
	rows := make([]option, len(tasks))
	for i, row := range tasks {
		selection := target
		selection.row = row
		rows[i] = option{row.Title, row.Status, func() {
			if w.menu == taskListMenu && i < len(w.mods.formChoices) && &w.mods.formChoices[i] == &rows[i] {
				selection.marks = w.mods.taskTarget.marks
				selection.priorSearch = w.mods.taskTarget.priorSearch
				w.chooseTask(selection)
			}
		}}
	}
	w.mods.formChoices = rows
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
			if !current(i) {
				return
			}
			if e := w.taskBoard(s); e != nil {
				w.editTask(s, e, label, edit)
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
	if _, err := w.questionTargets(nil); err == nil && w.canAskAboutTasks(s) {
		index := len(rows)
		rows = append(rows, option{"Ask agents", "Review", func() {
			if current(index) {
				w.askAboutSelection(s, filter, choice)
			}
		}})
	}
	rows = append(rows, option{"Back to tasks", "", func() {
		if !current(len(rows) - 1) {
			return
		}
		w.menuAt(taskListMenu)
		w.mods.formChoices = previous
		w.mods.taskTarget = s
		w.query.set(filter)
		w.choice = choice
	}})
	w.mods.formChoices = rows
}
