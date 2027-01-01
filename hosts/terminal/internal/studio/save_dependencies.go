package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

type dependencyReview struct {
	warnings    []string
	unavailable map[linkedMod]bool
}

// Resolve against the current catalog. Opening a dashboard and sharing its
// metrics have different requirements, even for the same target ID.
func (w *workspace) reviewDependencies(m mod.Manifest) dependencyReview {
	var review dependencyReview
	if m.SchemaVersion != dashboardSchema {
		return review
	}
	w.visitBrokenLinks(m, func(_ mod.DestinationID, link linkedMod, status string) {
		if review.unavailable == nil {
			review.unavailable = make(map[linkedMod]bool)
		}
		review.unavailable[link] = true
		review.warnings = append(review.warnings, link.label()+" · "+link.id+" · "+status)
	})
	return review
}

func (w *workspace) visitBrokenLinks(m mod.Manifest, visit func(mod.DestinationID, linkedMod, string)) {
	seen := make(map[linkedMod]bool)
	check := func(from mod.DestinationID, link linkedMod) {
		if seen[link] {
			return
		}
		seen[link] = true
		if target, status := w.repairTarget(m.ID, link); target == nil {
			visit(from, link, status)
		}
	}
	for dest := range m.NavigationLinks() {
		if link, ok := linkedDestination(dest); ok {
			check(dest, link)
		}
	}
	for id := range m.MetricReferences() {
		check(mod.DestinationID("dashboard:"+id), linkedMod{id: id, dashboard: true, metrics: true})
	}
}
