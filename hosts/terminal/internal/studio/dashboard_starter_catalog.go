package studio

import (
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var previewStarterStart = regexp.MustCompile(`(?i)^(?:please +)?preview +(?:the +)?dashboard +template\b`)

// Only bundled template names and IDs can enter this path. Do not treat an
// unknown identifier as a file or a request for a provider.
func (w *workspace) previewBundledDashboard(text string) bool {
	text = strings.TrimSpace(text)
	prefix := previewStarterStart.FindString(text)
	if prefix == "" {
		return false
	}
	name := strings.TrimSpace(strings.TrimSuffix(text[len(prefix):], "."))
	catalog, err := mod.DashboardStarters()
	if err != nil {
		w.notice = "Dashboard templates unavailable"
		return true
	}
	if clean(text) == text && strings.HasPrefix(text[len(prefix):], " ") {
		for _, s := range catalog.Starters {
			if s.ID == name || strings.EqualFold(s.Title, name) {
				w.previewNamedDashboard(s.Title)
				return true
			}
		}
	}
	w.notice = "Try “Show dashboard templates” to choose a built-in design"
	return true
}
