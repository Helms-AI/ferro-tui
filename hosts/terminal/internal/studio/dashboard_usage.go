package studio

import (
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Resolve only the referring dashboards. A missing target still has callers.
func (w *workspace) dashboardsUsing(target mod.DestinationID) []libraryRef {
	if _, ok := linkedDestination(target); !ok {
		return nil
	}
	var refs []libraryRef
	for i := range w.mods.entries {
		e := &w.mods.entries[i]
		if w.bindingEntry(e.ID, e.Path, dashboardSchema) != e || !slices.Contains(e.ReferencedMods(), target) {
			continue
		}
		refs = append(refs, libraryRef{name: e.Name, id: e.ID, path: e.Path, digest: e.Digest})
	}
	return refs
}
