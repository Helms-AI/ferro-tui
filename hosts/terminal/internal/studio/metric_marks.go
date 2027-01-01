package studio

import (
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

type metricMarks []mod.MetricID

func (w *workspace) toggleMetricMark() {
	index := w.choice
	for sample := range w.matchingExamples() {
		if index != 0 {
			index--
			continue
		}
		id := sample.metric
		if id == "" {
			w.notice = "Only metrics can be marked"
			return
		}
		marks := &w.mods.metricMarks
		if at := slices.Index(*marks, id); at >= 0 {
			*marks = slices.Delete(*marks, at, at+1)
		} else {
			*marks = append(*marks, id)
		}
		return
	}
}

func (m metricMarks) request() string {
	if len(m) == 1 {
		return "Build a dashboard showing the " + string(m[0]) + " metric."
	}
	labels := make([]string, len(m))
	for i, id := range m {
		metric, _ := mod.LookupMetric(id)
		labels[i] = metric.Discovery
	}
	return "Build a dashboard showing " + strings.Join(labels, ", ") + "."
}

func (m metricMarks) preview() (mod.Manifest, error) {
	if len(m) == 1 {
		return mod.DashboardMetricExample(m[0])
	}
	return mod.MetricDashboard(m)
}
