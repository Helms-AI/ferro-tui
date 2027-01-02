package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestCustomWorkflowInStatusFromChat(t *testing.T) {
	w, _ := paneChatFixture(t)
	w.prefs.ModDirectory = t.TempDir()
	if err := w.prefs.save(w.config); err != nil {
		t.Fatal(err)
	}
	const request = "Build a workflow called Release check with fields Branch and Owner in Status"
	const id = "release-check"
	checkUnbound := func() {
		t.Helper()
		assertPaneChatLocal(t, w)
		prefs, err := loadSettings(w.config)
		if err != nil || prefs.Panes["status"].active() || w.prefs.Panes["status"].active() {
			t.Fatal("Status changed before explicit confirmation", err)
		}
	}
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	form := b.preview.entry
	if !w.localDashboardRequest(request) || w.menu != builderMenu || form.Title != "Release check" || len(form.Fields) != 2 || form.Fields[0].Label != "Branch" || form.Fields[1].Label != "Owner" || len(form.Commands) != 1 || form.Commands[0].Action != "render" {
		t.Fatal("expected a local two-field workflow with Status as its destination", w.menu, form.Fields, w.notice)
	}
	checkUnbound()
	keyboard(w, tcell.KeyCtrlS)
	s := composerScreen(t, 100, 30)
	w.paint(s)
	if w.menu != wizardMenu || !strings.Contains(screenText(s), "Review Status binding after save") || w.modNamed(id) != nil {
		t.Fatal("missing separate save review", w.menu, w.notice)
	}
	checkUnbound()
	keyboard(w, tcell.KeyEnter)
	finishRevisionScan(t, w)
	saved := w.modNamed(id)
	if rows := w.options(); saved == nil || !saved.Current() || saved.ChatEnabled || w.menu != "Bind Status" || w.choice <= 0 || w.choice >= len(rows) || rows[w.choice].label != saved.Name {
		t.Fatal("expected saved workflow selected for binding review", w.menu, w.notice)
	}
	checkUnbound()
	keyboard(w, tcell.KeyEnter)
	prefs, err := loadSettings(w.config)
	want := paneBinding{Form: id, Path: saved.Path}
	if err != nil || prefs.Panes["status"] != want || w.prefs.Panes["status"] != want {
		t.Fatal("confirmed binding not persisted", err, w.notice)
	}
	w.menuAt("")
	w.layout, w.focus = node{Pane: "status"}, 0
	w.paint(s)
	typeText(w, "release-candidate")
	keyboard(w, tcell.KeyDown)
	typeText(w, "Morgan")
	keyboard(w, tcell.KeyEnter)
	w.paint(s)
	f := w.paintedStatusForm(w.active(), saved)
	if f == nil || !strings.Contains(f.result, "Release check") || !strings.Contains(f.result, "release-candidate") || !strings.Contains(f.result, "Morgan") {
		t.Fatal("expected a locally rendered brief", screenText(s))
	}
	assertPaneChatLocal(t, w)
	if !saved.Current() || w.parallel.busy() || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
		t.Fatal("render changed saved workflow or dispatched work")
	}
}
