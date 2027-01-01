package studio

import (
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const starterGuideMenu = "Starter templates"

type starterGuideState struct {
	request  string
	examples []mod.StarterExample
}

func (w *workspace) showStarterGuide() {
	guide, err := mod.StarterGuide()
	if err != nil || len(guide.Starters) == 0 {
		w.menuAt("")
		w.notice = "Starter templates unavailable"
		return
	}
	items := make([]modGuideItem, len(guide.Starters))
	for i, s := range guide.Starters {
		items[i] = modGuideItem{s.Title, s.Kind + " · " + s.ID, s.Prompt}
	}
	w.mods.starters = starterGuideState{request: w.draft.text(), examples: guide.Starters}
	w.stageGuideOptions(items)
}

func (w *workspace) previewGuideStarter() {
	state := w.mods.starters
	if w.draft.text() != state.request {
		w.notice = "Draft changed · reopen the picker"
		return
	}
	if !w.canPreviewTemplate() {
		return
	}
	query := strings.ToLower(w.query.text())
	choice := w.choice
	for i, row := range w.mods.formChoices {
		if !matchesMenuFilter(row.label, row.detail, query) {
			continue
		}
		if choice != 0 {
			choice--
			continue
		}
		if i >= len(state.examples) {
			return
		}
		s := state.examples[i]
		m, err := mod.BundledDraft(mod.StarterRequest{SchemaVersion: s.SchemaVersion, Template: s.ID})
		if err != nil {
			w.notice = err.Error()
			return
		}
		w.previewStarter(m, s.SchemaVersion == dashboardSchema, nil)
		return
	}
}
