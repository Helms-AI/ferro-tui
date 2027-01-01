package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

func (w *workspace) workflowSnapshot() []libraryRef {
	version := mod.FormCapabilities().SchemaVersion
	var refs []libraryRef
	for i := range w.mods.entries {
		e := &w.mods.entries[i]
		if w.bindingEntry(e.ID, e.Path, version) == e {
			refs = append(refs, libraryRef{name: e.Name, id: e.ID, path: e.Path, digest: e.Digest})
		}
	}
	return refs
}

func (w *workspace) workflowOptions() []option {
	return w.libraryOptions(workflowLibrary, w.openSavedWorkflow)
}

func (w *workspace) openSavedWorkflow(ref libraryRef) {
	if !w.canPreviewTemplate() {
		return
	}
	e, err := w.verifiedWorkflowSource(ref.id)
	if err != nil || !ref.matches(e) {
		w.notice = "Workflow changed · reopen the library"
		return
	}
	w.openMod(e.ID)
}
