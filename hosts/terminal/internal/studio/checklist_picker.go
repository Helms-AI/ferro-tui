package studio

const boardChoiceMenu = "Choose a dashboard"

// Freeze the reply and destination list separately. The revision path also
// verifies the selected file on disk before showing a local preview.
func (w *workspace) chooseChecklistBoard(body string, current func() bool) {
	tasks, err := checklistTasks(body)
	if err != nil {
		w.notice = err.Error()
		return
	}
	w.menuAt(boardChoiceMenu)
	w.mods.library = w.dashboardSnapshot()
	w.mods.libraryChoice = func(ref libraryRef) {
		if !current() {
			w.notice = "Reply changed · Reopen commands"
			return
		}
		if w.canPreviewTemplate() {
			w.addChecklistPreview(ref, tasks, "Add checklist to board")
		}
	}
}
