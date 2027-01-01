package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestEarlierWorkflowDesign(t *testing.T) {
	for _, menu := range []bool{false, true} {
		w, e := workflowLookupFixture(t)
		w.layout, w.focus = node{Pane: "chat"}, 0
		for _, title := range []string{"Earlier", "Newest"} {
			source := strings.Replace(e.Source, e.Title, title, 1)
			if err := os.WriteFile(e.Path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil || len(entries) != 1 || entries[0].Title != title {
				t.Fatal("missing revision", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
		}
		const text = "Show history for workflow Weekly Review"
		if menu {
			keyboard(w, tcell.KeyF9)
			manageOption(t, w, "Manage Weekly Review")
			manageOption(t, w, "Design history")
		} else {
			w.draft.set(text)
			w.submit()
		}
		if w.menu != designHistoryMenu || len(w.options()) != 2 || !w.localDashboardRequest(text) {
			t.Fatal("missing private history", w.menu, w.notice)
		}
		keyboard(w, tcell.KeyDown)
		keyboard(w, tcell.KeyEnter)
		b := &w.mods.builder
		if w.menu != builderMenu || b.preview.entry.Title != e.Title || b.request.Prompt != "" || w.attachment != "private notes" || w.confirm != nil || len(w.history) != 0 {
			t.Fatal("failed preview", w.notice)
		}
		if menu && w.draft.text() != "private draft" {
			t.Fatal("lost draft")
		}
		keyboard(w, tcell.KeyCtrlZ)
		if b.preview.entry.Title != "Newest" {
			t.Fatal("missing current version")
		}
		keyboard(w, tcell.KeyCtrlY)
		keyboard(w, tcell.KeyCtrlS)
		if w.confirm == nil || !strings.Contains(w.question, e.Title) {
			t.Fatal("missing save review", w.notice)
		}
		typeText(w, "n")
		if !strings.Contains(string(mustRead(t, e.Path)), "Newest") {
			t.Fatal("cancelled review wrote changes")
		}
	}
}
