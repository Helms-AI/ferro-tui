package mod

import (
	"errors"
	"strconv"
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

// PromptWorkflowSteps numbers selected prompts in their original order.
// The resulting brief uses the same fields and validation as a single prompt.
func PromptWorkflowSteps(prompts []string) (Manifest, error) {
	switch len(prompts) {
	case 0:
		return Manifest{}, errors.New("Choose at least one prompt")
	case 1:
		return PromptWorkflow(prompts[0])
	}
	var brief strings.Builder
	for i, prompt := range prompts {
		if i > 0 {
			brief.WriteString("\n\n")
		}
		brief.WriteString(strconv.Itoa(i + 1))
		brief.WriteString(". ")
		// Bound both the work and the buffer before inspecting each prompt.
		if len(prompt) > formMaxTemplateBytes-brief.Len() {
			return Manifest{}, errors.New("Choose fewer or shorter prompts")
		}
		// Numbering would otherwise disguise an empty step.
		if strings.TrimSpace(prompt) == "" {
			return Manifest{}, errors.New("Choose nonempty prompts")
		}
		brief.WriteString(prompt)
	}
	return PromptWorkflow(brief.String())
}
