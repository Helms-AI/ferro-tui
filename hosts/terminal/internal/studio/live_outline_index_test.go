package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestLiveOutlineIndex(t *testing.T) {
	link := mod.Component{Kind: "navigate", Value: "dashboard:release"}
	action := mod.Component{Kind: "button", Action: "test"}
	group := func(label string, children ...mod.Component) mod.Component {
		return mod.Component{Kind: "group", Label: label, Children: children}
	}
	m, err := mod.Dashboard("Board", []mod.Component{
		{Kind: "text", Value: "Intro"},
		{Kind: "tabs", Children: []mod.Component{
			group("Hidden", link, action),
			group("Work", mod.Component{Kind: "tabs", Children: []mod.Component{
				group("Previous", link, action),
				group("Selected", link, action, mod.Component{Kind: "navigate", Value: "workflow:release"}),
			}}),
		}},
		{Kind: "navigate", Value: "runs.menu"},
	})
	if err != nil {
		t.Fatal(err)
	}
	items, err := mod.DashboardItems(m)
	if err != nil {
		t.Fatal(err)
	}
	d := dashboardView{height: 5, tabs: map[string]int{"/1": 1, "/1/1/0": 1}, cells: []dashboardCell{
		{target: "/1", count: 2, tab: 0},
		{target: "/1", count: 2, tab: 1},
		{target: "/1/1/0", count: 2, tab: 1, y: 1},
		{target: "/1/1/0/1/0:dashboard:release", action: "dashboard:release", y: 2},
		{target: "/1/1/0/1/1:test", action: "test", y: 3},
		{target: "/1/1/0/1/2:workflow:release", action: "workflow:release", y: 4},
		{target: "/2:runs.menu", action: "runs.menu", y: 5},
	}}
	for _, tc := range []struct {
		target        string
		scroll, index int
		kind          string
	}{
		{"/1", 0, 5, "group"}, {"/1/1/0", 0, 10, "group"},
		{"/1/1/0/1/0:dashboard:release", 0, 11, "navigate"},
		{"/1/1/0/1/1:test", 0, 12, "button"},
		{"/1/1/0/1/2:workflow:release", 0, 13, "navigate"},
		{"/2:runs.menu", 1, 14, "navigate"},
		{"/2:runs.menu", 0, 0, "text"}, {"/1", 1, 0, "text"},
		{"", 0, 0, "text"}, {"unknown", 0, 0, "text"},
	} {
		d.selected, d.scroll = tc.target, tc.scroll
		if got := d.outlineIndex(m.View); got != tc.index || items[got].Kind != tc.kind {
			t.Errorf("selection %q scroll %d: got %d, want %d", tc.target, tc.scroll, got, tc.index)
		}
	}
	d.selected = "/2:runs.menu"
	d.scroll = 1
	m.View[2].Value = "agents.menu"
	if got := d.outlineIndex(m.View); got != 0 {
		t.Fatal("stale destination mapped by position alone")
	}
}
