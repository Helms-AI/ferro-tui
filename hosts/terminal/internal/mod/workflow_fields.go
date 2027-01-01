package mod

import (
	"errors"
	"strings"
)

// AddWorkflowFields copies only field definitions from the current registered
// source. Validate the complete result before recording a single undo step.
func (d *Draft) AddWorkflowFields(source Entry) error {
	dest, ok := d.Current()
	if !ok || !renderOnlyForm(dest) {
		return errors.New("Open a workflow preview first")
	}
	src, err := source.currentRenderForm()
	if err != nil {
		return err
	}
	if len(src.Fields)+len(dest.Fields) > formMaxFields {
		return errors.New("Too many fields · remove fields before combining workflows")
	}
	for _, field := range src.Fields {
		if slot.MatchString(field.Label) {
			return errors.New("Remove placeholders from field labels first")
		}
		for _, prior := range dest.Fields {
			if field.ID == prior.ID || strings.EqualFold(strings.TrimSpace(field.Label), strings.TrimSpace(prior.Label)) {
				return errors.New("Field label or ID already in use")
			}
		}
		field.Default = ""
		dest.Fields = append(dest.Fields, field)
		dest.Template += "\n\n" + fieldLine(field.Label, "{"+field.ID+"}")
	}
	return d.Push(dest)
}
