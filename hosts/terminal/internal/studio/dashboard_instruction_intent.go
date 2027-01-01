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
	return w.savedInstruction(text, dashboardInstructionStart)
}

func (w *workspace) savedInstruction(text string, start *regexp.Regexp) (name, instruction string, matched bool) {
	text = strings.TrimSpace(text)
	prefix := start.FindString(text)
	if prefix == "" {
		return "", "", false
	}
	// A registered display name can contain a colon or end in a period.
	// Prefer the entire literal, then the longest recognized prefix.
	raw := strings.TrimSpace(text[len(prefix):])
	args := strings.TrimSuffix(raw, ".")
	known := func(candidate string) bool {
		if candidate == "" {
			return false
		}
		for i := range w.mods.entries {
			e := &w.mods.entries[i]
			if candidate == e.ID || strings.EqualFold(candidate, e.Name) {
				return true
			}
		}
		return false
	}
	if known(raw) {
		return raw, "", true
	}
	if raw != args && known(args) {
		return args, "", true
	}

	// Check prefixes from right to left within a bounded window larger
	// than a manifest label, even if an instruction contains many colons.
	for end := min(len(args), 257); end > 0; {
		colon := strings.LastIndexByte(args[:end], ':')
		if colon < 0 {
			break
		}
		candidate := strings.TrimSpace(args[:colon])
		if known(candidate) {
			return candidate, strings.TrimSpace(args[colon+1:]), true
		}
		end = colon
	}
	name, instruction, matched = strings.Cut(args, ":")
	if !matched {
		return "", "", false
	}
	return strings.TrimSpace(name), strings.TrimSpace(instruction), true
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
	w.stageDraftInstruction(instruction)
	return true
}

func (w *workspace) stageDraftInstruction(instruction string) {
	w.draft.set("")
	if instruction != "" {
		b := &w.mods.builder
		b.instruction.set(instruction)
		if !w.applyDraftEdit(instruction) {
			w.notice = "Review the instruction before continuing"
		}
	}
}
