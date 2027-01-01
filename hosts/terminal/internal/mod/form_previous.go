package mod

import (
	"errors"
	"reflect"
)

// PreviousForm rebuilds this session's earlier render-only form as a draft.
// The host can reapply compatible current defaults after reviewing the design.
func (e Entry) PreviousForm() (Manifest, error) {
	if !e.CanRestore || e.CLI || e.Disabled || e.Problem != "" || !renderOnlyForm(e.Manifest) {
		return Manifest{}, errors.New("No previous form available")
	}
	// Recheck history too. The same digest can recur after another edit.
	current, _, err := e.checkedRoute("offline", false)
	if err != nil || current.CLI || !current.CanRestore || current.restore != e.restore || current.ID != e.ID || !renderOnlyForm(current.Manifest) {
		return Manifest{}, errors.New("Form changed · reopen")
	}
	prior, err := parseManifest(current.restore)
	if err != nil || prior.ID != current.ID || !renderOnlyForm(prior) {
		return Manifest{}, errors.New("Previous version is not the same render-only form")
	}
	preview := formDesignPreview(prior, current.Manifest)
	if reflect.DeepEqual(preview, formDesignPreview(current.Manifest, current.Manifest)) {
		return Manifest{}, errors.New("Form design unchanged")
	}
	var draft Draft
	if err := draft.Push(preview); err != nil {
		return Manifest{}, errors.New("Previous form cannot fit in a preview")
	}
	return preview, nil
}

func renderOnlyForm(m Manifest) bool {
	return m.SchemaVersion == 1 && len(m.Fields) != 0 && len(m.Commands) == 1 && m.Commands[0].Action == "render"
}

func formDesignPreview(source, current Manifest) Manifest {
	m := copyPreview(source)
	m.ID, m.Name, m.Menu = "preview", "Preview", "Mods"
	m.Before, m.After = "", ""
	m.Submit, m.Commands[0].ID = current.Submit, current.Commands[0].ID
	for i := range m.Fields {
		m.Fields[i].Default = ""
	}
	return m
}
