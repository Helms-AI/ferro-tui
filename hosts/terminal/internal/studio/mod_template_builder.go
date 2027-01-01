package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

func (w *workspace) canPreviewTemplate() bool {
	if w.busy != "" || w.parallel.busy() || w.confirm != nil || w.chat.waiting || len(w.chat.queue) > 0 {
		w.notice = "Finish pending requests first"
		return false
	}
	current := &w.mods.builder
	if w.menu == builderMenu || current.history.Revision() > 0 || current.stage != builderChat || current.instruction.text() != "" {
		w.notice = "Finish the current Mod draft first"
		return false
	}
	return true
}

// Templates enter the same draft history as provider designs. Nothing is
// registered or shared until the user reviews a save or an edit request.
func (w *workspace) previewDashboardTemplate(m mod.Manifest) bool {
	if !w.canPreviewTemplate() {
		return false
	}
	next := modBuilder{focus: true}
	if m.SchemaVersion != mod.DashboardCapabilities().SchemaVersion || next.history.Push(m) != nil {
		w.notice = "Invalid dashboard template"
		return false
	}
	preview, _ := next.history.Current()
	next.preview.update(preview)
	w.mods.builder = next
	w.menuAt(builderMenu)
	w.notice = ""
	return true
}
