package studio

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestModIndexPriority(t *testing.T) {
	w := fixture(t)
	entry := mod.Manifest{ID: "sample", Name: "Sample", Menu: "Team"}
	w.mods.entries = []mod.Entry{
		{Manifest: entry, Disabled: true, Path: "disabled"},
		{Manifest: entry, Problem: "unavailable", Path: "broken"},
		{Manifest: entry, Path: "active"},
		{Manifest: entry, Path: "second"},
		{Path: "bad"},
	}
	if w.modNamed("") != nil || w.modNamed("missing") != nil || w.modNamed("SAMPLE") != nil || w.modNamed("sample") != &w.mods.entries[2] {
		t.Fatal("wrong active Mod")
	}
	w.mods.entries[2].Disabled = true
	if w.modNamed("sample") != &w.mods.entries[3] {
		t.Fatal("active duplicate not selected")
	}
	w.mods.entries[3].Problem = "gone"
	if w.modNamed("sample") != &w.mods.entries[0] {
		t.Fatal("must fall back to the first unavailable entry")
	}
	w.mods.entries[0].Disabled = false
	if w.modNamed("sample") != &w.mods.entries[0] {
		t.Fatal("enabled Mod not selected")
	}
}

func TestModIndexReplacement(t *testing.T) {
	w := fixture(t)
	before := mod.Entry{Manifest: mod.Manifest{ID: "before", Menu: "Old", Commands: []mod.Command{{ID: "go"}}}, Path: "same"}
	after := mod.Entry{Manifest: mod.Manifest{ID: "after", Menu: "New", Commands: []mod.Command{{ID: "go"}}}, Path: "same"}
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{before}})
	if w.modNamed("before") == nil {
		t.Fatal("missing initial entry")
	}
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{after}})
	if w.modNamed("before") != nil || w.modNamed("after") != &w.mods.entries[0] || !slices.Equal(w.modGroups(), []string{"New"}) {
		t.Fatal("same-length rescan retained previous ID or groups")
	}
	w.mods.entries = []mod.Entry{before}
	if w.modNamed("before") != &w.mods.entries[0] || w.modNamed("after") != nil {
		t.Fatal("new backing array used old index")
	}
	w.mods.entries = append(w.mods.entries, after)
	if w.modNamed("after") != &w.mods.entries[1] {
		t.Fatal("append did not invalidate index")
	}
	w.mods.entries = nil
	if w.modNamed("before") != nil || len(w.modGroups()) != 0 {
		t.Fatal("cleared entries retained")
	}
}

func TestModIndexGroups(t *testing.T) {
	w := fixture(t)
	var entries []mod.Entry
	for _, name := range []string{"Reviewers", "Tools", "Authoring", "Reviewers", "Hidden", "Paused"} {
		entries = append(entries, mod.Entry{Manifest: mod.Manifest{ID: name, Menu: name}, Path: name, Disabled: name == "Hidden"})
	}
	entries[5].Problem = "unavailable"
	w.mods.entries = entries
	if got := w.modGroups(); !slices.Equal(got, []string{"Authoring", "Reviewers"}) {
		t.Fatal(got)
	}
	w.mods.path = "Reviewers"
	if w.selectedMod() != &entries[0] {
		t.Fatal("duplicate path changed selection")
	}
	w.mods.entries = slices.Clone(entries)
	w.mods.entries[0].Menu = "Billing"
	if got := w.modGroups(); !slices.Equal(got, []string{"Authoring", "Billing", "Reviewers"}) || w.selectedMod() != &w.mods.entries[0] {
		t.Fatal("stale group or selection", got)
	}
}
