package mod

import (
	"errors"
	"slices"
)

func (d *Draft) metricReferencePreview(id string) (*Manifest, componentPosition, error) {
	if !validID.MatchString(id) {
		return nil, componentPosition{}, errors.New("Use an exact dashboard ID")
	}
	m, ok := d.Current()
	if !ok || m.SchemaVersion != dashboardVersion {
		return nil, componentPosition{}, errors.New("Open a dashboard preview first")
	}
	value := "dashboard:" + id
	pos, multiple := m.findComponent(func(c *Component) bool {
		return c.Kind == dashboardMetricsRef && c.Value == value
	})
	if multiple {
		return nil, componentPosition{}, errors.New("Multiple matching metric references · choose a unique reference")
	}
	return &m, pos, nil
}

// AddMetricReference adds a live projection without copying the other dashboard.
func (d *Draft) AddMetricReference(id string) error {
	m, pos, err := d.metricReferencePreview(id)
	if err != nil {
		return err
	}
	if pos.siblings != nil {
		return errors.New("Metrics from this dashboard already included")
	}
	m.appendDashboardContent(Component{Kind: dashboardMetricsRef, Value: "dashboard:" + id})
	return d.Push(*m)
}

// RemoveMetricReference removes a unique projection, preserving its container.
func (d *Draft) RemoveMetricReference(id string) error {
	m, pos, err := d.metricReferencePreview(id)
	if err != nil {
		return err
	}
	if pos.siblings == nil {
		return errors.New("Metric reference not found")
	}
	if len(*pos.siblings) == 1 {
		return errors.New("Only item here · add another item first")
	}
	*pos.siblings = slices.Delete(*pos.siblings, pos.index, pos.index+1)
	return d.Push(*m)
}
