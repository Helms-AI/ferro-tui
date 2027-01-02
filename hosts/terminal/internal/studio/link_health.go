package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Walk the current catalog in order. Keep only affected identities, with a
// fresh backing slice for each picker so old callbacks cannot be reused.
func (w *workspace) dashboardsNeedingRepair() []libraryRef {
	var affected []libraryRef
	// Do not retain availability across catalog updates or provider changes.
	broken := make(map[mod.DestinationID]bool, len(w.mods.entries))
	brokenMetrics := make(map[string]bool)
catalog:
	for i := range w.mods.entries {
		e := &w.mods.entries[i]
		if w.bindingEntry(e.ID, e.Path, dashboardSchema) != e {
			continue
		}
		for dest := range e.Manifest.NavigationLinks() {
			missing, seen := broken[dest]
			if !seen {
				if link, ok := linkedDestination(dest); ok {
					target, _ := w.resolveLink(link)
					missing = target == nil
				}
				broken[dest] = missing
			}
			if missing {
				affected = append(affected, libraryRef{e.Name, e.ID, e.Path, e.Digest})
				continue catalog
			}
		}
		for id := range e.Manifest.MetricReferences() {
			// A dashboard cannot use itself, even when others can read its metrics.
			missing, seen := brokenMetrics[id]
			if id == e.ID {
				missing = true
			} else if !seen {
				target, _ := w.metricSource(e.ID, id)
				missing = target == nil
				brokenMetrics[id] = missing
			}
			if missing {
				affected = append(affected, libraryRef{e.Name, e.ID, e.Path, e.Digest})
				break
			}
		}
	}
	return affected
}
