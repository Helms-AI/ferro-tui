package mod

// WorkflowTemplateContract describes portable render-only workflow files.
type WorkflowTemplateContract struct {
	PackVersion  int    `json:"pack_version"`
	FormSchema   int    `json:"form_schema"`
	MaxBytes     int    `json:"max_bytes"`
	RenderAction string `json:"render_action"`
}

// WorkflowTemplateCapabilities reports the import contract without reading a file.
func WorkflowTemplateCapabilities() WorkflowTemplateContract {
	return WorkflowTemplateContract{
		PackVersion:  templatePackVersion,
		FormSchema:   formVersion,
		MaxBytes:     sourceLimit,
		RenderAction: formRender,
	}
}

// WorkflowTemplateCheck reports a field count only for a valid preview.
type WorkflowTemplateCheck struct {
	Valid  bool   `json:"valid"`
	Fields int    `json:"fields"`
	Issue  string `json:"issue,omitempty"`
}

// CheckWorkflowTemplate validates a local file without registering the workflow.
func CheckWorkflowTemplate(path string) (WorkflowTemplateCheck, error) {
	preview, err := LoadWorkflowTemplate(path)
	if err != nil {
		return WorkflowTemplateCheck{Issue: err.Error()}, err
	}
	return WorkflowTemplateCheck{Valid: true, Fields: len(preview.Fields)}, nil
}
