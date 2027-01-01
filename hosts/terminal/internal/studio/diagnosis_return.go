package studio

import (
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Keep only the selected identity, never the old menu's catalog or callbacks.
type diagnosisReturn struct {
	menu, query string
	target      mod.DestinationID
	selected    libraryRef
}

func (w *workspace) captureDiagnosisReturn() *diagnosisReturn {
	if w.menu != linkHealthMenu && w.menu != dashboardUsageMenu {
		return nil
	}
	rows := w.libraryResults()
	if w.choice < 0 || w.choice >= len(rows) {
		return nil
	}
	for _, ref := range w.mods.library {
		if ref.id == rows[w.choice].detail {
			return &diagnosisReturn{menu: w.menu, query: w.query.text(), target: w.mods.usageTarget, selected: ref}
		}
	}
	return nil
}

func (w *workspace) restoreDiagnosisReturn(back *diagnosisReturn) bool {
	if back == nil {
		return false
	}
	switch back.menu {
	case linkHealthMenu:
		w.browseBrokenLinks()
	case dashboardUsageMenu:
		w.showDashboardUsage(back.target)
	default:
		return false
	}
	w.query.set(back.query)
	if slices.Contains(w.mods.library, back.selected) {
		for i, row := range w.libraryResults() {
			if row.detail == back.selected.id {
				w.choice = i
				break
			}
		}
	}
	return true
}
