package mod

import (
	"errors"
	"slices"
)

// ChangeChoices replaces a single select field's options in one revision.
func (d *Draft) ChangeChoices(label string, options []string) error {
	m, index, err := d.formFieldByLabel(label)
	if err != nil {
		return err
	}
	field := &m.Fields[index]
	if field.Kind != fieldSelect {
		return errors.New("Choose a field with a list of options")
	}
	if err := checkDraftChoices(options); err != nil {
		return err
	}
	if slices.Equal(field.Options, options) {
		return errors.New("Field already has these choices")
	}
	field.Options = options
	return d.Push(m)
}
