package mod

import (
	"errors"
	"fmt"
	"strings"
)

// TaskHandoff snapshots a named task scope into a new render-only form draft.
func (m Manifest) TaskHandoff(scope TaskScope) (Manifest, error) {
	tasks, err := m.ScopedDashboardTasks(scope)
	if err != nil {
		return Manifest{}, err
	}
	var text strings.Builder
	fmt.Fprintf(&text, "## %s\n\n", scope)
	for _, task := range tasks {
		// Saved titles must remain literal when the form is filled in.
		if slot.MatchString(task.Title) {
			return Manifest{}, errors.New("Remove field placeholders from task titles before creating a handoff")
		}
		fmt.Fprintf(&text, "- %s · %s\n", task.Title, task.Status)
	}
	text.WriteString("\n**Owner**   {owner}\n\n**Next step**   {next_step}\n\n**Risks**   {risks}")
	form := Manifest{
		SchemaVersion: formVersion, ID: "preview", Name: "Preview", Menu: "Mods", Title: "Task handoff",
		Template: text.String(),
		Fields: []Field{
			{ID: "owner", Label: "Owner", Kind: fieldText},
			{ID: "next_step", Label: "Next step", Kind: fieldText},
			{ID: "risks", Label: "Risks", Kind: fieldText},
		},
		Commands: []Command{{ID: "handoff", Label: "Show handoff", Action: formRender}},
	}
	var draft Draft
	if err := draft.Push(form); err != nil {
		return Manifest{}, err
	}
	return form, nil
}
