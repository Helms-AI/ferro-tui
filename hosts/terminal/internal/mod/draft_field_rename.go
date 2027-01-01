package mod

import (
	"errors"
	"strings"
)

// RenameField changes one display label without changing its ID or submitted values.
// Only standalone generated field lines follow the new label.
func (d *Draft) RenameField(name, next string) error {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != formVersion {
		return errors.New("Open a form preview first")
	}
	if !label(next) || !draftFieldLabel.MatchString(next) {
		return errors.New("Start with a letter · use letters, digits, spaces, hyphens or underscores")
	}
	index := -1
	for i, f := range m.Fields {
		if strings.EqualFold(f.Label, name) {
			if index >= 0 {
				return errors.New("Choose a field with a unique label")
			}
			index = i
		} else if strings.EqualFold(strings.TrimSpace(f.Label), next) {
			return errors.New("Field label already in use")
		}
	}
	if index < 0 {
		return errors.New("Choose an existing field label")
	}
	field := &m.Fields[index]
	if field.Label == next {
		return errors.New("Field already has this label")
	}
	placeholder := "{" + field.ID + "}"
	before := fieldLine(field.Label, placeholder)
	after := fieldLine(next, placeholder)
	lines := strings.Split(m.Template, "\n")
	for i, line := range lines {
		if line == before {
			lines[i] = after
		}
	}
	m.Template = strings.Join(lines, "\n")
	field.Label = next
	return d.Push(m)
}
