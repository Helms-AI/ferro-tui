package studio

import (
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func dashboardScreen(t *testing.T, d *dashboardView, w *workspace, e *mod.Entry, cols, rows int, preview bool) string {
	t.Helper()
	s := composerScreen(t, cols+4, rows+4)
	d.draw(w, painter{s, defaults().palette(), cols + 4, rows + 4}, rect{2, 2, cols, rows}, e, true, preview)
	s.Show()
	return screenText(s)
}

func dashboardKey(d *dashboardView, k tcell.Key) string { return d.key(tcell.NewEventKey(k, 0, 0)) }

func TestModDashboardTabsAndResize(t *testing.T) {
	w := &workspace{commands: spec.Actions, ready: map[string]bool{"check": true, "build": true}}
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{
		{Kind: "tabs", Children: []mod.Component{
			{Kind: "group", Label: "One", Children: []mod.Component{{Kind: "button", Label: "Misleading", Action: "check"}}},
			{Kind: "group", Label: "Two", Children: []mod.Component{{Kind: "button", Label: "Ship", Action: "build"}}},
		}},
	}}}
	var d dashboardView
	draw := func(cols int, preview bool) string { return dashboardScreen(t, &d, w, e, cols, 8, preview) }
	if got := draw(60, false); !strings.Contains(got, "Check project") || strings.Contains(got, "Build project") {
		t.Fatal(got)
	}
	dashboardKey(&d, tcell.KeyRight)
	if got := draw(60, false); !strings.Contains(got, "Build project") || strings.Contains(got, "Check project") {
		t.Fatal(got)
	}
	dashboardKey(&d, tcell.KeyDown)
	draw(24, false)
	if a := dashboardKey(&d, tcell.KeyEnter); a != "build" {
		t.Fatal(a)
	}
	if a := d.click(2, 0); a != "" {
		t.Fatal("tab dispatched", a)
	}
	if got := draw(60, false); !strings.Contains(got, "Check project") {
		t.Fatal(got)
	}
	if a := d.click(2, 1); a != "check" {
		t.Fatal(a)
	}
	draw(60, true)
	if d.click(2, 1) != "" || dashboardKey(&d, tcell.KeyEnter) != "" {
		t.Fatal("preview activated tool")
	}
	w.ready["check"] = false
	if got := draw(60, false); !strings.Contains(got, "Unavailable") || d.click(2, 1) != "" {
		t.Fatal(got)
	}
}

func TestModDashboardFactsAndScroll(t *testing.T) {
	now := time.Now()
	w := &workspace{scanned: now, files: []string{"a"}, commands: spec.Actions, ready: map[string]bool{"test": true}}
	w.runs.revision = 1
	w.runs.facts = map[string]runObservation{"check": {outcome: "Old", at: now}, "test": {outcome: "Passed", at: now, revision: 1}}
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{
		{Kind: "metric", Binding: "workspace.files"}, {Kind: "metric", Binding: "tools.ready"},
		{Kind: "metric", Binding: "run.check"}, {Kind: "metric", Binding: "run.test"}, {Kind: "metric", Binding: "run.build"},
		{Kind: "list", Rows: [][]string{{"First"}, {"Last"}}},
		{Kind: "table", Columns: []string{"Key", "Value"}, Rows: [][]string{{"State", "Queued"}}},
		{Kind: "button", Action: "test"},
	}}}
	var d dashboardView
	got := dashboardScreen(t, &d, w, e, 64, 22, false)
	for _, word := range []string{"1 file", "ready", "Stale", "Old", "Passed", "No result", "First", "Last", "Key", "Value", "Queued"} {
		if !strings.Contains(got, word) {
			t.Errorf("missing %q: %s", word, got)
		}
	}
	draw := func() string { return dashboardScreen(t, &d, w, e, 24, 4, false) }
	draw()
	dashboardKey(&d, tcell.KeyHome)
	draw()
	if dashboardKey(&d, tcell.KeyEnter) != "" {
		t.Fatal("hidden button dispatched")
	}
	dashboardKey(&d, tcell.KeyEnd)
	if got := draw(); !strings.Contains(got, "Run tests") {
		t.Fatal(got)
	}
	if d.click(-1, 3) != "" || d.click(24, 3) != "" || d.click(2, 4) != "" || d.click(2, 3) != "test" {
		t.Fatal("scroll hit targets")
	}
	dashboardKey(&d, tcell.KeyPgUp)
	if got := draw(); strings.Contains(got, "Run tests") {
		t.Fatal(got)
	}
}

func TestModDashboardColumns(t *testing.T) {
	var d dashboardView
	w := &workspace{commands: spec.Actions, ready: map[string]bool{"check": true, "build": true}}
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{{Kind: "group", Value: "horizontal", Children: []mod.Component{
		{Kind: "button", Action: "check"}, {Kind: "button", Action: "build"},
	}}, {Kind: "text", Value: "Summary"}}}}
	if got := dashboardScreen(t, &d, w, e, 80, 6, false); !strings.Contains(got, "Summary") || d.click(60, 0) != "build" || d.click(2, 0) != "check" {
		t.Fatal(got)
	}
	if got := dashboardScreen(t, &d, w, e, 26, 6, false); d.click(2, 1) != "build" || d.click(2, 0) != "check" {
		t.Fatal(got)
	}
}

func TestModDashboardNarrowTabs(t *testing.T) {
	w := &workspace{commands: spec.Actions, ready: map[string]bool{"build": true}}
	var sections []mod.Component
	for _, name := range []string{"Project", "Files", "Summary", "Stats", "Reports", "Tests", "Changes", "Release"} {
		sections = append(sections, mod.Component{Kind: "group", Label: name, Children: []mod.Component{{Kind: "button", Action: "build"}}})
	}
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{{Kind: "tabs", Children: sections}}}}
	var d dashboardView
	draw := func() string { return dashboardScreen(t, &d, w, e, 24, 4, false) }
	if got := draw(); !strings.Contains(got, "Project") {
		t.Fatal(got)
	}
	dashboardKey(&d, tcell.KeyLeft)
	if d.click(2, 1) != "" {
		t.Fatal("stale hit target survived tab change")
	}
	if got := draw(); !strings.Contains(got, "Release") {
		t.Fatal(got)
	}
	d.click(22, 0)
	if got := draw(); !strings.Contains(got, "Project") {
		t.Fatal(got)
	}
}
