package studio

import (
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Copy only the declarative view. Registration, placement, provider bindings
// and Chat permissions belong to the original dashboard.
func (w *workspace) copyDashboard(e mod.Entry, name string) bool {
	if !w.canPreviewTemplate() {
		return false
	}
	if !canRevise(e) || e.SchemaVersion != mod.DashboardCapabilities().SchemaVersion {
		w.notice = "Choose an enabled dashboard to copy"
		return false
	}
	matches := w.mods.catalogIndex().byID[e.ID]
	if len(matches) != 1 {
		w.notice = "Choose a unique saved dashboard"
		return false
	}
	current := &w.mods.entries[matches[0]]
	if current.ID != e.ID || current.Path != e.Path || current.Digest != e.Digest || !canRevise(*current) || current.SchemaVersion != e.SchemaVersion {
		w.notice = revisionChanged
		return false
	}
	if !current.Supports(w.provider().ID) {
		w.notice = "Dashboard unavailable for this agent"
		return false
	}
	if len(name) > 64 || strings.TrimSpace(name) != name || clean(name) != name || strings.ContainsAny(name, "/\\") || modID(name) == "mod" {
		w.notice = "Choose a short name with letters or numbers"
		return false
	}
	id := modID(name)
	for _, saved := range w.mods.entries {
		if saved.ID == id || strings.EqualFold(saved.ID, name) || strings.EqualFold(saved.Name, name) || strings.EqualFold(saved.Name, id) {
			w.notice = "Name or ID already in use · choose another name"
			return false
		}
	}
	if !current.Current() {
		w.notice = revisionChanged
		return false
	}
	preview, err := mod.Dashboard(name, current.View)
	if err != nil {
		w.notice = "Cannot copy dashboard · check its size and layout"
		return false
	}
	return w.previewDashboardTemplate(preview)
}
