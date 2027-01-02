package studio

import (
	"regexp"
	"strings"
)

const workflowStepMenu = "Add workflow step"

var stepPickerStart = regexp.MustCompile(`(?i)^(?:please +)?add +(?:a +)?workflow +step\b`)

func (w *workspace) chooseWorkflowStep(instruction string) bool {
	raw := strings.TrimSuffix(strings.TrimSpace(instruction), ".")
	prefix := stepPickerStart.FindString(raw)
	if prefix == "" {
		return false
	}
	b := &w.mods.builder
	if prefix != raw || clean(instruction) != instruction {
		w.notice = "Try “Add a workflow step”"
		return true
	}
	if b.preview.entry.SchemaVersion != formSchema {
		w.notice = "Open a workflow preview first"
		return true
	}
	revision, provider := b.history.Revision(), w.provider()
	w.openWorkflowStarters(workflowStepMenu)
	w.mods.libraryChoice = func(ref libraryRef) {
		if w.provider() != provider || b.history.Revision() != revision || b.instruction.text() != instruction || b.stage != builderChat || w.confirm != nil {
			w.notice = "Draft changed · reopen the picker"
			return
		}
		m, err := w.starterFrom(ref, "")
		if err == nil {
			if d := w.mods.workflowDetail; w.menu == stepDetailMenu && d != nil && d.reuse {
				err = b.history.AppendSharedWorkflowStep(m)
			} else {
				err = b.history.AppendWorkflowStep(m)
			}
		}
		if err != nil {
			w.notice = err.Error()
			return
		}
		next, _ := b.history.Current()
		b.instruction.set("Add " + m.Title + " as a step")
		b.recordRevision(next)
		w.menuAt(builderMenu)
		w.notice = ""
	}
	return true
}
