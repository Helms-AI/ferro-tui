package studio

import (
	"errors"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Copy only the declarative view. Registration, placement, provider bindings
// and Chat permissions belong to the original dashboard.
func (w *workspace) copyDashboard(e mod.Entry, name string) bool {
	if !canRevise(e) || e.SchemaVersion != mod.DashboardCapabilities().SchemaVersion {
		w.notice = "Choose an enabled dashboard to copy"
		return false
	}
	return w.copyDashboardFrom(e.ID, name, &e)
}

func (w *workspace) copyDashboardFrom(source, name string, snapshot *mod.Entry) bool {
	if !w.canPreviewTemplate() {
		return false
	}
	current, err := w.verifiedDashboardSource(source)
	if err != nil {
		w.notice = err.Error()
		return false
	}
	// F9 can remain open across a catalog reload. Never substitute a new entry.
	if snapshot != nil && (current.ID != snapshot.ID || current.Path != snapshot.Path || current.Digest != snapshot.Digest) {
		w.notice = revisionChanged
		return false
	}
	if !w.availableCopyName(name) {
		return false
	}
	preview, err := mod.Dashboard(name, current.View)
	if err != nil {
		w.notice = "Cannot copy dashboard · check its size and layout"
		return false
	}
	return w.previewDashboardTemplate(preview)
}

// Prefer an exact ID over display names. A unique name is insufficient
// when a second registration shares the ID used for subsequent checks.
func (w *workspace) uniqueModSource(source, missing string) (*mod.Entry, error) {
	ids := w.mods.catalogIndex().byID
	const ambiguous = "Multiple Mods match · check names and IDs in F9"
	var chosen *mod.Entry
	if matches := ids[source]; len(matches) > 0 {
		chosen = &w.mods.entries[matches[0]]
	} else {
		for i := range w.mods.entries {
			entry := &w.mods.entries[i]
			if strings.EqualFold(entry.Name, source) {
				if chosen != nil {
					return nil, errors.New(ambiguous)
				}
				chosen = entry
			}
		}
	}
	if chosen == nil || chosen.ID == "" {
		return nil, errors.New(missing)
	}
	if len(ids[chosen.ID]) != 1 {
		return nil, errors.New(ambiguous)
	}
	return chosen, nil
}

func (w *workspace) verifiedDashboardSource(source string) (*mod.Entry, error) {
	chosen, err := w.uniqueModSource(source, "Choose a saved dashboard · F9 to browse")
	if err != nil {
		return nil, err
	}
	if !canRevise(*chosen) || chosen.SchemaVersion != mod.DashboardCapabilities().SchemaVersion {
		return nil, errors.New("Choose an enabled dashboard")
	}
	if !chosen.Supports(w.provider().ID) {
		return nil, errors.New("Dashboard unavailable for this agent")
	}
	if !chosen.Current() {
		return nil, errors.New(revisionChanged)
	}
	return chosen, nil
}

func (w *workspace) availableCopyName(name string) bool {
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
	return true
}
