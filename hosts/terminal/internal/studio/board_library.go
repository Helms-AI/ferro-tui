package studio

import (
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const projectBoardsMenu = "Project boards"

var boardPickerRequest = regexp.MustCompile(`(?i)^(?:please +)?(?:show|list) +(?:me +)?(?:my +)?(?:project +boards|` + taskScopePattern + ` +tasks)[.!?]?$`)

func (w *workspace) browseProjectBoards(text string) bool {
	match := boardPickerRequest.FindStringSubmatch(strings.TrimSpace(text))
	if match == nil {
		return false
	}
	if w.menu != "" || w.active().Pane != "chat" || w.binding(w.active()).active() || !w.canPreviewTemplate() {
		return true
	}
	w.showProjectBoards(taskScopeFor(match[1]))
	return true
}

func (w *workspace) showProjectBoards(scope mod.TaskScope) {
	draft := w.draft.text()
	w.menuAt(projectBoardsMenu)
	w.mods.taskTarget.scope = scope
	index := w.mods.catalogIndex()
	for _, ref := range w.dashboardSnapshot() {
		if positions := index.byID[ref.id]; len(positions) == 1 && !index.duplicatePaths[ref.path] && w.mods.entries[positions[0]].OffersTasks(scope) {
			w.mods.library = append(w.mods.library, ref)
		}
	}
	w.mods.libraryChoice = func(ref libraryRef) {
		if w.active().Pane != "chat" || w.binding(w.active()).active() || w.draft.text() != draft {
			w.notice = "Chat changed · Reopen project boards"
			return
		}
		if !w.canPreviewTemplate() {
			return
		}
		e, err := w.verifiedDashboardSource(ref.id)
		if err != nil || !ref.matches(e) || w.mods.catalogIndex().duplicatePaths[ref.path] {
			w.notice = "Board changed · Reopen project boards"
			return
		}
		query := w.query.text()
		w.openTaskList(e, true, scope, &query)
	}
}

func (w *workspace) returnToProjectBoards(s taskSelection) {
	if !w.taskOriginCurrent(s) || w.draft.text() != s.draft || !w.canPreviewTemplate() {
		w.dismissMenuTo("")
		return
	}
	w.showProjectBoards(s.scope)
	w.restoreLibrarySelection(*s.boardQuery, s.board)
}
