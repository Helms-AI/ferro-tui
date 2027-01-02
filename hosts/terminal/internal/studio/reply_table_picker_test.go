package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestReplyTablePicker(t *testing.T) {
	for _, mode := range []string{"preview", "draft", "reply", "cancel", "bad"} {
		t.Run(mode, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			const request = "Make the last table searchable"
			const answer = "| Service | Owner |\n| --- | --- |\n| private | API |\n\nSome surrounding prose\n\n| City | Region |\n| --- | --- |\n| Paris | West |"
			w.history = []turn{{who: "You", body: "private prompt"}, {who: "Claude Code", body: answer}}
			if mode == "bad" {
				w.history[1].body += " extra |"
			}
			w.draft.set(request)
			w.submit()
			if w.menu != "Reply tables" || len(w.options()) != 2 || w.draft.text() != request || w.confirm != nil {
				t.Fatal("missing picker", w.menu, w.notice)
			}
			screen := composerScreen(t, 40, 14)
			w.paint(screen)
			if strings.Contains(screenText(screen), "private") {
				t.Fatal("leaked rows")
			}
			typeText(w, "Region")
			if len(w.options()) != 1 {
				t.Fatal("header search")
			}
			if mode == "cancel" {
				keyboard(w, tcell.KeyEscape)
				if w.menu != "" || w.draft.text() != request {
					t.Fatal("lost draft")
				}
				return
			}
			if mode == "draft" {
				w.draft.set("replacement draft")
			}
			if mode == "reply" {
				w.history[1].body = "Replacement"
			}
			keyboard(w, tcell.KeyEnter)
			if mode != "preview" {
				if w.menu == builderMenu || w.notice == "" || w.draft.text() == "" || w.confirm != nil {
					t.Fatal("unsafe activation", w.menu, w.notice)
				}
				return
			}
			m := w.mods.builder.preview.entry.Manifest
			tables, err := m.DashboardTables()
			if err != nil || w.menu != builderMenu || len(tables) != 1 || tables[0].Rows[0][0] != "Paris" || w.draft.text() != "" || w.confirm != nil {
				t.Fatal(w.menu, w.notice, err)
			}
		})
	}
}
