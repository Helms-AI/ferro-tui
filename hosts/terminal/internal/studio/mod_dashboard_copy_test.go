package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardCopyOfflineReview(t *testing.T) {
	w, e := offlineRevisionFixture(t, "tools")
	if err := w.modCatalog().SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 1 || !entries[0].ChatEnabled {
		t.Fatal("missing source permission", err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	w.prefs.ModDirectory = t.TempDir()
	w.draft.set("pending chat")
	if !w.copyDashboard(entries[0], "Build Tracker") {
		t.Fatal("copy failed", w.notice)
	}
	b := &w.mods.builder
	m, ok := b.history.Current()
	if !ok || !b.focus || b.original != nil || b.boundOrigin != nil || b.history.Revision() != 1 || m.Title != "Build Tracker" || m.ID != "preview" || m.Menu != "Mods" || len(m.View) != 1 || m.View[0].Action != "build" || b.request.Prompt != "" || b.replies != nil || b.preview.entry.ChatEnabled {
		t.Fatal("expected independent local preview")
	}
	keyboard(w, tcell.KeyTab)
	typeText(w, "Add run.test")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlS)
	dest := filepath.Join(w.prefs.ModDirectory, "build-tracker", "mod.json")
	if _, err := os.Stat(dest); !os.IsNotExist(err) || w.menu != wizardMenu || len(w.mods.entries) != 1 || w.mods.wizard.name != "Build Tracker" || w.mods.wizard.menu != "Mods" {
		t.Fatal("expected review before registration", w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != builderMenu || b.history.Revision() != 2 {
		t.Fatal("lost draft on cancel")
	}
	keyboard(w, tcell.KeyCtrlS)
	keyboard(w, tcell.KeyEnter)
	finishRevisionScan(t, w)
	original, copyEntry := w.modNamed(e.ID), w.modNamed("build-tracker")
	if original == nil || !original.ChatEnabled || original.Digest != e.Digest || string(mustRead(t, e.Path)) != e.Source || len(original.View) != 1 {
		t.Fatal("source changed")
	}
	if copyEntry == nil || copyEntry.Path == e.Path || copyEntry.ChatEnabled || copyEntry.CanRestore || copyEntry.Name != "Build Tracker" || len(copyEntry.View) != 2 || copyEntry.View[1].Binding != "run.test" || w.draft.text() != "pending chat" || len(w.runs.latest) != 0 || w.confirm != nil || w.busy != "" {
		t.Fatal("expected separate private dashboard and preserved chat", w.notice)
	}
}

func TestDashboardCopyInvalidDestination(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	w.mods.entries = append(w.mods.entries, mod.Entry{Manifest: mod.Manifest{ID: "my-report", Name: "Team reports"}, Disabled: true}, mod.Entry{Manifest: mod.Manifest{ID: "daily_tasks", Name: "Morning tasks"}})
	for _, name := range []string{"", "!!!", " bad", "bad ", "bad\nname", "bad\u202ename", "../outside", "bad\\name", strings.Repeat("a", 65), "Quality!", "My report", "TEAM REPORTS", "daily_tasks"} {
		w.notice = ""
		if w.copyDashboard(e, name) || w.notice == "" || w.mods.builder.history.Revision() != 0 {
			t.Fatalf("unprotected destination %q", name)
		}
	}
}

func TestDashboardCopyGuards(t *testing.T) {
	for _, scenario := range []string{"form", "unsupported", "disabled", "stale", "absent", "ambiguous", "busy", "other draft"} {
		t.Run(scenario, func(t *testing.T) {
			w, e := offlineRevisionFixture(t, "chat")
			switch scenario {
			case "form":
				w, e = withMod(t, previewExample(), nil)
			case "unsupported":
				w.agents = []agent.Provider{{ID: "codex"}}
				w.prefs.Agent = "codex"
			case "disabled":
				e.Disabled = true
			case "stale":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			case "absent":
				w.mods.entries = nil
			case "ambiguous":
				other := e
				other.Path = "different"
				w.mods.entries = append(w.mods.entries, other)
			case "busy":
				w.busy = "working"
			case "other draft":
				w.mods.builder.instruction.set("pending edit")
			}
			w.draft.set("pending chat")
			before := w.mods.builder.instruction.text()
			w.notice = ""
			if w.copyDashboard(e, "New Dashboard") || w.notice == "" || w.mods.builder.history.Revision() != 0 || w.mods.builder.instruction.text() != before || w.draft.text() != "pending chat" {
				t.Fatal("guard failed", w.notice)
			}
		})
	}
}
