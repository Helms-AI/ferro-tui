package mod

import (
	"errors"
	"strings"
)

// AddWorkflowFields copies only field definitions from the current registered
// source. Validate the complete result before recording a single undo step.
func (d *Draft) AddWorkflowFields(source Entry) error {
	return d.appendWorkflowFields(source, nil)
}

func (d *Draft) appendWorkflowFields(source Entry, labels []string) error {
	dest, ok := d.Current()
	if !ok || !renderOnlyForm(dest) {
		return errors.New("Open a workflow preview first")
	}
	src, err := source.currentRenderForm()
	if err != nil {
		return err
	}
	fields := src.Fields
	if labels != nil {
		fields = make([]Field, len(labels))
		for i, label := range labels {
			index, err := src.fieldIndex(label)
			if err != nil {
				return err
			}
			fields[i] = src.Fields[index]
		}
	}
	if len(fields)+len(dest.Fields) > formMaxFields {
		return errors.New("Too many fields · remove fields before combining workflows")
	}
	for _, field := range fields {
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

// AddSelectedWorkflowFields copies definitions in the supplied label order.
func (d *Draft) AddSelectedWorkflowFields(source Entry, labels []string) error {
	if len(labels) == 0 || len(labels) > formMaxFields {
		return errors.New("Choose fields from one saved workflow")
	}
	return d.appendWorkflowFields(source, labels)
}
