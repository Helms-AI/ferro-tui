package mod_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardMetricsComponent(t *testing.T) {
	ref := mod.Component{Kind: "metrics", Value: "dashboard:project-pulse"}
	m, err := mod.Dashboard("Workspace", []mod.Component{ref})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Commands) != 1 || m.Commands[0].Action != "render" || len(slices.Collect(m.NavigationLinks())) != 0 || len(m.ProjectedMetrics()) != 0 {
		t.Fatal("reference supplied commands, navigation or indirect metrics")
	}
	outline, err := mod.DashboardOutline(m)
	if err != nil || !slices.Equal(outline, []mod.DashboardPart{{Label: "Dashboard · project-pulse", Detail: "Live metrics"}}) {
		t.Fatal(outline, err)
	}
	group := mod.Component{Kind: "group", Children: []mod.Component{ref, ref}}
	view := []mod.Component{group, group}
	if _, err := mod.Dashboard("Workspace", view); err != nil {
		t.Fatal(err)
	}
	if _, err := mod.Dashboard("Workspace", append(view, ref)); err == nil {
		t.Fatal("accepted fifth reference across groups")
	}
}

func TestDashboardMetricsValidation(t *testing.T) {
	reject := func(c mod.Component) {
		t.Helper()
		if _, err := mod.Dashboard("Workspace", []mod.Component{c}); err == nil || strings.Contains(err.Error(), "private") {
			t.Fatal("unsafe metrics reference", err)
		}
	}
	for _, value := range []string{"", "dashboard:", "workflow:private", "runs.menu", "dashboard:Private", "dashboard:private/path", "dashboard:" + strings.Repeat("a", 49)} {
		reject(mod.Component{Kind: "metrics", Value: value})
	}
	for _, c := range []mod.Component{{Label: "private"}, {Tone: "accent"}, {Shortcut: "a"}, {Binding: "run.test"}, {Action: "test"}, {Columns: []string{}}, {Rows: [][]string{}}, {Children: []mod.Component{{Kind: "metric", Binding: "run.test"}}}} {
		c.Kind, c.Value = "metrics", "dashboard:private"
		reject(c)
	}
}

func TestProjectedMetrics(t *testing.T) {
	m, err := mod.Dashboard("Pulse", []mod.Component{
		{Kind: "metric", Binding: "run.test", Label: "private"},
		{Kind: "button", Action: "build"},
		{Kind: "tabs", Children: []mod.Component{
			{Kind: "group", Label: "Work", Children: []mod.Component{{Kind: "metric", Binding: "run.test"}, {Kind: "metric", Binding: "git.branch"}}},
			{Kind: "group", Label: "Other", Children: []mod.Component{{Kind: "text", Value: "private"}, {Kind: "metric", Binding: "run.check"}}},
		}},
		{Kind: "metric", Binding: "tools.ready"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []mod.Component{{Kind: "metric", Binding: "run.test"}, {Kind: "metric", Binding: "git.branch"}, {Kind: "metric", Binding: "run.check"}}
	got := m.ProjectedMetrics()
	if !reflect.DeepEqual(got, want) {
		t.Fatal("expected distinct host bindings in view order", got)
	}
	got[0].Binding = "changed"
	if !reflect.DeepEqual(m.ProjectedMetrics(), want) || m.View[0].Label != "private" {
		t.Fatal("shared mutable projection")
	}
	m.View = []mod.Component{{Kind: "metric", Binding: "private"}, {Kind: "navigate", Value: "dashboard:other"}}
	if len(m.ProjectedMetrics()) != 0 {
		t.Fatal("projected unknown bindings or links")
	}
}
