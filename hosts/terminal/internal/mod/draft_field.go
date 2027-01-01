package mod

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	draftFieldLabel = regexp.MustCompile(`^[A-Za-z](?:[A-Za-z0-9 _-]*[A-Za-z0-9])?$`)
	fieldSeparators = regexp.MustCompile(`[ _-]+`)
)

// AddTextField appends a labeled placeholder as one undoable form edit.
func (d *Draft) AddTextField(name string) error {
	return d.addField(Field{Label: name, Kind: fieldText})
}

// AddToggleField appends a toggle that starts off.
func (d *Draft) AddToggleField(name string) error {
	return d.addField(Field{Label: name, Kind: fieldToggle})
}

// AddChoiceField preserves the order of the choices, initially selecting the first.
func (d *Draft) AddChoiceField(name string, options []string) error {
	if err := checkDraftChoices(options); err != nil {
		return err
	}
	// Push copies the options into the new snapshot.
	return d.addField(Field{Label: name, Kind: fieldSelect, Options: options})
}

func checkDraftChoices(options []string) error {
	if len(options) < 2 || len(options) > formMaxOptions {
		return fmt.Errorf("Use 2 to %d choices", formMaxOptions)
	}
	for i, value := range options {
		if !label(value) || value != strings.TrimSpace(value) {
			return errors.New("Use nonempty choices up to 80 bytes without surrounding spaces")
		}
		for _, previous := range options[:i] {
			if strings.EqualFold(previous, value) {
				return errors.New("Use distinct choices")
			}
		}
	}
	return nil
}
func (d *Draft) addField(field Field) error {
	m, placeholder, err := d.formWithField(field)
	if err != nil {
		return err
	}
	m.Template += "\n\n" + fieldLine(field.Label, placeholder)
	return d.Push(m)
}

func fieldLine(name, placeholder string) string {
	return "**" + name + "**   " + placeholder
}

func (d *Draft) formWithField(field Field) (Manifest, string, error) {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != formVersion {
		return Manifest{}, "", errors.New("Open a form preview first")
	}
	return m.withDraftField(field)
}

// Keep existing field IDs intact so values survive a revision.
func (m Manifest) withDraftField(field Field) (Manifest, string, error) {
	name := field.Label
	if !label(name) || !draftFieldLabel.MatchString(name) {
		return Manifest{}, "", errors.New("Start with a letter · use letters, digits, spaces, hyphens or underscores")
	}
	id := fieldSeparators.ReplaceAllString(strings.ToLower(name), "_")
	if !validID.MatchString(id) {
		return Manifest{}, "", errors.New("Shorten the label · field IDs allow 48 characters")
	}
	for _, f := range m.Fields {
		if f.ID == id || strings.EqualFold(strings.TrimSpace(f.Label), name) {
			return Manifest{}, "", errors.New("Field label or ID already in use")
		}
	}
	field.ID = id
	m.Fields = append(m.Fields, field)
	return m, "{" + id + "}", nil
}
