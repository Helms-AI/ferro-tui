package studio

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardAdaptiveTabs(t *testing.T) {
	labels := []string{"Agent monitor", "Git dashboard", "Tool Readiness", "Test monitor"}
	var sections []mod.Component
	for i, label := range labels {
		sections = append(sections, mod.Component{Kind: "group", Label: label, Children: []mod.Component{{Kind: "text", Value: fmt.Sprintf("Panel %d", i+1)}}})
	}
	m, err := mod.Dashboard("Ops", []mod.Component{{Kind: "tabs", Children: sections}})
	if err != nil {
		t.Fatal(err)
	}
	w := fixture(t)
	e := &mod.Entry{Manifest: m}
	var d dashboardView
	narrow := func(active int) string {
		t.Helper()
		text := dashboardScreen(t, &d, w, e, 47, 6, false)
		strip := strings.Split(text, "\n")[2]
		want := fmt.Sprintf("%d/4 %s", active+1, labels[active])
		if !strings.Contains(strip, "‹") || !strings.Contains(strip, "›") || !strings.Contains(strip, want) || !strings.Contains(text, fmt.Sprintf("Panel %d", active+1)) {
			t.Fatalf("expected arrows and %q at 47 columns, got %q", want, strip)
		}
		return strip
	}
	click := func(strip, arrow string) {
		t.Helper()
		before, _, ok := strings.Cut(strip, arrow)
		if !ok || d.click(width(before)-2, 0) != "" {
			t.Fatalf("expected %s tab navigation only", arrow)
		}
	}
	click(narrow(0), "›")
	narrow(1)
	dashboardKey(&d, tcell.KeyRight)
	narrow(2)
	dashboardKey(&d, tcell.KeyLeft)
	click(narrow(1), "‹")
	click(narrow(0), "‹")
	narrow(3)
	wide := dashboardScreen(t, &d, w, e, 100, 6, false)
	for _, label := range labels {
		if !strings.Contains(wide, label) {
			t.Errorf("wide view missing %q", label)
		}
	}
	if strings.ContainsAny(wide, "‹›") || !strings.Contains(wide, "Panel 4") {
		t.Fatal("wide view did not restore full strip and selection", wide)
	}
}
