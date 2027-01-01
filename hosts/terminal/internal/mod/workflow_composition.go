package mod

import (
	"errors"
	"strings"
)

// WorkflowComposition names a workflow and its ordered preview forms.
type WorkflowComposition struct {
	Title     string
	Templates []Manifest
}

// ComposeWorkflows joins render-only previews without their saved answers.
// Undo returns to the first design under the requested name.
func ComposeWorkflows(req WorkflowComposition) (Draft, error) {
	if len(req.Templates) < 2 || len(req.Templates) > 4 {
		return Draft{}, errors.New("Choose 2 to 4 workflows")
	}
	if !label(req.Title) || slot.MatchString(req.Title) {
		return Draft{}, errors.New("Use a title of 1–80 bytes without field placeholders")
	}
	combined := Manifest{
		SchemaVersion: formVersion, ID: "preview", Name: "Preview", Menu: "Mods", Title: req.Title,
		Commands: []Command{{ID: "workflow", Label: "Show workflow", Action: formRender}},
	}
	var history Draft
	for i, source := range req.Templates {
		if err := combined.appendWorkflow(source, req.Templates[:i]); err != nil {
			return Draft{}, &CompositionSourceError{Index: i, Err: err}
		}
		if i == 0 {
			first, err := formDesignPreview(source, source).WithTitle(req.Title)
			if err != nil {
				return Draft{}, err
			}
			if err := history.Push(first); err != nil {
				return Draft{}, &CompositionSourceError{Index: i, Err: err}
			}
		}
	}
	if err := history.Push(combined); err != nil {
		return Draft{}, &CompositionSourceError{Index: len(req.Templates) - 1, Err: err}
	}
	return history, nil
}

func (m *Manifest) appendWorkflow(source Manifest, prior []Manifest) error {
	var preview Draft
	if !renderOnlyForm(source) || preview.Push(source) != nil {
		return errors.New("Choose a valid render-only workflow preview")
	}
	if !label(source.Title) || slot.MatchString(source.Title) {
		return errors.New("Choose a workflow with a title without field placeholders")
	}
	for _, other := range prior {
		if strings.EqualFold(strings.TrimSpace(source.Title), strings.TrimSpace(other.Title)) {
			return errors.New("Workflow titles must be unique")
		}
	}
	if len(m.Fields)+len(source.Fields) > formMaxFields {
		return errors.New("Too many fields · remove fields before combining workflows")
	}
	for _, field := range source.Fields {
		for _, existing := range m.Fields {
			if field.ID == existing.ID || strings.EqualFold(strings.TrimSpace(field.Label), strings.TrimSpace(existing.Label)) {
				return errors.New("Field label or ID already in use")
			}
		}
		field.Default = ""
		m.Fields = append(m.Fields, field)
	}
	if len(prior) > 0 {
		m.Template += "\n\n"
	}
	m.Template += "## " + source.Title + "\n\n" + source.Template
	if len(m.Template) > formMaxTemplateBytes {
		return errors.New("Combined workflow exceeds the template size limit")
	}
	return nil
}

// AppendWorkflowStep adds a preview's fields and template without importing its defaults.
func (d *Draft) AppendWorkflowStep(source Manifest) error {
	current, ok := d.Current()
	if !ok || !renderOnlyForm(current) {
		return errors.New("Open a workflow preview first")
	}
	if err := current.appendWorkflow(source, []Manifest{current}); err != nil {
		return err
	}
	return d.Push(current)
}
