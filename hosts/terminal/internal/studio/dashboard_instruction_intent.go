package studio

import (
	"regexp"
	"strings"
)

var dashboardInstructionStart = regexp.MustCompile(`(?i)^(?:please[ \t]+)?edit[ \t]+dashboard[ \t]+`)

// A colon explicitly targets a local dashboard even if the name is stale.
// For bare names, consult the current snapshot without building an index
// or activating a Mod while classifying an edited follow-up.
func (w *workspace) dashboardInstruction(text string) (name, instruction string, matched bool) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := dashboardInstructionStart.FindString(text)
	if prefix == "" {
		return "", "", false
	}
	name, instruction, explicit := strings.Cut(text[len(prefix):], ":")
	name = strings.TrimSpace(name)
	if explicit {
		return name, strings.TrimSpace(instruction), true
	}
	if name != "" {
		for i := range w.mods.entries {
			e := &w.mods.entries[i]
			if e.ID == name || strings.EqualFold(e.Name, name) {
				return name, "", true
			}
		}
	}
	return "", "", false
}

// Only draft edits may run from the suffix. Keep, provider review, and any
// other operations remain explicit actions inside the builder.
func (w *workspace) editDashboardFromChat(text string) bool {
	name, instruction, matched := w.dashboardInstruction(text)
	if !matched {
		return false
	}
	e, err := w.verifiedDashboardSource(name)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.mods.catalogIndex().duplicatePaths[e.Path] {
		w.notice = "Multiple Mods share this file · Check F9"
		return true
	}
	if !w.reviseMod(*e) {
		return true
	}
	w.draft.set("")
	if instruction != "" {
		b := &w.mods.builder
		b.instruction.set(instruction)
		if !w.applyDraftEdit(instruction) {
			w.notice = "Review the instruction before continuing"
		}
	}
	return true
}
