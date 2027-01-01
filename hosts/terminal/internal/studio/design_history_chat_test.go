package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestChooseDashboardHistory(t *testing.T) {
	for _, scenario := range []string{"review", "stale", "cancel", "menu", "empty"} {
		t.Run(scenario, func(t *testing.T) {
			w, e := offlineRevisionFixture(t, "chat")
			scan := func(title string) {
				t.Helper()
				if err := os.WriteFile(e.Path, []byte(strings.Replace(e.Source, "Build status", title, 1)), 0600); err != nil {
					t.Fatal(err)
				}
				entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
				if err != nil || len(entries) != 1 || entries[0].Title != title {
					t.Fatal("scan failed", err)
				}
				w.receiveMods(modEvent{done: true, entries: entries})
			}
			if scenario != "empty" {
				scan("Second")
				scan("Third")
			}
			const request = "Show history for dashboard Quality"
			w.attachment = "pending context"
			w.draft.set(request)
			if scenario == "menu" {
				keyboard(w, tcell.KeyF9)
				manageOption(t, w, "Manage Quality")
				manageOption(t, w, "Design history")
			} else {
				w.submit()
			}
			if !w.localDashboardRequest(request) || w.confirm != nil || w.busy != "" {
				t.Fatal("not a local picker", w.notice)
			}
			if scenario == "empty" {
				if w.menu != "" || w.notice == "" || w.draft.text() != request {
					t.Fatal("empty history lost request")
				}
				return
			}
			s := composerScreen(t, 40, 14)
			w.paint(s)
			if len(w.options()) != 2 || !strings.Contains(screenText(s), "Build status") || !strings.Contains(screenText(s), "Second") || !strings.Contains(screenText(s), "Enter Preview") {
				t.Fatal(screenText(s))
			}
			if scenario == "cancel" {
				keyboard(w, tcell.KeyEscape)
				if w.draft.text() != request || w.menu != "" {
					t.Fatal("lost input")
				}
				return
			}
			keyboard(w, tcell.KeyDown)
			if scenario == "stale" {
				scan("Fourth")
				scan("Third")
			}
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if scenario == "stale" {
				if w.menu == builderMenu || b.history.Revision() != 0 || w.notice == "" {
					t.Fatal("stale history rebound")
				}
				return
			}
			if w.menu != builderMenu || b.preview.entry.Title != "Build status" || w.attachment != "pending context" || b.request.Prompt != "" || len(w.runs.latest) > 0 {
				t.Fatal("wrong preview", w.notice)
			}
			if len(b.turns) != 1 || !strings.Contains(b.turns[0].request, "Compare design · 2 back") {
				t.Fatal("unclear history reference", b.turns)
			}
			if (scenario == "menu") != (w.draft.text() == request) {
				t.Fatal("incorrect request handling")
			}
			keyboard(w, tcell.KeyTab)
			w.paint(s)
			if !strings.Contains(screenText(s), "2 back · Build status") {
				t.Fatal(screenText(s))
			}
			keyboard(w, tcell.KeyCtrlZ)
			if b.preview.entry.Title != "Third" {
				t.Fatal("wrong current")
			}
			keyboard(w, tcell.KeyCtrlY)
			keyboard(w, tcell.KeyCtrlS)
			if w.confirm == nil || !strings.Contains(w.question, "Build status") {
				t.Fatal("missing review", w.notice)
			}
			typeText(w, "n")
			if !strings.Contains(string(mustRead(t, e.Path)), "Third") {
				t.Fatal("cancel wrote file")
			}
		})
	}
}
