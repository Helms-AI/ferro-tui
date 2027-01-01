package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestContributionGuideFromChat(t *testing.T) {
	const request = "Show Mod contributions"
	for _, filter := range []string{"shortcut", "menu"} {
		t.Run(filter, func(t *testing.T) {
			w, saved := offlineRevisionFixture(t, "chat")
			w.draft.set(request)
			w.attachment = "private notes"
			checkLocal := func() {
				t.Helper()
				if w.attachment != "private notes" || len(w.history) != 0 || len(w.chat.queue) != 0 || w.confirm != nil || w.input != nil || w.busy != "" || len(w.runs.latest) != 0 || w.mods.builder.history.Revision() != 0 || !saved.Current() {
					t.Fatal("guide changed saved state or dispatched work", w.menu, w.notice)
				}
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Mod contributions" || !w.localDashboardRequest(request) || len(w.options()) < 2 {
				t.Fatal("expected a searchable local contribution guide", w.menu, w.notice)
			}
			checkLocal()
			typeText(w, filter)
			if rows := w.options(); len(rows) == 0 || !strings.Contains(strings.ToLower(rows[0].label+" "+rows[0].detail), filter) {
				t.Fatal("missing filtered contribution", filter)
			}
			keyboard(w, tcell.KeyEnter)
			staged := w.draft.text()
			if w.menu != "" || !w.localDashboardRequest(staged) {
				t.Fatal("expected editable local guide request", w.menu, staged)
			}
			if filter == "shortcut" && staged != "Show Mod shortcuts" {
				t.Fatal("unexpected shortcut request", staged)
			}
			if target, ok := strings.CutPrefix(staged, "Show Mods in "); filter == "menu" && (!ok || !slices.Contains(menuNames, target)) {
				t.Fatal("unexpected menu request", staged)
			}
			checkLocal()
		})
	}
}
