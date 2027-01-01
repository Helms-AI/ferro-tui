package mod

import (
	"errors"
	"strings"
)

// Parameterize replaces a unique literal in the template with an empty text field.
func (d *Draft) Parameterize(literal, label string) error {
	if !safe(literal, formMaxTemplateBytes) || strings.TrimSpace(literal) == "" {
		return errors.New("Choose nonempty text on one line")
	}
	m, placeholder, err := d.formWithField(Field{Kind: fieldText, Label: label})
	if err != nil {
		return err
	}
	start := strings.Index(m.Template, literal)
	if start < 0 {
		return errors.New("Choose exact text from the template")
	}
	// LastIndex also detects overlapping matches.
	if start != strings.LastIndex(m.Template, literal) {
		return errors.New("Choose text that appears only once")
	}
	end := start + len(literal)
	for _, bounds := range slot.FindAllStringIndex(m.Template, -1) {
		if start < bounds[1] && bounds[0] < end {
			return errors.New("Choose text outside existing placeholders")
		}
	}
	before, after := m.Template[:start], m.Template[end:]
	if strings.HasSuffix(before, "{") || strings.HasPrefix(after, "}") {
		return errors.New("Choose text away from placeholder braces")
	}
	m.Template = before + placeholder + after
	return d.Push(m)
}
