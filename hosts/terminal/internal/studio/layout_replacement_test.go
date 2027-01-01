package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestReplaceLayoutMod(t *testing.T) {
	w, e := workflowLookupFixture(t)
	state := &paneState{query: "private query"}
	leaf := &node{Pane: "mod", Mod: "missing", state: state}
	panel := &node{Pane: "panel", Title: "Review", Items: []item{{Label: "Note", Value: "missing"}}, state: state}
	layout := node{Split: "row", Ratio: 45, state: state, A: leaf, B: &node{Split: "column", Ratio: 55, state: state, A: leaf, B: panel}}
	got, count, err := w.replaceLayoutMod(layout, "missing", e.ID)
	if err != nil || count != 2 || got.A.Mod != e.ID || got.B.A.Mod != e.ID || got.B.B.Items[0].Value != "missing" || got.Ratio != 45 || got.B.Ratio != 55 {
		t.Fatal("did not replace both exact Mod references", count, err)
	}
	for _, n := range []*node{&got, got.A, got.B, got.B.A, got.B.B} {
		if n.state != nil {
			t.Fatal("copied private state")
		}
	}
	got.A.Mod = "edited"
	got.B.B.Items[0].Value = "edited"
	if got.B.A.Mod != e.ID || leaf.Mod != "missing" || leaf.state != state || panel.Items[0].Value != "missing" || w.draft.text() != "private draft" {
		t.Fatal("aliased or mutated layout or workspace")
	}
}

func TestReplaceLayoutModRejects(t *testing.T) {
	w, e := workflowLookupFixture(t)
	n := node{Pane: "mod", Mod: "old"}
	reject := func(label string, layout node, from, to string) {
		t.Helper()
		got, count, err := w.replaceLayoutMod(layout, from, to)
		if err == nil || strings.Contains(err.Error(), "private") || count != 0 || !reflect.DeepEqual(got, node{}) {
			t.Errorf("%s accepted or leaked partial result: %d %v", label, count, err)
		}
	}
	reject("same", n, "old", "old")
	reject("absent reference", n, "other", e.ID)
	reject("bad ID", node{Pane: "mod", Mod: "private.path"}, "private.path", e.ID)
	reject("bad replacement", n, "old", "private.path")
	reject("absent replacement", n, "old", "absent")
	reject("private panel", node{Split: "row", Ratio: 50, A: &n, B: &node{Pane: "panel", Title: "Custom", Items: []item{{Label: "Private", Action: "capture"}}}}, "old", e.ID)
	reject("broken structure", node{Split: "row", A: &n}, "old", e.ID)
	old := mod.Entry{Manifest: mod.Manifest{ID: "old"}, Path: "/private"}
	w.mods.entries = []mod.Entry{e, old}
	reject("healthy source", n, "old", e.ID)
	w.mods.entries = []mod.Entry{e, e}
	reject("ambiguous replacement", n, "old", e.ID)
	w.mods.entries = []mod.Entry{old}
	reject("unverified replacement", node{Pane: "mod", Mod: "missing"}, "missing", "old")
	w.mods.entries = []mod.Entry{e}
	w.agents = []agent.Provider{{ID: "codex"}}
	w.prefs.Agent = "codex"
	reject("incompatible replacement", n, "old", e.ID)
	w.prefs.Agent = "offline"
	if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
		t.Fatal(err)
	}
	reject("changed file", n, "old", e.ID)
}
