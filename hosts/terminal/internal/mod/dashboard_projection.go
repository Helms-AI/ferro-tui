package mod

import "iter"

// ProjectedMetrics exposes only distinct host bindings from a dashboard's
// own view. References are leaves, so no other Mod is resolved here.
func (m Manifest) ProjectedMetrics() []Component {
	if m.SchemaVersion != dashboardVersion {
		return nil
	}
	var metrics []Component
	hasDashboardComponent(m.View, func(node Component) bool {
		if node.Kind != dashboardMetric {
			return false
		}
		if _, ok := LookupMetric(MetricID(node.Binding)); !ok {
			return false
		}
		for _, metric := range metrics {
			if metric.Binding == node.Binding {
				return false
			}
		}
		if metrics == nil {
			metrics = make([]Component, 0, dashboardProjectionLimit)
		}
		metrics = append(metrics, Component{Kind: dashboardMetric, Binding: node.Binding})
		return len(metrics) == dashboardProjectionLimit
	})
	return metrics
}

// MetricReferences yields raw dashboard IDs in view order, retaining
// repeated references so callers can detect ambiguous repairs.
func (m Manifest) MetricReferences() iter.Seq[string] {
	view := m.View
	return func(yield func(string) bool) {
		hasDashboardComponent(view, func(node Component) bool {
			if node.Kind != dashboardMetricsRef {
				return false
			}
			id, ok := DashboardTarget(DestinationID(node.Value))
			return ok && !yield(id)
		})
	}
}
