package studio

import "strings"

const formGuide = "Form Mods"
const formGuideCommand = "/mod forms"

func formQuestion(text string) bool {
	switch strings.TrimRight(strings.ToLower(strings.TrimSpace(text)), "?.!") {
	case "what can form mods do", "show form mod capabilities", "how do i create a form mod":
		return true
	}
	return false
}

// Stage only complete, local instructions. Recheck any selected registration
// on submit instead of carrying a file reference across menu changes.
func (w *workspace) formExamples() []option {
	var rows []option
	add := func(label, detail, example string) {
		rows = append(rows, option{label, detail, func() {
			w.menuAt("")
			w.draft.set(example)
			w.notice = "Edit the example or press Enter"
		}})
	}
	add("Status report", "Text and choices", "Build me a status report form")
	add("Greeting", "Text input", "Create a greeting form")
	add("Status pane", "Choose a form", "Show Status pane choices")
	for _, e := range w.mods.entries {
		if e.SchemaVersion != 1 || !canRevise(e) {
			continue
		}
		add("Edit "+e.Name, e.ID, "Edit my saved form "+e.ID)
		if e.CanRestore {
			add("Compare "+e.Name, e.ID, "Preview previous form "+e.ID)
		}
	}
	return rows
}
