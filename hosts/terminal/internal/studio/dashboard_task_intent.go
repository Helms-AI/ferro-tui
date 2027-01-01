package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var (
	dashboardTaskStart = regexp.MustCompile(`(?i)^(?:please\s+)?(add|start|complete|reopen)\s+task\b`)
	errDashboardTask   = errors.New(`Try “Add task Review API” or quote a title like "Review API and CI"`)
)

func requestedDashboardTask(text string) (edit mod.TaskEdit, title string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	start := dashboardTaskStart.FindStringSubmatch(text)
	if start == nil {
		return "", "", false, nil
	}
	raw := tabMoveTitle.FindStringSubmatch(text[len(start[0]):])
	if raw == nil || clean(text) != text {
		return "", "", true, errDashboardTask
	}
	title, ok := sectionTitle(raw[1])
	if !ok {
		return "", "", true, errDashboardTask
	}
	switch strings.ToLower(start[1]) {
	case "add":
		edit = mod.TaskAdd
	case "start":
		edit = mod.TaskStart
	case "complete":
		edit = mod.TaskComplete
	case "reopen":
		edit = mod.TaskReopen
	default:
		return "", "", true, errDashboardTask
	}
	return edit, title, true, nil
}
