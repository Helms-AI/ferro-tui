package studio

import "strings"

const modGuideMenu = "Mod commands"

// Chat dispatch and follow-up editing must agree on which questions stay local.
func (w *workspace) guideFor(text string) string {
	switch {
	case strings.EqualFold(strings.TrimSuffix(strings.TrimSpace(text), "."), "Show Mod contributions"):
		return contributionGuide
	case showMenuMods.MatchString(text):
		return menuContributions
	case shortcutQuestion(text):
		return shortcutGuide
	case w.contractRequest(text):
		return contractGuide
	case strings.EqualFold(strings.TrimRight(strings.TrimSpace(text), ".!?"), "Show starter templates"):
		return starterGuideMenu
	case w.modGuideRequest(text):
		return modGuideMenu
	case formQuestion(text) || text == formGuideCommand && w.modByName("forms") == nil:
		return formGuide
	case dashboardQuestion(text) || text == dashboardCommand && w.modByName("capabilities") == nil:
		return dashboardGuide
	}
	return ""
}

func (w *workspace) openGuide(text string) bool {
	guide := w.guideFor(text)
	if guide == "" {
		return false
	}
	if guide == menuContributions {
		w.browseMenuMods(text)
		return true
	}
	if guide == shortcutGuide {
		w.browseShortcuts()
		return true
	}
	w.menuAt(guide)
	switch guide {
	case contributionGuide:
		w.stageGuideOptions(contributionItems())
	case starterGuideMenu:
		w.showStarterGuide()
	case modGuideMenu:
		w.stageGuideOptions(w.modGuideItems())
	case contractGuide:
		w.stageGuideOptions(contractItems())
	case formGuide:
		w.draft.set("")
		w.mods.formChoices = w.formExamples()
	case dashboardGuide:
		w.draft.set("")
	}
	return true
}

// Freeze context-dependent suggestions only for the lifetime of this menu.
func (w *workspace) stageGuideOptions(items []modGuideItem) {
	request := w.draft.text()
	menu := w.menu
	rows := make([]option, len(items))
	for i, item := range items {
		rows[i] = option{item.label, item.detail, func() {
			if w.menu != menu || i >= len(w.mods.formChoices) || &w.mods.formChoices[i] != &rows[i] {
				return
			}
			if w.draft.text() != request {
				w.notice = "Draft changed · reopen " + menu
				return
			}
			w.menuAt("")
			w.draft.set(item.request)
			w.notice = "Edit the request or press Enter"
		}}
	}
	w.mods.formChoices = rows
}
