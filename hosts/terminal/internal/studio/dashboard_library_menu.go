package studio

import (
	"slices"
	"strings"
)

const dashboardLibrary = "Saved dashboards"
const workflowLibrary = "Saved workflows"

func (w *workspace) browseSavedDashboards() {
	w.menuAt(dashboardLibrary)
	w.mods.library = w.dashboardSnapshot()
}

func (w *workspace) browseSavedWorkflows() {
	if w.canPreviewTemplate() {
		w.menuAt(workflowLibrary)
		w.mods.library = w.workflowSnapshot()
	}
}

func (w *workspace) libraryMenu() bool {
	return w.menu == dashboardLibrary || w.menu == workflowLibrary
}

func (w *workspace) libraryMatch() bool {
	query := strings.ToLower(w.query.text())
	return slices.ContainsFunc(w.mods.library, func(ref libraryRef) bool {
		return query == "" || strings.Contains(strings.ToLower(ref.name+" "+ref.id), query)
	})
}
