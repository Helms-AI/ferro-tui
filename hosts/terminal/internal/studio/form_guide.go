package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"strings"
)

const editBoundFormExample = "Edit my Status form"
const formGuide = "Form Mods"
const formGuideCommand = "/mod forms"

func formQuestion(text string) bool {
	switch strings.TrimRight(strings.ToLower(strings.TrimSpace(text)), "?.!") {
	case "what can form mods do", "show form mod capabilities", "how do i create a form mod":
		return true
	}
	return false
}

type stagedForm struct {
	text, id, path string
}

// A staged ID must never fall back to another form with a matching label.
func (w *workspace) staleFormExample(text string) bool {
	target := w.mods.formTarget
	if target.path == "" || target.text != text {
		w.mods.formTarget = stagedForm{}
		return false
	}
	if text == editBoundFormExample {
		b := w.prefs.Panes["status"]
		if b.Form != target.id || b.Path != target.path {
			w.notice = "Status changed · reopen the form guide"
			return true
		}
	}
	matches := w.mods.catalogIndex().byID[target.id]
	if len(matches) != 1 || w.mods.entries[matches[0]].Path != target.path {
		w.notice = "Form changed · reopen the form guide"
		return true
	}
	w.mods.formTarget = stagedForm{}
	return false
}

func (w *workspace) formExamples() []option {
	var rows []option
	add := func(label, detail, example, path string) {
		rows = append(rows, option{label, detail, func() {
			w.menuAt("")
			w.draft.set(example)
			w.mods.formTarget = stagedForm{example, detail, path}
			w.notice = "Edit the example or press Enter"
		}})
	}
	for _, starter := range mod.WorkflowStarters().Starters {
		add(starter.Title, starter.Detail, starter.Prompt, "")
	}
	add("Status pane", "Choose a form", "Show Status pane choices", "")
	if e := w.boundForm(&node{Pane: "status"}); e != nil {
		add("Edit bound form", e.ID, editBoundFormExample, e.Path)
	}
	for _, e := range w.mods.entries {
		if e.SchemaVersion != 1 || !canRevise(e) {
			continue
		}
		add("Edit "+e.Name, e.ID, "Edit my saved form "+e.ID, e.Path)
		if e.CanRestore {
			add("Compare "+e.Name, e.ID, "Preview previous form "+e.ID, e.Path)
		}
	}
	return rows
}
