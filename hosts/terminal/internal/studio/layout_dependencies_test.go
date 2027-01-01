package studio

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestLayoutWarnings(t *testing.T) {
	w := workspace{agents: []agent.Provider{{ID: "codex", Name: "Private agent", Path: "/private"}}, ready: map[string]bool{"check": true}}
	w.prefs.Agent = "codex"
	n := node{Split: "row", Ratio: 40, A: &node{Pane: "mod", Mod: "pulse"}, B: &node{Split: "column", Ratio: 50,
		A: &node{Pane: "agent", Agent: "claude"},
		B: &node{Pane: "panel", Title: "Private", Items: []item{{Label: "Private", Action: "test"}, {Label: "Private", Action: "check"}, {Label: "Again", Action: "test"}, {Label: "Private", Action: "build"}}}}}
	want := []string{"Mod pulse · missing", "Claude Code · not installed", "Run tests · unavailable", "Build project · unavailable"}
	for range 2 {
		if got := w.layoutWarnings(n); !slices.Equal(got, want) {
			t.Fatalf("warnings %q, want %q", got, want)
		}
	}
	w.mods.entries = []mod.Entry{{Manifest: mod.Manifest{ID: "pulse", Name: "Private"}, Path: "/private", Bindings: []mod.Binding{{Provider: "codex"}}}}
	w.agents = append(w.agents, agent.Provider{ID: "claude", Name: "Private"})
	w.ready["build"], w.ready["test"] = true, true
	if got := w.layoutWarnings(n); len(got) > 0 || n.B.A.state != nil || w.parallel.threads != nil {
		t.Fatal("ready layout or state changed", got)
	}
}

func TestLayoutWarningsMod(t *testing.T) {
	n := node{Split: "row", Ratio: 40, A: &node{Pane: "mod", Mod: "pulse"}, B: &node{Pane: "mod", Mod: "pulse"}}
	entry := mod.Entry{Manifest: mod.Manifest{ID: "pulse", Name: "Private"}, Path: "/private"}
	disabled, broken, otherID := entry, entry, entry
	disabled.Disabled = true
	broken.Problem = "private"
	otherID.ID = "other"
	for _, tc := range []struct {
		entries []mod.Entry
		want    string
	}{
		{[]mod.Entry{disabled}, "disabled"},
		{[]mod.Entry{broken}, "unavailable"},
		{[]mod.Entry{entry}, "incompatible with selected agent"},
		{[]mod.Entry{entry, disabled}, "ambiguous"},
		{[]mod.Entry{entry, otherID}, "ambiguous"},
	} {
		w := workspace{agents: []agent.Provider{{ID: "codex", Name: "Private agent"}}}
		w.prefs.Agent = "codex"
		w.mods.entries = tc.entries
		if got := w.layoutWarnings(n); !slices.Equal(got, []string{"Mod pulse · " + tc.want}) {
			t.Errorf("expected %s, got %q", tc.want, got)
		}
	}
	w := workspace{}
	w.mods.entries = []mod.Entry{entry}
	if got := w.layoutWarnings(n); len(got) != 0 {
		t.Fatal("offline Mod flagged", got)
	}
}

func TestLayoutWarningsBindings(t *testing.T) {
	n := node{Split: "column", Ratio: 55, A: &node{Pane: "tools"}, B: &node{Pane: "status"}}
	w := workspace{}
	w.prefs.Panes = map[string]paneBinding{"tools": {Disabled: true}, "status": {Form: "brief", Path: "/private"}}
	if got := w.layoutWarnings(n); !slices.Equal(got, []string{"Tools pane · disabled", "Status pane · binding unavailable"}) {
		t.Fatalf("bindings %q", got)
	}
	w.prefs.Panes["tools"] = paneBinding{Dashboard: "pulse", Path: "/private/dashboard"}
	w.mods.entries = []mod.Entry{
		{Manifest: mod.Manifest{ID: "pulse", SchemaVersion: 2, Title: "Private"}, Path: "/private/dashboard", Digest: "registered"},
		{Manifest: mod.Manifest{ID: "brief", SchemaVersion: 1, Name: "Private", Fields: []mod.Field{{ID: "notes"}}, Commands: []mod.Command{{Action: "render"}}}, Path: "/private", Digest: "registered"},
	}
	if got := w.layoutWarnings(n); len(got) != 0 {
		t.Fatal("valid local bindings unavailable", got)
	}
	w.prefs.Panes["tools"] = paneBinding{Dashboard: "pulse", Path: "/private/changed"}
	if got := w.layoutWarnings(n); !slices.Equal(got, []string{"Tools pane · binding unavailable"}) {
		t.Fatalf("stale dashboard %q", got)
	}
}

func TestLayoutWarningsHideInvalidReferences(t *testing.T) {
	w := workspace{}
	if got := w.layoutWarnings(node{Pane: "mod", Mod: "/private/path"}); !slices.Equal(got, []string{"Mod · invalid reference"}) {
		t.Errorf("invalid Mod reference leaked %q", got)
	}
}
