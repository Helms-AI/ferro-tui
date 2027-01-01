package studio

import (
	"maps"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestOutlineTabs(t *testing.T) {
	metric := func(id mod.MetricID) mod.Component { return mod.Component{Kind: "metric", Binding: string(id)} }
	tab := func(body ...mod.Component) mod.Component {
		return mod.Component{Kind: "group", Label: "Checks", Children: body}
	}
	strip := func(groups ...mod.Component) mod.Component { return mod.Component{Kind: "tabs", Children: groups} }
	m, err := mod.Dashboard("Review", []mod.Component{
		strip(tab(metric(mod.MetricTools)), tab(metric(mod.MetricFiles))),
		strip(tab(metric(mod.MetricBuild)), tab(
			strip(tab(metric(mod.MetricCheck)), tab(tab(metric(mod.MetricTest)))),
			metric(mod.MetricOperation),
		)),
		metric(mod.MetricBranch),
	})
	if err != nil {
		t.Fatal(err)
	}
	items, err := mod.DashboardItems(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		binding mod.MetricID
		tabs    map[string]int
		strip   string
	}{
		{mod.MetricFiles, map[string]int{"/0": 1}, "/0"},
		{mod.MetricBuild, map[string]int{"/1": 0}, "/1"},
		{mod.MetricCheck, map[string]int{"/1": 1, "/1/1/0": 0}, "/1/1/0"},
		{mod.MetricTest, map[string]int{"/1": 1, "/1/1/0": 1}, "/1/1/0"},
		{mod.MetricOperation, map[string]int{"/1": 1}, "/1"},
		{mod.MetricBranch, nil, ""},
	} {
		t.Run(string(tc.binding), func(t *testing.T) {
			for i, item := range items {
				if item.Binding != tc.binding {
					continue
				}
				tabs, strip := outlineTabs(m.View, i)
				if !maps.Equal(tabs, tc.tabs) || strip != tc.strip {
					t.Fatalf("row %d: got %v %q, want %v %q", i, tabs, strip, tc.tabs, tc.strip)
				}
				return
			}
			t.Fatal("missing outline binding")
		})
	}
	for _, index := range []int{-1, 0, len(items), len(items) + 1} {
		if tabs, strip := outlineTabs(m.View, index); len(tabs) != 0 || strip != "" {
			t.Fatalf("unexpected ancestors at %d: %v %q", index, tabs, strip)
		}
	}
}
