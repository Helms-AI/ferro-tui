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
	seen := make(map[linkedMod]bool)
	check := func(link linkedMod) {
		if seen[link] {
			return
		}
		seen[link] = true
		if target, status := w.repairTarget(m.ID, link); target == nil {
			if review.unavailable == nil {
				review.unavailable = make(map[linkedMod]bool)
			}
			review.unavailable[link] = true
			review.warnings = append(review.warnings, link.label()+" · "+link.id+" · "+status)
		}
	}
	for dest := range m.NavigationLinks() {
		if link, ok := linkedDestination(dest); ok {
			check(link)
		}
	}
	for id := range m.MetricReferences() {
		check(linkedMod{id: id, dashboard: true, metrics: true})
	}
	return review
}
