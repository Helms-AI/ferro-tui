package mod

import (
	"errors"
	"fmt"
)

type workflowTemplatePack struct {
	PackVersion int        `json:"pack_version"`
	FormSchema  int        `json:"form_schema"`
	Template    formDesign `json:"template"`
}

// LoadWorkflowTemplate reads one local workflow into an unregistered preview.
// Never include a path, field name or decoder output in the returned error.
func LoadWorkflowTemplate(path string) (Manifest, error) {
	raw, err := readSourceFile(path)
	if err != nil {
		return Manifest{}, errors.New("Choose a readable workflow file up to 16 KiB")
	}
	return decodeWorkflowTemplate(raw)
}

func decodeWorkflowTemplate(raw []byte) (Manifest, error) {
	invalid := errors.New("Expected one valid workflow template")
	var pack workflowTemplatePack
	// The envelope adds one level to the form design.
	if !decodeDesign(string(raw), &pack, formDesignDepth+1) {
		return Manifest{}, invalid
	}
	if pack.PackVersion != templatePackVersion || pack.FormSchema != formVersion {
		return Manifest{}, fmt.Errorf("Expected pack_version %d and form_schema %d", templatePackVersion, formVersion)
	}
	m, err := pack.Template.preview()
	var d Draft
	if err != nil || d.Push(m) != nil {
		return Manifest{}, invalid
	}
	return m, nil
}
