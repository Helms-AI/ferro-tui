package mod

import (
	"encoding/json"
	"errors"
	"slices"
)

const draftLimit = 20

// Draft keeps the last 20 previews in memory, including the current one.
// The zero value is empty. A draft never registers a Mod or invokes a command.
type Draft struct {
	history  []Manifest
	cursor   int
	revision uint64
}

// Push records a complete preview. Failed edits leave redo available.
func (d *Draft) Push(m Manifest) error {
	if err := Validate(m); err != nil {
		return err
	}
	if m.ID != "preview" || m.Name != "Preview" || m.Menu != "Mods" || m.Before != "" || m.After != "" {
		return errors.New("draft identity and menu placement are reserved")
	}
	if m.SchemaVersion == 1 && (len(m.Fields) == 0 || len(m.Commands) != 1 || m.Commands[0].Action != "render") {
		return errors.New("drafts require a form with one render command")
	}
	// Match Catalog.Create, including its trailing newline.
	source, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if len(source)+1 > sourceLimit {
		return errors.New("manifest exceeds 16 KiB")
	}
	if len(d.history) > 0 {
		d.history = slices.Delete(d.history, d.cursor+1, len(d.history))
	}
	if len(d.history) == draftLimit {
		d.history = slices.Delete(d.history, 0, 1)
	}
	d.history = append(d.history, copyPreview(m))
	d.cursor = len(d.history) - 1
	d.revision++
	return nil
}

func copyPreview(m Manifest) Manifest {
	m.Fields = slices.Clone(m.Fields)
	for i := range m.Fields {
		m.Fields[i].Options = slices.Clone(m.Fields[i].Options)
	}
	m.Commands = slices.Clone(m.Commands)
	m.Commands[0].Args = nil // Draft actions cannot have arguments.
	m.View = cloneComponents(m.View)
	return m
}

// Current returns an independent copy of the selected preview.
func (d *Draft) Current() (Manifest, bool) {
	if len(d.history) == 0 {
		return Manifest{}, false
	}
	return copyPreview(d.history[d.cursor]), true
}

func (d *Draft) Undo() bool {
	if d.cursor == 0 {
		return false
	}
	d.cursor--
	d.revision++
	return true
}

func (d *Draft) Redo() bool {
	if d.cursor+1 >= len(d.history) {
		return false
	}
	d.cursor++
	d.revision++
	return true
}

// Revision advances on every successful change, including undo and redo.
func (d *Draft) Revision() uint64 { return d.revision }
