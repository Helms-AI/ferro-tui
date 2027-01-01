package studio

import (
	"regexp"
	"strings"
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
	scope := taskScopeFor(match[1])
	draft := w.draft.text()
	w.menuAt(projectBoardsMenu)
	w.mods.taskTarget.scope = scope
	index := w.mods.catalogIndex()
	for _, ref := range w.dashboardSnapshot() {
		if positions := index.byID[ref.id]; len(positions) == 1 && !index.duplicatePaths[ref.path] && w.mods.entries[positions[0]].OffersTasks(scope) {
			w.mods.library = append(w.mods.library, ref)
		}
	}
	w.mods.boardChoice = func(ref libraryRef) {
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
		w.openTaskList(e, true, scope)
	}
	return true
}
