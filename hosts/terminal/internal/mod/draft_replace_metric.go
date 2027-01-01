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

type metricPosition struct {
	siblings *[]Component
	index    int
}

// Only traverse the bounded, validated copy of a draft returned by Current.
// Keep the owning slice so an edit can shorten a nested group or the root.
func (m *Manifest) uniqueMetric(id MetricID) (metricPosition, error) {
	var pos metricPosition
	var find func(*[]Component) error
	find = func(nodes *[]Component) error {
		for i := range *nodes {
			n := &(*nodes)[i]
			if n.Kind == dashboardMetric && n.Binding == string(id) {
				if pos.siblings != nil {
					return errors.New("Multiple matching metrics · choose a unique source")
				}
				pos = metricPosition{siblings: nodes, index: i}
			}
			if err := find(&n.Children); err != nil {
				return err
			}
		}
		return nil
	}
	if err := find(&m.View); err != nil {
		return metricPosition{}, err
	}
	if pos.siblings == nil {
		return metricPosition{}, errors.New("Source metric missing from dashboard")
	}
	return pos, nil
}
