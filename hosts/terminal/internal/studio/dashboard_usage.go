package studio

import (
	"iter"
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Resolve only the referring dashboards. A missing target still has callers.
// Keep the scan local to each request so a rescan cannot redirect old rows.
func (w *workspace) dashboardUsers(target mod.DestinationID) iter.Seq[libraryRef] {
	return func(yield func(libraryRef) bool) {
		if _, ok := linkedDestination(target); !ok {
			return
		}
		query := mod.NewReferenceQuery(target)
		for i := range w.mods.entries {
			e := &w.mods.entries[i]
			if e.SchemaVersion != dashboardSchema || !query.Matches(e.Manifest) || w.bindingEntry(e.ID, e.Path, dashboardSchema) != e {
				continue
			}
			if !yield(libraryRef{name: e.Name, id: e.ID, path: e.Path, digest: e.Digest}) {
				return
			}
		}
	}
}

func (w *workspace) dashboardsUsing(target mod.DestinationID) []libraryRef {
	return slices.Collect(w.dashboardUsers(target))
}
