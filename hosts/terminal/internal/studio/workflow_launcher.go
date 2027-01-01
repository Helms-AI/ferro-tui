package studio

import (
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const launcherMenu = "Choose workflows"

type workflowLauncher struct {
	request string
	marked  []libraryRef
}

func (w *workspace) chooseLauncher() {
	if !w.canPreviewTemplate() {
		return
	}
	w.menuAt(launcherMenu)
	w.mods.library = w.workflowSnapshot()
	w.mods.launcher.request = w.draft.text()
}

func (w *workspace) toggleLauncher() {
	rows := w.libraryResults()
	if w.choice < 0 || w.choice >= len(rows) {
		return
	}
	id := rows[w.choice].detail
	l := &w.mods.launcher
	for i, ref := range w.mods.library {
		if ref.id != id {
			continue
		}
		label := ref.name
		if j := slices.Index(l.marked, ref); j >= 0 {
			l.marked = slices.Delete(l.marked, j, j+1)
		} else {
			if len(l.marked) >= mod.DashboardCapabilities().MaxComponents {
				w.notice = "Dashboard full · unmark a workflow first"
				return
			}
			l.marked = append(l.marked, ref)
			label = "✓ " + label
		}
		// Keep the search keys independent of selection marks.
		search := &w.mods.librarySearch
		search.rows[i].label = label
		rows[w.choice].label = label
		return
	}
}

func (w *workspace) previewLauncher(ref libraryRef) {
	if !w.canPreviewTemplate() {
		return
	}
	l := &w.mods.launcher
	if w.draft.text() != l.request {
		w.notice = "Draft changed · reopen the picker"
		return
	}
	refs := l.marked
	if len(refs) == 0 {
		refs = []libraryRef{ref}
	}
	ids := make([]string, len(refs))
	for i, item := range refs {
		e, err := w.verifiedWorkflowSource(item.id)
		if err != nil || !item.matches(e) {
			w.notice = "Workflow changed · reopen the picker"
			return
		}
		ids[i] = item.id
	}
	m, err := mod.WorkflowDashboard(ids)
	if err != nil {
		w.notice = err.Error()
		return
	}
	if w.previewDashboardTemplate(m) {
		w.draft.set("")
	}
}
