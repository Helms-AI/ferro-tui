package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Keep only the selected identity, never the old menu's catalog or callbacks.
type diagnosisReturn struct {
	dependencies *dependencyBrowser
	menu, query  string
	target       mod.DestinationID
	selected     libraryRef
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
			return &diagnosisReturn{dependencies: w.mods.dependencies, menu: w.menu, query: w.query.text(), target: w.mods.usageTarget, selected: ref}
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
		w.mods.dependencies = back.dependencies
	default:
		return false
	}
	w.restoreLibrarySelection(back.query, back.selected)
	return true
}
