package mod

import (
	"errors"
	"slices"
	"strings"
)

// RemoveField removes one field and its generated output line. Keep custom
// prose intact when the placeholder is used elsewhere or cannot be located.
func (d *Draft) RemoveField(name string) error {
	m, index, err := d.formFieldByLabel(name)
	if err != nil {
		return err
	}
	if len(m.Fields) == 1 {
		return errors.New("Keep at least one workflow field")
	}
	f := m.Fields[index]
	key := "{" + f.ID + "}"
	before, after, found := strings.Cut(m.Template, "\n\n"+fieldLine(f.Label, key))
	if !found || strings.Count(m.Template, key) != 1 || after != "" && !strings.HasPrefix(after, "\n") {
		return errors.New("Only fields with a standalone generated output line can be removed")
	}
	m.Template = before + after
	m.Fields = slices.Delete(m.Fields, index, index+1)
	return d.Push(m)
}
