package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func (w *workspace) composeWorkflowStarters(title, list, request string) {
	names, ok := templateTitleList(list, true, 4)
	if !ok {
		w.notice = "Try “Create a workflow called Release using templates Mission planning and Status report”"
		return
	}
	sources := make([]mod.Manifest, len(names))
	for i, name := range names {
		m, err := mod.BundledDraft(mod.StarterRequest{SchemaVersion: formSchema, Template: name})
		if err != nil {
			w.notice = err.Error()
			return
		}
		sources[i] = m
	}
	history, err := mod.ComposeWorkflows(mod.WorkflowComposition{Title: title, Templates: sources})
	if err != nil {
		w.notice = err.Error()
		return
	}
	w.openComposedPreview(history, request)
}
