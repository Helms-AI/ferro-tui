package studio

import (
	"slices"
	"strings"
)

const dashboardLibrary = "Saved dashboards"

func (w *workspace) browseSavedDashboards() {
	w.menuAt(dashboardLibrary)
	w.mods.library = w.dashboardSnapshot()
}

func (w *workspace) dashboardMatch() bool {
	query := strings.ToLower(w.query.text())
	return slices.ContainsFunc(w.mods.library, func(ref dashboardRef) bool {
		return query == "" || strings.Contains(strings.ToLower(ref.name+" "+ref.id), query)
	})
}
