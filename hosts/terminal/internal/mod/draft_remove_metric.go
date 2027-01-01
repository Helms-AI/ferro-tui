package mod

import (
	"errors"
	"slices"
)

// RemoveDashboardMetric removes a unique metric as one undoable edit.
// Preserve each tab and group, even when the metric is its only child.
func (d *Draft) RemoveDashboardMetric(id MetricID) error {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != dashboardVersion {
		return errors.New("Open a dashboard preview first")
	}
	if _, ok := LookupMetric(id); !ok {
		return errors.New("Unknown dashboard metric")
	}
	pos, err := m.uniqueMetric(id)
	if err != nil {
		return err
	}
	if len(*pos.siblings) == 1 {
		return errors.New("Only item here · replace the metric instead")
	}
	*pos.siblings = slices.Delete(*pos.siblings, pos.index, pos.index+1)
	return d.Push(m)
}
