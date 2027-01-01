package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

func (w *workspace) replyBoard(name string) (libraryRef, bool) {
	e, err := w.verifiedDashboardSource(name)
	if err != nil {
		w.notice = err.Error()
		return libraryRef{}, false
	}
	if w.mods.catalogIndex().duplicatePaths[e.Path] {
		w.notice = "Multiple Mods share this file · Check F9"
		return libraryRef{}, false
	}
	return libraryRef{e.Name, e.ID, e.Path, e.Digest}, true
}

// Compute the complete revision off-screen. Reject a changed destination
// before opening the editor or consuming the user's request.
func (w *workspace) previewBoardChange(target libraryRef, change func(*mod.Draft) error) *modBuilder {
	e, err := w.verifiedDashboardSource(target.id)
	if err != nil || !target.matches(e) || w.mods.catalogIndex().duplicatePaths[e.Path] {
		w.notice = revisionChanged
		return nil
	}
	var history mod.Draft
	if err := history.Push(revisionManifest(*e)); err != nil {
		w.notice = err.Error()
		return nil
	}
	if err := change(&history); err != nil {
		w.notice = err.Error()
		return nil
	}
	if !w.reviseMod(*e) {
		return nil
	}
	b := &w.mods.builder
	b.history = history
	next, _ := history.Current()
	b.showRevision(w.draft.text(), next)
	w.draft.set("")
	return b
}
