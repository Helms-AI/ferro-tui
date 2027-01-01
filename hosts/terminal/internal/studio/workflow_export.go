package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

const workflowExportField = "Export workflow template"

func (w *workspace) stageWorkflowExport(text string) bool {
	name, path, matched, err := parseWorkflowExport(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if !w.canPreviewTemplate() {
		return true
	}
	e, err := w.verifiedWorkflowSource(name)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	w.reviewTemplateExport(*e, templateExport{
		field: workflowExportField, kind: "workflow template", changed: "Workflow changed · reopen to export",
		disclosure: "Includes instructions, labels and choices.\nExcludes answers, defaults and permissions.",
		success:    "Workflow template exported",
		verify:     w.verifiedWorkflowSource, write: mod.Entry.ExportWorkflowTemplate,
	})
	if w.menu == workflowExportField && w.input != nil {
		w.query.set(path)
	}
	return true
}
