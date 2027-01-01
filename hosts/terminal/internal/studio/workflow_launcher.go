package studio

import (
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const launcherMenu = "Choose workflows"

const dashboardLauncherMenu = "Choose dashboards"

func (w *workspace) choosingLauncher() bool {
	return w.menu == packSelectionMenu || w.menu == launcherMenu || w.menu == dashboardLauncherMenu
}

func (w *workspace) markingLibrary() bool {
	return w.choosingLauncher() || (w.menu == dashboardStarterMenu || w.menu == starterMenu) && w.mods.launcher.compose
}

type modLauncher struct {
	review  []option
	back    int
	compose bool
	request string
	marked  []libraryRef
}

func (w *workspace) chooseLauncher(menu string) {
	if !w.canPreviewTemplate() {
		return
	}
	w.menuAt(menu)
	if menu == packSelectionMenu || menu == dashboardLauncherMenu {
		w.mods.library = w.dashboardSnapshot()
	} else {
		w.mods.library = w.workflowSnapshot()
	}
	w.mods.launcher.request = w.draft.text()
}

func (w *workspace) toggleLauncher() {
	rows := w.libraryResults()
	if w.choice < 0 || w.choice >= len(rows) {
		return
	}
	search := &w.mods.librarySearch
	i := w.choice
	if search.query != "" {
		i = search.indices[i]
	}
	ref := w.mods.library[i]
	l := &w.mods.launcher
	limit := mod.DashboardCapabilities().MaxComponents
	if l.compose {
		limit = 4
	}
	label := ref.name
	if j := slices.Index(l.marked, ref); j >= 0 {
		l.marked = slices.Delete(l.marked, j, j+1)
	} else {
		if len(l.marked) >= limit {
			w.notice = "Selection full · unmark an item first"
			return
		}
		l.marked = append(l.marked, ref)
		label = "✓ " + label
	}
	// Keep the search keys independent of selection marks.
	search.rows[i].label = label
	rows[w.choice].label = label
	w.notice = ""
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
	if w.menu == packSelectionMenu {
		w.reviewPackSelection(slices.Clone(refs))
		return
	}
	verify, build, label := w.verifiedWorkflowSource, mod.WorkflowDashboard, "Workflow"
	if w.menu == dashboardLauncherMenu {
		verify, build, label = w.verifiedDashboardSource, mod.DashboardLauncher, "Dashboard"
	}
	ids := make([]string, len(refs))
	for i, item := range refs {
		e, err := verify(item.id)
		if err != nil || !item.matches(e) {
			w.notice = label + " changed · reopen the picker"
			return
		}
		ids[i] = item.id
	}
	m, err := build(ids)
	if err != nil {
		w.notice = err.Error()
		return
	}
	if w.previewDashboardTemplate(m) {
		w.draft.set("")
	}
}
