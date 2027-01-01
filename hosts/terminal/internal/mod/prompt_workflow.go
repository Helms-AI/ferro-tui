package mod

import (
	"errors"
	"strings"
)

// PromptWorkflow preserves the chosen prompt verbatim in a local render-only
// preview. Only the two fields appended by the host can be substituted.
func PromptWorkflow(prompt string) (Manifest, error) {
	const suffix = "\n\nTarget: {target}\nNotes: {context}"
	if len(prompt) > formMaxTemplateBytes-len(suffix) {
		return Manifest{}, errors.New("Shorten the prompt to fit the workflow")
	}
	if strings.TrimSpace(prompt) == "" || !body(prompt, formMaxTemplateBytes) {
		return Manifest{}, errors.New("Choose a nonempty prompt without control characters")
	}
	if slot.MatchString(prompt) {
		return Manifest{}, errors.New("Choose a prompt without field placeholders")
	}
	m := Manifest{
		SchemaVersion: formVersion, ID: "preview", Name: "Preview", Menu: "Mods", Title: "Reusable workflow",
		Template: prompt + suffix,
		Fields:   []Field{{ID: "target", Label: "Target", Kind: fieldText}, {ID: "context", Label: "Notes", Kind: fieldText}},
		Commands: []Command{{ID: "brief", Label: "Show brief", Action: formRender}},
	}
	var d Draft
	if err := d.Push(m); err != nil {
		return Manifest{}, errors.New("Shorten the prompt to fit the workflow")
	}
	return m, nil
}
