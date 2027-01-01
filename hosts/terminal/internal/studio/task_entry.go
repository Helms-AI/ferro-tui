package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

const taskEntryMenu = "New project task"

func (w *workspace) enterTask(s taskSelection, title string) {
	w.menuAt(taskEntryMenu)
	w.field(taskEntryMenu, func(value string) {
		e := w.taskBoard(s)
		if e == nil {
			return
		}
		// Validate the complete candidate before replacing the title field. A
		// duplicate or oversized task can be corrected without losing typed text.
		preview := revisionManifest(*e)
		var check mod.Draft
		err := check.Push(preview)
		if err == nil {
			err = check.EditDashboardTask(mod.TaskAdd, value)
		}
		if err != nil {
			w.enterTask(s, value)
			w.notice = err.Error()
			return
		}
		s.row.Title = value
		w.editTask(s, e, "Add task", mod.TaskAdd)
	})
	w.query.set(title)
}

func (w *workspace) taskBoard(s taskSelection) *mod.Entry {
	if !w.canPreviewTemplate() {
		return nil
	}
	e, err := w.verifiedDashboardSource(s.board.id)
	if err != nil || !s.board.matches(e) || w.mods.catalogIndex().duplicatePaths[e.Path] || w.draft.text() != s.draft {
		w.notice = "Dashboard or draft changed · Open tasks again"
		return nil
	}
	return e
}

func (w *workspace) editTask(s taskSelection, e *mod.Entry, label string, edit mod.TaskEdit) {
	if w.reviseMod(*e) {
		b := &w.mods.builder
		b.instruction.set(label + " " + s.row.Title)
		if w.previewTaskChange(edit, s.row.Title) && s.fromChat {
			w.draft.set("")
		}
	}
}
