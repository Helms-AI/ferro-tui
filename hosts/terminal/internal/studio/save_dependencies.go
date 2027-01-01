package studio

import (
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

type dependencyReview struct {
	projections []string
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
	w.visitDependencies(m, func(_ mod.DestinationID, link linkedMod, target *mod.Entry, status string) {
		if target != nil {
			if link.metrics {
				review.projections = append(review.projections, projectionSummary(target))
			}
			return
		}
		if review.unavailable == nil {
			review.unavailable = make(map[linkedMod]bool)
		}
		review.unavailable[link] = true
		review.warnings = append(review.warnings, link.label()+" · "+link.id+" · "+status)
	})
	return review
}

func projectionSummary(target *mod.Entry) string {
	var names []string
	for _, metric := range target.ProjectedMetrics() {
		if descriptor, ok := mod.LookupMetric(mod.MetricID(metric.Binding)); ok {
			names = append(names, descriptor.Discovery)
		}
	}
	return target.ID + " → " + strings.Join(names, ", ")
}

func (w *workspace) visitBrokenLinks(m mod.Manifest, visit func(mod.DestinationID, linkedMod, string)) {
	w.visitDependencies(m, func(from mod.DestinationID, link linkedMod, target *mod.Entry, status string) {
		if target == nil {
			visit(from, link, status)
		}
	})
}

func (w *workspace) visitDependencies(m mod.Manifest, visit func(mod.DestinationID, linkedMod, *mod.Entry, string)) {
	seen := make(map[linkedMod]bool)
	check := func(from mod.DestinationID, link linkedMod) {
		if seen[link] {
			return
		}
		seen[link] = true
		target, status := w.repairTarget(m.ID, link)
		visit(from, link, target, status)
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
