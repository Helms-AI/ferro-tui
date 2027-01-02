package mod_test

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestNavigationLinks(t *testing.T) {
	m, err := mod.Dashboard("Review", []mod.Component{
		{Kind: "navigate", Value: "runs.menu"},
		{Kind: "tabs", Children: []mod.Component{
			{Kind: "group", Label: "Work", Children: []mod.Component{
				{Kind: "navigate", Value: "workflow:review"},
				{Kind: "text", Value: "dashboard:ignore"},
			}},
			{Kind: "group", Label: "Tools", Children: []mod.Component{
				{Kind: "navigate", Value: "dashboard:tools"},
				{Kind: "navigate", Value: "runs.menu"},
			}},
		}},
		{Kind: "navigate", Value: "agents.ask"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []mod.DestinationID{mod.DestinationRuns, "workflow:review", "dashboard:tools", mod.DestinationRuns, mod.DestinationAskAgents}
	links := m.NavigationLinks()
	var first []mod.DestinationID
	for link := range links {
		first = append(first, link)
		if len(first) == 2 {
			break
		}
	}
	if !slices.Equal(first, want[:2]) {
		t.Fatalf("early stop: %v", first)
	}
	if got := slices.Collect(links); !slices.Equal(got, want) {
		t.Fatalf("links out of order: %v", got)
	}
	if got := slices.Collect(mod.Manifest{}.NavigationLinks()); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestNavigationLinksAllocations(t *testing.T) {
	m := mod.Manifest{View: []mod.Component{{Kind: "group", Children: []mod.Component{{Kind: "navigate", Value: "workflow:review"}}}}}
	var count int
	allocs := testing.AllocsPerRun(100, func() {
		count = 0
		for range m.NavigationLinks() {
			count++
		}
	})
	if count != 1 || allocs != 0 {
		t.Fatalf("links %d allocations %v", count, allocs)
	}
}
