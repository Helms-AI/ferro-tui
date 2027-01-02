package studio

import (
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var metricComposition = regexp.MustCompile(`(?i)^(?:please )?(?:build|create) (?:me )?a dashboard (?:showing|with) (.+?)[.!]?$`)
var compositionSeparator = regexp.MustCompile(`(?i) *, *(?:and +)?| +and +`)

// Only claim a complete list of public metrics. Single examples and
// instructions involving custom data keep their normal design review.
func compositionMetrics(text string) []mod.MetricID {
	if len(text) > 1024 {
		return nil
	}
	match := metricComposition.FindStringSubmatch(strings.TrimSpace(text))
	if match == nil {
		return nil
	}
	bindings := mod.DashboardCapabilities().Bindings
	parts := compositionSeparator.Split(match[1], len(bindings)+1)
	if len(parts) < 2 || len(parts) > len(bindings) {
		return nil
	}
	ids := make([]mod.MetricID, 0, len(parts))
	for _, part := range parts {
		label := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(part)), "the ")
		var found mod.MetricID
		for _, binding := range bindings {
			metric, _ := mod.LookupMetric(mod.MetricID(binding))
			if label == binding || strings.EqualFold(label, metric.Discovery) || strings.EqualFold(label, metric.Title) {
				if found != "" {
					return nil
				}
				found = metric.ID
			}
		}
		if found == "" {
			return nil
		}
		ids = append(ids, found)
	}
	return ids
}

func (w *workspace) startMetricComposition(text string) bool {
	ids := compositionMetrics(text)
	if ids == nil {
		return false
	}
	m, err := mod.MetricDashboard(ids)
	if err != nil {
		w.notice = err.Error()
	} else if w.previewDashboardTemplate(m) {
		w.draft.set("")
	}
	return true
}
