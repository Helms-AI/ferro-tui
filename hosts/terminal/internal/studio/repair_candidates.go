package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Keep the catalog's order and freeze only the identity of each eligible target.
func (w *workspace) repairCandidates(source *mod.Entry, broken linkedMod) []libraryRef {
	if source == nil {
		return nil
	}
	excluded := map[string]bool{source.ID: true, broken.id: true}
	if broken.metrics {
		for id := range source.Manifest.MetricReferences() {
			excluded[id] = true
		}
	} else {
		for _, dest := range mod.DashboardDestinations(source.Manifest) {
			if link, ok := linkedDestination(mod.DestinationID(dest)); ok && link.dashboard == broken.dashboard {
				excluded[link.id] = true
			}
		}
	}
	var refs []libraryRef
	for i := range w.mods.entries {
		e := &w.mods.entries[i]
		if excluded[e.ID] {
			continue
		}
		candidate := broken
		candidate.id = e.ID
		if target, _ := w.repairTarget(source.ID, candidate); target == e {
			refs = append(refs, libraryRef{name: e.Name, id: e.ID, path: e.Path, digest: e.Digest})
		}
	}
	return refs
}
