package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestChatChecklistPicker(t *testing.T) {
	m, err := mod.ProjectBoardWithTasks("Checkout", []mod.TaskSnapshot{{Title: "Review API", Status: "To do"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "checkout", "Checkout"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	keyboard(w, tcell.KeyF2)
	w.history = []turn{{who: "You", body: "plan"}, {who: "Codex", body: "- [ ] Deploy"}}
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "Add checklist to board")
	if len(w.options()) != 1 {
		t.Fatal("missing checklist destination picker")
	}
	keyboard(w, tcell.KeyEnter)
	typeText(w, "checkout")
	if len(w.options()) != 1 {
		t.Fatal(w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != builderMenu || !e.Current() || w.confirm != nil {
		t.Fatal(w.menu, w.notice)
	}
	tasks, err := w.mods.builder.preview.entry.Manifest.DashboardTasks()
	if err != nil || len(tasks) != 2 || tasks[1].Title != "Deploy" {
		t.Fatal(tasks, err)
	}
}

func TestNoChecklistPickerWithoutDashboard(t *testing.T) {
	w := comparison(t).workspace
	t.Cleanup(w.parallel.stop)
	w.mods.entries = []mod.Entry{{Manifest: mod.Manifest{ID: "form", SchemaVersion: 1}}}
	s := w.parallel.session(w.active().Agent)
	s.history = []turn{{who: "You", body: "Plan"}, {who: agentLabel(w.active().Agent), body: "- [ ] Test"}}
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "checklist")
	if rows := w.options(); len(rows) != 1 || rows[0].label != "Create board from checklist" {
		t.Fatal("unexpected checklist choices", len(rows))
	}
}
