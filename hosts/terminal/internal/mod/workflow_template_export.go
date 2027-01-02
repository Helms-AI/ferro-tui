package mod

import (
	"encoding/json"
	"errors"
)

// ExportWorkflowTemplate writes only the current render-only design to a new file.
func (e Entry) ExportWorkflowTemplate(path string) error {
	current, err := e.currentRenderForm()
	if err != nil {
		return err
	}
	destination, err := TemplateExportPath(path)
	if err != nil {
		return err
	}
	pack := workflowTemplatePack{PackVersion: templatePackVersion, FormSchema: formVersion, Template: portableForm(current)}
	raw, err := json.Marshal(pack)
	if err != nil {
		return errors.New("Cannot encode this workflow")
	}
	raw = append(raw, '\n')
	if _, err := decodeWorkflowTemplate(raw); err != nil {
		return errors.New("Expected a titled workflow up to 16 KiB")
	}
	return publishTemplate(destination, raw)
}
