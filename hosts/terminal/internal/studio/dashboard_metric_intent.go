package studio

import (
	"errors"
	"strconv"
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
func dashboardEditHint(m mod.Manifest) string {
	if m.SchemaVersion != 2 {
		return ""
	}
	if countDesign(m).totals["link:"+string(mod.DestinationProjectTasks)] > 0 {
		if hint := dashboardTaskHint(m); hint != "" {
			return hint
		}
	}
	if !mod.HasDashboardMetric(m.View, string(fileCount)) {
		return "Add the file count"
	}
	if !mod.HasDashboardMetric(m.View, string(lastTest)) {
		return "Add the last test result"
	}
	return ""
}

// Test the proposed edit on an isolated draft so row, component and size
// limits are checked without changing the user's undo history.
func dashboardTaskHint(m mod.Manifest) string {
	tasks, err := m.DashboardTasks()
	if err != nil && !errors.Is(err, mod.ErrNoTaskTable) {
		return ""
	}
	used := make(map[string]bool, len(tasks))
	for _, task := range tasks {
		used[strings.ToLower(strings.TrimSpace(task.Title))] = true
	}
	title := "Review API"
	if used["review api"] {
		title = "Write tests"
	}
	for i := 2; used[strings.ToLower(title)]; i++ {
		title = "Review API " + strconv.Itoa(i)
	}
	var draft mod.Draft
	if draft.Push(m) != nil || draft.EditDashboardTask(mod.TaskAdd, title) != nil {
		return ""
	}
	return "Add task " + title
}
