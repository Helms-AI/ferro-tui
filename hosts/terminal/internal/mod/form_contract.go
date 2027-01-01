package mod

// FormContract describes render-only form previews.
type FormContract struct {
	SchemaVersion          int      `json:"schema_version"`
	FieldKinds             []string `json:"field_kinds"`
	MaxFields              int      `json:"max_fields"`
	MaxOptions             int      `json:"max_options"`
	MaxTemplateBytes       int      `json:"max_template_bytes"`
	MaxReviewQuestionBytes int      `json:"max_review_question_bytes"`
	RenderAction           string   `json:"render_action"`
}

// FormCapabilities returns a fresh snapshot without inspecting installed Mods.
func FormCapabilities() FormContract {
	return FormContract{
		SchemaVersion:          formVersion,
		FieldKinds:             []string{fieldText, fieldToggle, fieldSelect},
		MaxFields:              formMaxFields,
		MaxOptions:             formMaxOptions,
		MaxTemplateBytes:       formMaxTemplateBytes,
		MaxReviewQuestionBytes: formMaxReviewQuestionBytes,
		RenderAction:           formRender,
	}
}
