package mod

import (
	"errors"
	"slices"
)

// MetricDashboard builds an independent dashboard preview in selection order.
func MetricDashboard(ids []MetricID) (Manifest, error) {
	if len(ids) < 2 {
		return Manifest{}, errors.New("Choose at least two metrics")
	}
	if len(ids) > len(dashboardMetrics) {
		return Manifest{}, errors.New("Choose each available metric only once")
	}
	view := make([]Component, len(ids))
	for i, id := range ids {
		if _, ok := LookupMetric(id); !ok {
			return Manifest{}, errors.New("Unknown dashboard metric")
		}
		if slices.Contains(ids[:i], id) {
			return Manifest{}, errors.New("Choose each available metric only once")
		}
		view[i] = Component{Kind: dashboardMetric, Binding: string(id)}
	}
	return Dashboard("Project metrics", view)
}
