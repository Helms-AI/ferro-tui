package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Keep only the static contract versions. Read availability from the live catalog.
var (
	dashboardSchema = mod.DashboardCapabilities().SchemaVersion
	formSchema      = mod.FormCapabilities().SchemaVersion
)

type linkedMod struct {
	id        string
	dashboard bool
	metrics   bool
}

func linkedDestination(dest mod.DestinationID) (linkedMod, bool) {
	if id, ok := mod.DashboardTarget(dest); ok {
		return linkedMod{id: id, dashboard: true}, true
	}
	id, ok := mod.WorkflowTarget(dest)
	return linkedMod{id: id}, ok
}

func (link linkedMod) label() string {
	if link.metrics {
		return "Shared metrics"
	}
	if link.dashboard {
		return "Dashboard"
	}
	return "Workflow"
}

// Resolve each dependency from the in-memory catalog during paint. Never
// substitute a display name or read the target file on a frame.
func (d *dashboardView) rememberLink(w *workspace, link linkedMod) bool {
	e, _ := w.resolveLink(link)
	if e == nil {
		return false
	}
	if d.links == nil {
		d.links = make(map[linkedMod]libraryRef)
	}
	d.links[link] = libraryRef{id: link.id, path: e.Path, digest: e.Digest}
	return true
}

func (w *workspace) openLinkedMod(source *mod.Entry, link linkedMod) {
	if !w.canPreviewTemplate() {
		return
	}
	painted := w.active().dashboardFor(source).links[link]
	verify := w.verifiedWorkflowSource
	if link.dashboard {
		verify = w.verifiedDashboardSource
	}
	e, err := verify(link.id)
	if err != nil || !painted.matches(e) {
		w.notice = link.label() + " unavailable · F9 for details"
		return
	}
	// Preserve the standalone workflow's own answers when both views
	// exist. Moving focus must never copy input between the two forms.
	form := -1
	for i, pane := range w.layout.leaves() {
		switch {
		case link.dashboard:
			if w.boundDashboard(pane) == e {
				w.focus = i
				return
			}
		case pane.Pane == "mod" && pane.Mod == e.ID:
			w.focus, w.zoom = i, false
			return
		case form < 0 && w.boundForm(pane) == e:
			form = i
		}
	}
	if form >= 0 {
		w.focus, w.zoom = form, false
		return
	}
	w.openMod(link.id)
}

// Status and navigation use the same checks against the last catalog scan.
func (w *workspace) resolveLink(link linkedMod) (*mod.Entry, string) {
	id := link.id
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
	if link.dashboard {
		if w.bindingEntry(id, e.Path, dashboardSchema) != e {
			return nil, "Not a dashboard"
		}
		return e, "Ready"
	}
	if w.bindingEntry(id, e.Path, formSchema) != e {
		return nil, "Not a render-only form"
	}
	return e, "Ready"
}
