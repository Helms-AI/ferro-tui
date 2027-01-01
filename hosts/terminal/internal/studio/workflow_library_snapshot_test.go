package studio

import (
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestWorkflowSnapshotIdentity(t *testing.T) {
	w, e := workflowLookupFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.menuAt(workflowLibrary)
	w.mods.library = w.workflowSnapshot()
	other := e.Manifest
	other.ID = "second"
	if err := w.modCatalog().Create(t.TempDir(), other); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 2 {
		t.Fatal("expected same-name workflows", err)
	}
	if entries[0].ID == e.ID {
		entries[0], entries[1] = entries[1], entries[0]
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	rows := w.workflowOptions()
	if len(rows) != 1 || rows[0].label != e.Name || rows[0].detail != e.ID || len(w.workflowSnapshot()) != 2 {
		t.Fatal("selection changed after rescan")
	}
	rows[0].choose()
	if w.menu != "" || w.active().Mod != e.ID || w.attachment != "private notes" || w.busy != "" || len(w.history) != 0 || w.confirm != nil {
		t.Fatal("expected original workflow only", w.notice)
	}
}

func TestWorkflowSnapshotGuards(t *testing.T) {
	for _, kind := range []string{"duplicate path", "duplicate ID", "provider", "command", "dashboard", "disabled", "disk", "replacement", "digest", "reopened", "pending"} {
		t.Run(kind, func(t *testing.T) {
			w, e := workflowLookupFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.menuAt(workflowLibrary)
			w.mods.library = w.workflowSnapshot()
			rows := w.workflowOptions()
			if len(rows) != 1 {
				t.Fatal("missing original workflow")
			}
			want := 0
			switch kind {
			case "duplicate path", "duplicate ID":
				other := e
				if kind == "duplicate path" {
					other.ID = "second"
				} else {
					other.Path = "second"
				}
				w.mods.entries = append(w.mods.entries, other)
			case "provider":
				w.agents = []agent.Provider{{ID: "claude", Name: "Claude Code"}}
				w.prefs.Agent = "claude"
			case "command":
				w.mods.entries[0].Commands = []mod.Command{{ID: "run", Label: "Run", Action: "build"}}
			case "dashboard":
				w.mods.entries[0].SchemaVersion = 2
			case "disabled":
				w.mods.entries[0].Disabled = true
			case "disk":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
				want = 1 // No file access during snapshot.
			case "replacement", "digest":
				if kind == "replacement" {
					if err := w.modCatalog().Unregister(e.Path); err != nil {
						t.Fatal(err)
					}
					if err := w.modCatalog().Create(t.TempDir(), e.Manifest); err != nil {
						t.Fatal(err)
					}
				} else if err := w.modCatalog().Save(e.Path, e.Digest, e.Source+" "); err != nil {
					t.Fatal(err)
				}
				entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
				if err != nil || len(entries) != 1 || !entries[0].Current() {
					t.Fatal("expected live replacement", err)
				}
				w.mods.entries = entries
				want = 1
			case "reopened":
				w.menuAt(workflowLibrary)
				w.mods.library = w.workflowSnapshot()
				want = 1
			case "pending":
				w.chat.waiting = true
				want = 1
			}
			if len(w.workflowSnapshot()) != want {
				t.Fatal("incorrect workflow eligibility")
			}
			w.notice = ""
			rows[0].choose()
			if w.menu != workflowLibrary || w.active().Mod != "" || w.draft.text() != "private draft" || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || kind != "reopened" && w.notice == "" {
				t.Fatal("stale workflow opened or failed silently", w.notice)
			}
		})
	}
}
