package studio

import "regexp"

var workflowInstructionStart = regexp.MustCompile(`(?i)^(?:please[ \t]+)?edit[ \t]+workflow[ \t]+`)

func (w *workspace) editWorkflowFromChat(text string) bool {
	name, instruction, matched := w.savedInstruction(text, workflowInstructionStart)
	if !matched || !w.canPreviewTemplate() {
		return matched
	}
	e, err := w.verifiedWorkflowSource(name)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.openRevision(*e, nil) {
		w.stageDraftInstruction(instruction)
	}
	return true
}
