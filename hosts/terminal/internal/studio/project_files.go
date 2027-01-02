package studio

import (
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const projectFilesMenu = "Project files"

func (w *workspace) openProjectFiles(e *mod.Entry) {
	if w.prefs.Panes["source"].active() {
		w.notice = "Restore the Source pane to open files"
		return
	}
	if len(w.files) == 0 {
		w.notice = "No Ferro files in this project"
		return
	}
	pane, dir := w.active(), w.dir
	w.menuAt(projectFilesMenu)
	rows := make([]option, len(w.files))
	for i, file := range w.files {
		rows[i] = option{file, "", func() {
			if w.menu != projectFilesMenu || i >= len(w.mods.formChoices) || &w.mods.formChoices[i] != &rows[i] {
				return
			}
			current, err := w.verifiedDashboardSource(e.ID)
			if err != nil || current.Path != e.Path || current.Digest != e.Digest || dir != w.dir || w.active() != pane || (pane.Mod != e.ID && w.boundDashboard(pane) != current) || w.prefs.Panes["source"].active() {
				w.menuAt("")
				w.notice = "Workspace changed · Reopen Project files"
				return
			}
			w.openProjectSelection(file)
		}}
	}
	w.mods.formChoices = rows
}

// A replacement for Project follows the workspace selection like the original.
// A standalone dashboard keeps its own beside preview.
func (w *workspace) openProjectSelection(file string) {
	if w.active().Pane == "files" {
		leaves := w.layout.leaves()
		if index := projectSourceIndex(leaves, file); index >= 0 {
			w.menuAt("")
			text, err := w.readSource(file)
			if err != nil {
				w.notice = err.Error()
				return
			}
			state := leaves[index].local()
			if state.pinned == "" {
				w.file, w.source = slices.Index(w.files, file), text
				w.sourceFor(state)
			} else if state.text != text {
				state.text = text
				state.find(state.query)
			}
			w.focus, w.zoom = index, false
			return
		}
	}
	w.openFile(file, true)
}
