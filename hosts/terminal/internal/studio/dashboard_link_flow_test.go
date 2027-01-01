package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardLinkReservesRows(t *testing.T) {
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{{Kind: "navigate", Value: "mods.paused"}, {Kind: "text", Value: "After"}}}}
	for _, tc := range []struct {
		cols    int
		preview bool
		want    string
	}{{42, true, "Open Paused Mods · Preview"}, {17, true, "Paused Mods"}, {12, true, "Widen pane"}, {12, false, "Widen pane"}} {
		var d dashboardView
		got := dashboardScreen(t, &d, &workspace{}, e, tc.cols, 4, tc.preview)
		link, after := strings.Index(got, tc.want), strings.Index(got, "After")
		if link < 0 || after < link || !strings.Contains(got[link:after], "\n") || d.click(1, 0) != "" {
			t.Errorf("expected a separate inert row at %d preview=%t: %q", tc.cols, tc.preview, got)
		}
	}
}
