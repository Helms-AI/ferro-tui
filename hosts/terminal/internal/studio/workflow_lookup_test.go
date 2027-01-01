package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func workflowLookupFixture(t *testing.T) (*workspace, mod.Entry) {
	t.Helper()
	m, err := mod.PromptWorkflow("private instructions")
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "brief", "Weekly Review"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.agents = nil
	w.prefs.Agent = "offline"
	w.draft.set("private draft")
	w.attachment = "private notes"
	return w, e
}

func TestVerifiedWorkflowSource(t *testing.T) {
	w, e := workflowLookupFixture(t)
	for _, name := range []string{e.ID, "weekly REVIEW"} {
		got, err := w.verifiedWorkflowSource(name)
		if err != nil || got != &w.mods.entries[0] || got.ChatEnabled {
			t.Fatal("offline form unavailable", err)
		}
	}
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	other := e
	other.Path, other.ID, other.Name = "other", "other", e.ID
	w.mods.entries = append(w.mods.entries, other)
	if got, err := w.verifiedWorkflowSource(e.ID); err != nil || got != &w.mods.entries[0] {
		t.Fatal("exact ID lost precedence with bound provider", err)
	}
	if w.draft.text() != "private draft" || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || string(mustRead(t, e.Path)) != e.Source {
		t.Fatal("lookup altered workspace or registration")
	}
}

func TestVerifiedWorkflowSourceGuards(t *testing.T) {
	for _, kind := range []string{"missing", "duplicate ID", "duplicate name", "duplicate path", "disabled", "broken", "cli", "stale", "unsupported", "dashboard", "action", "unregistered"} {
		t.Run(kind, func(t *testing.T) {
			w, e := workflowLookupFixture(t)
			name := e.Name
			other := e
			current := &w.mods.entries[0]
			switch kind {
			case "missing":
				name = "private unknown"
			case "duplicate ID":
				other.Name, other.Path = "other", "other"
				w.mods.entries = append(w.mods.entries, other)
			case "duplicate name":
				other.ID, other.Path, other.Name = "other", "other", strings.ToLower(e.Name)
				w.mods.entries = append(w.mods.entries, other)
			case "duplicate path":
				other.ID, other.Name = "other", "other"
				w.mods.entries = append(w.mods.entries, other)
			case "disabled":
				current.Disabled = true
			case "broken":
				current.Problem = "private"
			case "cli":
				current.CLI = true
			case "stale":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			case "unsupported":
				w.agents = []agent.Provider{{ID: "claude", Name: "Claude Code"}}
				w.prefs.Agent = "claude"
			case "dashboard":
				current.SchemaVersion = 2
			case "action":
				current.Commands = []mod.Command{{ID: "brief", Action: "build", Label: "Build"}}
			case "unregistered":
				if err := w.modCatalog().Unregister(e.Path); err != nil {
					t.Fatal(err)
				}
			}
			got, err := w.verifiedWorkflowSource(name)
			if got != nil || err == nil || strings.Contains(strings.ToLower(err.Error()), "private") || strings.Contains(err.Error(), e.Path) || len(err.Error()) > 96 {
				t.Fatal("unsafe or missing rejection", err)
			}
		})
	}
}
