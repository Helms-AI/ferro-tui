package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Resolve each dependency from the in-memory catalog during paint. Never
// substitute a display name or read the target file on a frame.
func (d *dashboardView) rememberWorkflow(w *workspace, id string) bool {
	e, _ := w.resolveWorkflowLink(id)
	if e == nil {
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

// Status and navigation use the same checks against the last catalog scan.
func (w *workspace) resolveWorkflowLink(id string) (*mod.Entry, string) {
	index := w.mods.catalogIndex()
	ids := index.byID[id]
	if len(ids) == 0 {
		return nil, "Missing"
	}
	if len(ids) != 1 {
		return nil, "Ambiguous"
	}
	e := &w.mods.entries[ids[0]]
	if index.duplicatePaths[e.Path] {
		return nil, "Ambiguous"
	}
	switch e.Availability(w.provider().ID).State {
	case mod.AvailabilityDisabled:
		return nil, "Disabled"
	case mod.AvailabilityBroken:
		return nil, "Needs repair"
	case mod.AvailabilityBindingError, mod.AvailabilityUnbound:
		return nil, "Provider unavailable"
	}
	if w.bindingEntry(id, e.Path, mod.FormCapabilities().SchemaVersion) != e {
		return nil, "Not a render-only form"
	}
	return e, "Ready"
}
