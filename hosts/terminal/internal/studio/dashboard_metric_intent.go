package studio

import (
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Match one complete instruction. Leave questions, placement requests and
// compound edits for the normal design review.
func requestedDashboardMetric(text string) (string, bool) {
	text = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(text)), ".")
	target, ok := strings.CutPrefix(strings.TrimPrefix(text, "please "), "add ")
	if !ok {
		return "", false
	}
	target = strings.TrimPrefix(strings.TrimPrefix(target, "a metric for "), "the ")
	if label, ok := strings.CutSuffix(target, " metric"); ok {
		for _, id := range mod.DashboardCapabilities().Bindings {
			metric, _ := mod.LookupMetric(mod.MetricID(id))
			if strings.EqualFold(label, metric.Title) || strings.EqualFold(label, metric.Discovery) {
				return id, true
			}
		}
		return "", false
	}
	target = strings.TrimPrefix(strings.TrimPrefix(target, "last "), "latest ")
	for _, binding := range mod.DashboardCapabilities().Bindings {
		if binding == target {
			return binding, true
		}
		switch panelBinding(binding) {
		case panelBinding(mod.MetricAgentActivity), panelBinding(mod.MetricModsReady), panelBinding(mod.MetricModsPaused), panelBinding(mod.MetricModsDisabled):
			if target == strings.ToLower(panelBinding(binding).title()) {
				return binding, true
			}
		case panelBinding(mod.MetricOperation):
			if target == "git operation" {
				return binding, true
			}
		case fileCount:
			if target == "file count" || target == "ferro file count" {
				return binding, true
			}
		case toolCount:
			if target == "tool readiness" || target == "ready tool count" {
				return binding, true
			}
		case lastTest, lastBuild, lastCheck:
			action := strings.TrimPrefix(binding, "run.")
			if target == action+" result" || target == action+" status" {
				return binding, true
			}
		}
	}
	return "", false
}

// Offer an edit the current template can accept, including nested metrics.
func dashboardMetricHint(m mod.Manifest) string {
	if m.SchemaVersion != 2 {
		return ""
	}
	if !mod.HasDashboardMetric(m.View, string(fileCount)) {
		return "Add the file count"
	}
	if !mod.HasDashboardMetric(m.View, string(lastTest)) {
		return "Add the last test result"
	}
	return ""
}
