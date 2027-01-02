package studio

import (
	"slices"
	"strings"
)

// The library is frozen on open. Keep one set of callbacks and search keys
// for that snapshot, and only the most recent filtered result.
type librarySearch struct {
	first   *libraryRef
	menu    string
	rows    []option
	keys    []string
	query   string
	matches []option
	indices []int
}

// Callers treat these options as read-only, including the row chosen by mouse.
func (w *workspace) libraryResults() []option {
	refs := w.mods.library
	if len(refs) == 0 {
		return nil
	}
	search := &w.mods.librarySearch
	if search.first != &refs[0] || len(search.rows) != len(refs) || search.menu != w.menu {
		*search = librarySearch{first: &refs[0], menu: w.menu}
		switch w.menu {
		case workflowStepMenu, dashboardStarterMenu, starterMenu:
			search.rows = w.starterOptions()
		case packInsertMenu, projectBoardsMenu, handoffMenu, boardChoiceMenu:
			search.rows = w.libraryOptions(w.menu, w.mods.libraryChoice)
		case dashboardUsageMenu, linkHealthMenu:
			search.rows = w.libraryOptions(w.menu, w.diagnoseBrokenLink)
		case replacementMenu:
			search.rows = w.libraryOptions(w.menu, w.previewReplacement)
		case launcherMenu, dashboardLauncherMenu, packSelectionMenu:
			search.rows = w.libraryOptions(w.menu, w.previewLauncher)
		case workflowLibrary:
			search.rows = w.workflowOptions()
		case dashboardLibrary:
			search.rows = w.dashboardOptions()
		default:
			return nil
		}
		search.matches = search.rows
	}
	query := w.query.text()
	if query == search.query {
		return search.matches
	}
	search.query = query
	search.indices = search.indices[:0]
	if query == "" {
		search.matches = search.rows
		return search.rows
	}
	if search.keys == nil {
		search.keys = make([]string, len(search.rows))
		for i, ref := range refs {
			search.keys[i] = strings.ToLower(ref.name + " " + ref.id)
		}
	}
	needle := strings.ToLower(query)
	var matches []option
	for i, key := range search.keys {
		if strings.Contains(key, needle) {
			matches = append(matches, search.rows[i])
			if w.markingLibrary() || w.menu == workflowStepMenu || w.menu == workflowLibrary {
				search.indices = append(search.indices, i)
			}
		}
	}
	search.matches = matches
	return matches
}

func (w *workspace) restoreLibrarySelection(query string, selected libraryRef) {
	w.query.set(query)
	if slices.Contains(w.mods.library, selected) {
		for i, row := range w.libraryResults() {
			if row.detail == selected.id {
				w.choice = i
				break
			}
		}
	}
}
