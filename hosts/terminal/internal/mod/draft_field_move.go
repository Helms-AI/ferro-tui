package mod

import (
	"errors"
	"slices"
	"strings"
)

// FieldPosition describes a relative or absolute field move.
type FieldPosition string

const (
	FieldFirst FieldPosition = "first"
	FieldLast  FieldPosition = "last"
	FieldUp    FieldPosition = "up"
	FieldDown  FieldPosition = "down"
)

// MoveField reorders a field and its values in a single undoable edit.
func (d *Draft) MoveField(name string, position FieldPosition) error {
	m, from, err := d.formFieldByLabel(name)
	if err != nil {
		return err
	}
	var to int
	switch position {
	case FieldFirst:
		to = 0
	case FieldLast:
		to = len(m.Fields) - 1
	case FieldUp:
		to = from - 1
	case FieldDown:
		to = from + 1
	default:
		return errors.New("Choose first, last, up or down")
	}
	if to == from || to < 0 || to >= len(m.Fields) {
		return errors.New("Field already at this edge")
	}
	generated := m.Template == m.generatedFieldTemplate()
	field := m.Fields[from]
	m.Fields = slices.Insert(slices.Delete(m.Fields, from, from+1), to, field)
	if generated {
		m.Template = m.generatedFieldTemplate()
	}
	return d.Push(m)
}

func (m Manifest) generatedFieldTemplate() string {
	var text strings.Builder
	text.WriteString("## " + m.Title)
	for _, field := range m.Fields {
		text.WriteString("\n\n")
		text.WriteString(fieldLine(field.Label, "{"+field.ID+"}"))
	}
	return text.String()
}
