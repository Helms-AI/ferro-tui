package studio

import (
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const workflowMenu = "Use one prompt in a workflow"

func (w *workspace) chooseWorkflowSource() {
	if !w.canPreviewTemplate() {
		return
	}
	sources := workflowSources(w.history)
	if len(sources) == 0 {
		w.notice = "Finish a Chat exchange first"
		return
	}
	w.menuAt(workflowMenu)
	for _, prompt := range sources {
		label := strings.Join(strings.Fields(prompt), " ")
		w.mods.formChoices = append(w.mods.formChoices, option{label, "", func() {
			if w.menu != workflowMenu || !workflowRequest(w.draft.text()) || !slices.Contains(workflowSources(w.history), prompt) {
				w.notice = "Chat changed · reopen the picker"
				return
			}
			if !w.canPreviewTemplate() {
				return
			}
			m, err := mod.PromptWorkflow(prompt)
			if err != nil {
				w.notice = err.Error()
				return
			}
			if !w.previewFormTemplate(m) {
				w.notice = "Cannot preview this prompt"
				return
			}
			w.draft.set("")
		}})
	}
}
