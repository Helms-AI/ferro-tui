package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestRestoreDashboardFromChat(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	w.draft.set("/mod edit quality")
	w.submit()
	typeText(w, "Add run.test")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlS)
	typeText(w, "y")
	finishRevisionScan(t, w)
	current := w.modNamed(e.ID)
	if current == nil || !current.CanRestore || len(current.View) != 2 {
		t.Fatal("missing history", w.notice)
	}
	w.menuAt("")
	w.draft.set("Restore dashboard Quality")
	w.submit()
	b := &w.mods.builder
	if w.menu != builderMenu || b.original == nil || b.history.Revision() != 2 || w.draft.text() != "" || len(b.preview.entry.View) != 1 || b.request.Prompt != "" {
		t.Fatal("no previous preview", w.menu, w.notice)
	}
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "Previous design") {
		t.Fatal(screenText(s))
	}
	keyboard(w, tcell.KeyCtrlZ)
	if len(b.preview.entry.View) != 2 {
		t.Fatal("undo lost current version")
	}
	keyboard(w, tcell.KeyCtrlY)
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil || !strings.Contains(w.question, "run.test") || string(mustRead(t, e.Path)) != current.Source {
		t.Fatal("review required before rollback")
	}
	typeText(w, "n")
	if string(mustRead(t, e.Path)) != current.Source {
		t.Fatal("cancel wrote file")
	}
	keyboard(w, tcell.KeyCtrlS)
	typeText(w, "y")
	finishRevisionScan(t, w)
	restored := w.modNamed(e.ID)
	if restored == nil || restored.Menu != e.Menu || len(restored.View) != 1 || restored.ChatEnabled || !restored.CanRestore || len(w.runs.latest) != 0 {
		t.Fatal("wrong result", w.notice)
	}
}

func TestPreviousDesignProtectsPendingDraft(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	w.mods.builder.instruction.set("unsent change")
	if w.previewPreviousDashboard(e) || w.notice != "Finish the current Mod draft first" || w.mods.builder.instruction.text() != "unsent change" {
		t.Fatal(w.notice)
	}
}
