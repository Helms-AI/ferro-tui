package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestWorkflowComparisonControls(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Daily", menu: "Utilities"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.editSavedForm(e.ID)
	typeText(w, "Add a text field called Owner")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlS)
	typeText(w, "y")
	finishRevisionScan(t, w)
	w.menuAt("")
	w.draft.set("unsent thought")
	keyboard(w, tcell.KeyF9)
	manageOption(t, w, "Manage Daily")
	manageOption(t, w, "Compare previous")
	if w.menu != builderMenu || w.draft.text() != "unsent thought" || w.confirm != nil {
		t.Fatal("no independent preview", w.notice)
	}
	s := composerScreen(t, 40, 14)
	check := func(label, action string) {
		t.Helper()
		w.paint(s)
		text := screenText(s)
		if !strings.Contains(text, label+" · Daily") || !strings.Contains(text, action) {
			t.Fatal(text)
		}
	}
	check("Previous", "^Z Current")
	keyboard(w, tcell.KeyTab)
	check("Previous", "^Z Current")
	keyboard(w, tcell.KeyCtrlZ)
	check("Current", "^Y Previous")
	keyboard(w, tcell.KeyCtrlY)
	check("Previous", "^Z Current")
	keyboard(w, tcell.KeyTab)
	typeText(w, "Rename this form to Release report")
	keyboard(w, tcell.KeyEnter)
	w.paint(s)
	if strings.Contains(screenText(s), "^Z Current") || !strings.Contains(screenText(s), "Release report") {
		t.Fatal("comparison hint survived edit", screenText(s))
	}
}

func TestDashboardComparisonControls(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	w.draft.set("Edit dashboard Quality: Add Git operation")
	w.submit()
	keyboard(w, tcell.KeyCtrlS)
	typeText(w, "y")
	finishRevisionScan(t, w)
	w.menuAt("")
	w.draft.set("Preview previous dashboard " + e.Name)
	w.submit()
	s := composerScreen(t, 110, 26)
	w.paint(s)
	if !strings.Contains(screenText(s), "Previous · ") || !strings.Contains(screenText(s), "Ctrl+Z Current") {
		t.Fatal("no way to identify or compare previous version")
	}
	keyboard(w, tcell.KeyCtrlZ)
	w.paint(s)
	if !strings.Contains(screenText(s), "Current · ") || !strings.Contains(screenText(s), "Ctrl+Y Previous") {
		t.Fatal("no way to identify or compare current version")
	}
}
