package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func (w *workspace) composeWorkflowStarters(title, list, request string, saved bool) {
	names, ok := templateTitleList(list, true, 4)
	if !ok {
		if saved {
			w.notice = "Try “Create a workflow called Release using saved workflows Brief and Status report”"
			return
		}
		w.notice = "Try “Create a workflow called Release using templates Mission planning and Status report”"
		return
	}
	load := bundledWorkflowPreview
	if saved {
		load = w.savedWorkflowPreview
	}
	sources := make([]mod.Manifest, len(names))
	for i, name := range names {
		m, err := load(name)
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

func bundledWorkflowPreview(name string) (mod.Manifest, error) {
	return mod.BundledDraft(mod.StarterRequest{SchemaVersion: formSchema, Template: name})
}

func (w *workspace) savedWorkflowPreview(name string) (mod.Manifest, error) {
	e, err := w.verifiedWorkflowSource(name)
	if err != nil {
		return mod.Manifest{}, err
	}
	return workflowPreviewFrom(e, "")
}
