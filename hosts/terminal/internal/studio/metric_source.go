package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

func (w *workspace) metricSource(ownerID, targetID string) (*mod.Entry, string) {
	if ownerID == targetID {
		return nil, "Self reference"
	}
	source, status := w.resolveLink(linkedMod{id: targetID, dashboard: true})
	if source != nil && len(source.ProjectedMetrics()) == 0 {
		return nil, "No metrics"
	}
	return source, status
}

func (w *workspace) repairTarget(ownerID string, link linkedMod) (*mod.Entry, string) {
	if link.metrics {
		return w.metricSource(ownerID, link.id)
	}
	return w.resolveLink(link)
}
