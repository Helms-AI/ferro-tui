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

	pos, err := m.uniqueMetric(from)
	if err != nil {
		return err
	}
	source := &(*pos.siblings)[pos.index]
	source.Binding, source.Label = string(to), ""
	return d.Push(m)
}

func (m *Manifest) uniqueMetric(id MetricID) (componentPosition, error) {
	pos, multiple := m.findComponent(func(n *Component) bool {
		return n.Kind == dashboardMetric && n.Binding == string(id)
	})
	if multiple {
		return componentPosition{}, errors.New("Multiple matching metrics · choose a unique source")
	}
	if pos.siblings == nil {
		return componentPosition{}, errors.New("Source metric missing from dashboard")
	}
	return pos, nil
}
