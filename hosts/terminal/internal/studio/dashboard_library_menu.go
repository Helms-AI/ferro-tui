package studio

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
	return w.menu == handoffMenu || w.menu == workflowStepMenu || w.menu == packInsertMenu || w.menu == dashboardStarterMenu || w.menu == starterMenu || w.menu == projectBoardsMenu || w.menu == boardChoiceMenu || w.menu == dashboardUsageMenu || w.menu == linkHealthMenu || w.menu == replacementMenu || w.choosingLauncher() || w.menu == dashboardLibrary || w.menu == workflowLibrary
}

func (w *workspace) libraryMatch() bool {
	return len(w.libraryResults()) > 0
}
