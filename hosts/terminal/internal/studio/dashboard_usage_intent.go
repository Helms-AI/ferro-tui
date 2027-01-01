package studio

import (
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const dashboardUsageMenu = "Used by dashboards"

var dashboardUsageStart = regexp.MustCompile(`(?i)^(?:which +dashboards +use|what +uses) +(?:the +)?(saved +)?(dashboard|workflow)\b`)

// Raw IDs can still be traced after an uninstall. A saved name must
// resolve to a single verified file before looking up its stable ID.
func (w *workspace) browseDashboardUsage(text string) bool {
	question := strings.TrimSpace(text)
	match := dashboardUsageStart.FindStringSubmatch(question)
	if match == nil {
		return false
	}
	kind := strings.ToLower(match[2])
	raw := strings.TrimSuffix(strings.TrimSuffix(question[len(match[0]):], "?"), ".")
	id := strings.TrimSpace(raw)
	if match[1] != "" {
		source, err := w.savedLinkID(kind, raw)
		if err != nil {
			w.notice = err.Error()
			return true
		}
		id = source
	}
	dest := mod.DestinationID(kind + ":" + id)
	if _, ok := linkedDestination(dest); !ok || clean(text) != text || !strings.HasPrefix(raw, " ") {
		w.notice = "Use an exact ID or a saved name"
		return true
	}
	w.showDashboardUsage(dest)
	return true
}

func (w *workspace) showDashboardUsage(dest mod.DestinationID) {
	w.menuAt(dashboardUsageMenu)
	w.mods.usageTarget = dest
	w.mods.library = w.dashboardsUsing(dest)
}
