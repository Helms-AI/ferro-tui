package mod

import (
	"errors"
	"regexp"
	"strings"
)

var (
	textFieldLabel  = regexp.MustCompile(`^[A-Za-z](?:[A-Za-z0-9 _-]*[A-Za-z0-9])?$`)
	fieldSeparators = regexp.MustCompile(`[ _-]+`)
)

// AddTextField appends a labeled placeholder as one undoable form edit.
// Keep existing field IDs intact so values survive a revision.
func (d *Draft) AddTextField(name string) error {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != formVersion {
		return errors.New("Open a form preview first")
	}
	if !label(name) || !textFieldLabel.MatchString(name) {
		return errors.New("Start with a letter · use letters, digits, spaces, hyphens or underscores")
	}
	id := fieldSeparators.ReplaceAllString(strings.ToLower(name), "_")
	if !validID.MatchString(id) {
		return errors.New("Shorten the label · field IDs allow 48 characters")
	}
	for _, f := range m.Fields {
		if f.ID == id || strings.EqualFold(strings.TrimSpace(f.Label), name) {
			return errors.New("Field label or ID already in use")
		}
	}
	m.Fields = append(m.Fields, Field{ID: id, Label: name, Kind: fieldText})
	m.Template += "\n\n**" + name + "**   {" + id + "}"
	return d.Push(m)
}
