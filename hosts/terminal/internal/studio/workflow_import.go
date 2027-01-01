package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

const workflowFileField = "Workflow template file"

func (w *workspace) stageWorkflowImport(text string) bool {
	path, matched, err := parseWorkflowImport(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.canPreviewTemplate() {
		w.notice = ""
		w.workflowImportField(path, w.draft.text(), w.dir)
	}
	return true
}

// Keep retries in the original project. Read only when the user submits the path.
func (w *workspace) workflowImportField(path, request, project string) {
	w.field(workflowFileField, func(value string) {
		if !w.canPreviewTemplate() {
			return
		}
		if project != w.dir {
			w.notice = "Project changed · reopen the template"
			return
		}
		file, ok := w.templateFilePath(value)
		if !ok {
			w.notice = "Enter a template file path"
		} else {
			m, err := mod.LoadWorkflowTemplate(file)
			if err != nil {
				w.notice = err.Error()
			} else if w.previewFormTemplate(m) {
				if w.draft.text() == request {
					w.draft.set("")
				}
				return
			} else {
				w.notice = "Cannot preview this workflow"
			}
		}
		w.workflowImportField(value, request, project)
	})
	w.query.set(path)
}
