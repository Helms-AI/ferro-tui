package studio

import (
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const workflowMenu = "Use one prompt or mark steps"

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
	selection := newWorkflowSelection(sources)
	w.mods.workflow = &selection
	for i := range sources {
		label := selection.label(i)
		w.mods.formChoices = append(w.mods.formChoices, option{label, "", func() {
			if w.menu != workflowMenu || !workflowRequest(w.draft.text()) || w.mods.workflow != &selection {
				w.notice = "Chat changed · reopen the picker"
				return
			}
			if !w.canPreviewTemplate() {
				return
			}
			prompts, err := selection.prompts(workflowSources(w.history), i)
			if err != nil {
				w.notice = err.Error()
				return
			}
			m, err := mod.PromptWorkflowSteps(prompts)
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

func (w *workspace) toggleWorkflowStep(index int) {
	selection := w.mods.workflow
	if selection == nil || index < 0 || index >= len(w.mods.formChoices) {
		return
	}
	selection.toggle(index)
	w.mods.formChoices[index].label = selection.label(index)
}

func (selection *workflowSelection) label(index int) string {
	mark := "[ ] "
	if selection.marked(index) {
		mark = "[x] "
	}
	return mark + strings.Join(strings.Fields(selection.sources[index]), " ")
}
