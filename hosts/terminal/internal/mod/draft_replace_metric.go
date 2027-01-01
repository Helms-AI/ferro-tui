package mod

import "errors"

// ReplaceDashboardMetric changes one unambiguous metric in place, including
// inside inactive tabs. The replacement uses its own default display label.
func (d *Draft) ReplaceDashboardMetric(from, to MetricID) error {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != dashboardVersion {
		return errors.New("Open a dashboard preview first")
	}
	for _, id := range []MetricID{from, to} {
		if _, ok := LookupMetric(id); !ok {
			return errors.New("Unknown dashboard metric")
		}
	}
	if HasDashboardMetric(m.View, string(to)) {
		return errors.New("Metric already on dashboard")
	}

	var source *Component
	var find func([]Component) error
	find = func(nodes []Component) error {
		for i := range nodes {
			n := &nodes[i]
			if n.Kind == dashboardMetric && n.Binding == string(from) {
				if source != nil {
					return errors.New("Multiple matching metrics · choose a unique source")
				}
				source = n
			}
			if err := find(n.Children); err != nil {
				return err
			}
		}
		return nil
	}
	if err := find(m.View); err != nil {
		return err
	}
	if source == nil {
		return errors.New("Source metric missing from dashboard")
	}
	source.Binding, source.Label = string(to), ""
	return d.Push(m)
}
