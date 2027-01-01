package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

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
			w.openFile(file, true)
		}}
	}
	w.mods.formChoices = rows
}
