package studio

import (
	"regexp"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestContractGuideFromChat(t *testing.T) {
	w, saved := offlineRevisionFixture(t, "chat")
	const request = "Show Mod contracts"
	const staged = "Show project boards"
	w.draft.set(request)
	w.attachment = "private notes"
	checkLocal := func() {
		t.Helper()
		if w.attachment != "private notes" || w.confirm != nil || w.input != nil || len(w.history) != 0 || w.busy != "" || len(w.runs.latest) != 0 || w.mods.builder.history.Revision() != 0 || !saved.Current() {
			t.Fatal("guide changed Chat or saved state, or dispatched work", w.menu, w.notice)
		}
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Mod contracts" || !w.localDashboardRequest(request) || len(w.options()) != 6 {
		t.Fatal("expected six local Mod contracts", w.menu, w.notice)
	}
	version := regexp.MustCompile(`(?i)\b(?:schema|version|v) *[12]\b`)
	for _, row := range w.options() {
		if !version.MatchString(row.label + " " + row.detail) {
			t.Errorf("contract row has no version: %q %q", row.label, row.detail)
		}
	}
	typeText(w, "tasks")
	if len(w.options()) != 1 {
		t.Fatal("expected only the task contract")
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.draft.text() != request {
		t.Fatal("cancel lost the original request", w.menu, w.draft.text())
	}
	checkLocal()
	keyboard(w, tcell.KeyEnter)
	typeText(w, "tasks")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "" || w.draft.text() != staged || !w.localDashboardRequest(staged) {
		t.Fatal("expected a staged local board request", w.menu, w.draft.text())
	}
	checkLocal()
	keyboard(w, tcell.KeyEnter)
	if w.menu != projectBoardsMenu {
		t.Fatal("staged request did not open the board picker", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.draft.text() != staged {
		t.Fatal("lost staged draft after closing the board picker")
	}
	checkLocal()
}
