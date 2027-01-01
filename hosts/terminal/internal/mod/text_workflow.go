package mod

import (
	"errors"
	"fmt"
)

// TextWorkflow builds a local render-only preview with ordered text fields.
func TextWorkflow(title string, labels []string) (Manifest, error) {
	if !label(title) || slot.MatchString(title) {
		return Manifest{}, errors.New("Use a title of 1–80 bytes without field placeholders")
	}
	if len(labels) == 0 || len(labels) > formMaxFields {
		return Manifest{}, fmt.Errorf("Choose 1–%d text fields", formMaxFields)
	}
	m := Manifest{
		SchemaVersion: formVersion, ID: "preview", Name: "Preview", Menu: "Mods", Title: title,
		Template: "## " + title,
		Commands: []Command{{ID: "brief", Label: "Show brief", Action: formRender}},
	}
	for _, name := range labels {
		next, placeholder, err := m.withDraftField(Field{Label: name, Kind: fieldText})
		if err != nil {
			return Manifest{}, err
		}
		m = next
		m.Template += "\n\n" + fieldLine(name, placeholder)
	}
	var draft Draft
	if err := draft.Push(m); err != nil {
		return Manifest{}, err
	}
	return m, nil
}
