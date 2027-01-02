package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardLinkVerbs(t *testing.T) {
	w := fixture(t)
	for _, tc := range []struct {
		destination string
		preview     bool
		want        string
	}{
		{"themes.preview", false, "↵ Preview theme"},
		{"themes.preview", true, "Theme picker · Preview"},
		{"agents.ask", false, "↵ Ask agents"},
		{"tables.local", false, "↵ Search tables"},
	} {
		e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{{Kind: "navigate", Value: tc.destination}}}}
		action := tc.destination
		if tc.preview {
			action = ""
		}
		for _, cols := range []int{60, 24} {
			var d dashboardView
			text := dashboardScreen(t, &d, w, e, cols, 6, tc.preview)
			if len(d.cells) != 1 || d.cells[0].text != tc.want || d.cells[0].action != action || !strings.Contains(text, tc.want) || strings.Contains(text, "Open Preview theme") || strings.Contains(text, "Preview theme · Preview") {
				t.Errorf("%s at %d columns: expected %q with action %q, got\n%s", tc.destination, cols, tc.want, action, text)
			}
		}
	}
}
