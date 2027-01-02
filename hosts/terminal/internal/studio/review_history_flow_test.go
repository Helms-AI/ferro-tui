package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestReviewHistoryFlow(t *testing.T) {
	m, err := mod.TextWorkflow("Daily", []string{"Owner"})
	if err != nil {
		t.Fatal(err)
	}
	const earlier = "Which blockers remain?"
	const latest = "Who verifies the release?"
	m.ID, m.Name, m.ReviewQuestion = "daily", "Daily", earlier
	w, saved := revisionFixture(t, m)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.agents = nil
	w.prefs.Agent = "offline"
	w.attachment = "unsent confidential notes"
	updated := strings.Replace(saved.Source, earlier, latest, 1)
	if err := os.WriteFile(saved.Path, []byte(updated), 0600); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 1 || entries[0].ReviewQuestion != latest {
		t.Fatal("expected revised question", err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	w.mods.forms[saved.ID].fields["owner"].set("unsent confidential answer")
	const request = "Show history for workflow Daily"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	if !w.localDashboardRequest(request) || w.menu != designHistoryMenu || len(w.options()) != 1 {
		t.Fatal("missing question-only history", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	check := func(want string) {
		t.Helper()
		if w.menu != builderMenu || b.preview.entry.ReviewQuestion != want || b.preview.entry.Template != m.Template || b.preview.form.values()["owner"] != "" {
			t.Fatal("expected exact review question in independent preview", w.menu, w.notice)
		}
		if w.mods.forms[saved.ID].values()["owner"] != "unsent confidential answer" || w.attachment != "unsent confidential notes" || !entries[0].Current() || w.confirm != nil || w.busy != "" || w.parallel.busy() || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
			t.Fatal("unexpected dispatch, write or lost context", w.notice)
		}
	}
	check(earlier)
	keyboard(w, tcell.KeyCtrlZ)
	check(latest)
	keyboard(w, tcell.KeyCtrlY)
	check(earlier)
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil || !strings.Contains(w.question, `+   "review_question": "`+earlier+`"`) || !strings.Contains(w.question, `-   "review_question": "`+latest+`"`) || strings.Contains(w.question, "unsent confidential") || !entries[0].Current() {
		t.Fatal("expected save review for earlier question only", w.notice)
	}
	typeText(w, "n")
	check(earlier)
}
