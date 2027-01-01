package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestCreateDependencyFlow(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "dashboard:overview"}, {Kind: "navigate", Value: "workflow:release-gate"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, saved := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.prefs.ModDirectory = t.TempDir()
	w.prefs.Agent = "offline"
	w.agents = nil
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Show dependencies for dashboard Desk"
	w.draft.set(request)
	w.attachment = "private notes"
	keyboard(w, tcell.KeyEnter)
	typeText(w, "release-gate")
	b := &w.mods.builder
	checkLocal := func() {
		t.Helper()
		if !saved.Current() || w.draft.text() != request || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
			t.Fatal("unexpected dashboard edit, Chat change or dispatch", w.notice)
		}
		if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 1 {
			t.Fatal("unexpected write or registration", err)
		}
	}
	choose := func() {
		t.Helper()
		if rows := w.options(); w.menu != dependenciesMenu || w.query.text() != "release-gate" || w.choice != 0 || len(rows) != 1 || !strings.Contains(rows[0].label, "release-gate") || rows[0].detail != "Missing" {
			t.Fatal("expected filtered missing workflow", w.menu, w.query.text(), w.notice)
		}
		keyboard(w, tcell.KeyCtrlN)
		if w.menu != starterMenu || w.query.text() != "" || b.history.Revision() != 0 {
			t.Fatal("expected workflow templates", w.menu, w.notice)
		}
		typeText(w, "Mission planning")
		if rows := w.options(); len(rows) != 1 || rows[0].label != "Mission planning" || rows[0].detail != "Built-in" {
			t.Fatal("expected built-in Mission planning starter")
		}
		checkLocal()
	}
	choose()
	keyboard(w, tcell.KeyEscape)
	choose()
	keyboard(w, tcell.KeyEnter)
	preview := b.preview.entry
	if w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 || preview.SchemaVersion != 1 || len(preview.Fields) != 4 || preview.Fields[0].ID != "objective" || len(preview.Commands) != 1 || preview.Commands[0].Action != "render" {
		t.Fatal("expected independent local mission workflow", w.menu, w.notice)
	}
	checkLocal()
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != wizardMenu || w.mods.wizard.step != 5 || w.mods.wizard.manifest().ID != "release-gate" {
		t.Fatal("expected save review for exact missing workflow ID", w.menu, w.notice)
	}
	checkLocal()
}
