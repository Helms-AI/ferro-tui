package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Resolve each dependency from the in-memory catalog during paint. Never
// substitute a display name or read the target file on a frame.
func (d *dashboardView) rememberWorkflow(w *workspace, id string) bool {
	e := w.modNamed(id)
	if e == nil || w.bindingEntry(id, e.Path, mod.FormCapabilities().SchemaVersion) != e {
		return false
	}
	if d.workflows == nil {
		d.workflows = make(map[string]libraryRef)
	}
	d.workflows[id] = libraryRef{id: id, path: e.Path, digest: e.Digest}
	return true
}

func (w *workspace) openLinkedWorkflow(source *mod.Entry, id string) {
	if !w.canPreviewTemplate() {
		return
	}
	painted := w.active().dashboardFor(source).workflows[id]
	e, err := w.verifiedWorkflowSource(id)
	if err != nil || !painted.matches(e) {
		w.notice = "Workflow unavailable · F9 for details"
		return
	}
	w.openMod(id)
}
