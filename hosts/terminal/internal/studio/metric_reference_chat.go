package studio

import (
	"errors"
	"slices"
)

// Removing an exact ID must still work after uninstalling its source.
// Resolve display names only when the request has no literal match.
func (w *workspace) editMetricReference(name string, remove bool) error {
	b := &w.mods.builder
	if remove {
		if slices.Contains(slices.Collect(b.preview.entry.Manifest.MetricReferences()), name) {
			return b.history.RemoveMetricReference(name)
		}
		source, err := w.uniqueModSource(name, "Remove shared metrics by dashboard ID")
		if err != nil {
			return err
		}
		return b.history.RemoveMetricReference(source.ID)
	}
	id, err := w.metricReferenceID(name)
	if err != nil {
		return err
	}
	return b.history.AddMetricReference(id)
}

func (w *workspace) metricReferenceID(name string) (string, error) {
	b := &w.mods.builder
	source, err := w.verifiedDashboardSource(name)
	if err != nil {
		return "", err
	}
	if w.mods.catalogIndex().duplicatePaths[source.Path] {
		return "", errors.New("Multiple Mods share this file · Check F9")
	}
	if b.original != nil && (source.ID == b.original.ID || source.Path == b.original.Path) {
		return "", errors.New("Choose another dashboard as the source")
	}
	if len(source.ProjectedMetrics()) == 0 {
		return "", errors.New("Choose a dashboard with its own metrics")
	}
	return source.ID, nil
}
