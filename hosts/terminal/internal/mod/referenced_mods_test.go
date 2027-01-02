package mod_test

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestReferencedMods(t *testing.T) {
	root := orderedTabs()
	root.Children[0].Children = []mod.Component{
		{Kind: "navigate", Value: "agents.menu"},
		{Kind: "metrics", Value: "dashboard:zulu"},
		{Kind: "navigate", Value: "workflow:zulu"},
	}
	root.Children[1].Children = []mod.Component{
		{Kind: "navigate", Value: "dashboard:zulu"},
		{Kind: "navigate", Value: "dashboard:alpha"},
		{Kind: "metrics", Value: "dashboard:alpha"},
	}
	m := tabDraft(t, "Review", root, mod.Component{Kind: "metrics", Value: "dashboard:only-metrics"}, mod.Component{Kind: "navigate", Value: "workflow:zulu"})
	want := []mod.DestinationID{"dashboard:zulu", "workflow:zulu", "dashboard:alpha", "dashboard:only-metrics"}
	got := m.ReferencedMods()
	if !slices.Equal(got, want) {
		t.Fatalf("references = %v, want %v", got, want)
	}
	got[0] = "modified"
	if !slices.Equal(m.ReferencedMods(), want) {
		t.Fatal("result aliased the manifest")
	}
}

func TestReferencedModsExcludesInvalidTargets(t *testing.T) {
	m := mod.Manifest{SchemaVersion: 2, View: []mod.Component{
		{Kind: "metrics", Value: "workflow:no"},
		{Kind: "metrics", Value: "dashboard:private/path"},
		{Kind: "navigate", Value: "dashboard:"},
		{Kind: "navigate", Value: "workflow:../secret"},
		{Kind: "navigate", Value: "runs.menu"},
		{Kind: "text", Value: "dashboard:body"},
		{Kind: "navigate", Value: "workflow:valid"},
	}}
	if got := m.ReferencedMods(); !slices.Equal(got, []mod.DestinationID{"workflow:valid"}) {
		t.Fatalf("references = %v", got)
	}
	if got := (mod.Manifest{}).ReferencedMods(); len(got) != 0 {
		t.Fatalf("empty manifest yielded %v", got)
	}
}
