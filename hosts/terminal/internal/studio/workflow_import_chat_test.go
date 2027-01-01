package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestImportWorkflowToLocalPreview(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.dir = t.TempDir()
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private attachment"
	const request = "Import workflow template from team file.json"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	if w.input == nil || w.query.text() != "team file.json" || !w.localDashboardRequest(request) || w.notice != "" {
		t.Fatal("missing local review", w.menu, w.notice)
	}
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if text := screenText(s); !strings.Contains(text, "Path") || !strings.Contains(text, "Enter Open") {
		t.Fatal(text)
	}
	keyboard(w, tcell.KeyEscape)
	if w.draft.text() != request || w.menu != "" {
		t.Fatal("cancel lost request")
	}
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	if w.input == nil || w.query.text() != "team file.json" || w.notice == "" || strings.Contains(w.notice, "team file") {
		t.Fatal("missing private retry", w.notice)
	}
	const example = `{"pack_version":1,"form_schema":1,"template":{"title":"Regression review","fields":[{"id":"branch","kind":"text","label":"Branch"}],"template":"Inspect {branch} for regressions","button":"Review"}}`
	if err := os.WriteFile(filepath.Join(w.dir, "team file.json"), []byte(example), 0600); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || !b.focus || b.preview.entry.Title != "Regression review" || b.history.Revision() != 1 || b.request.Prompt != "" || w.attachment != "private attachment" || w.draft.text() != "" || len(w.mods.entries) != 0 || len(w.history) != 0 || w.confirm != nil {
		t.Fatal("expected independent preview", w.menu, w.notice)
	}
	typeText(w, "feature/orders")
	keyboard(w, tcell.KeyTab)
	typeText(w, "Name this workflow Weekly review")
	keyboard(w, tcell.KeyEnter)
	if b.preview.entry.Title != "Weekly review" || b.preview.textField().text() != "feature/orders" {
		t.Fatal("missing editable workflow", w.notice)
	}
}

func TestImportWorkflowBusy(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Import workflow template")
	keyboard(w, tcell.KeyEnter)
	if w.input == nil {
		t.Fatal("missing file field")
	}
	w.draft.set("different draft")
	w.busy = "pending"
	keyboard(w, tcell.KeyEnter)
	if w.menu != "" || w.draft.text() != "different draft" || !strings.Contains(w.notice, "pending requests") {
		t.Fatal("pending request not preserved", w.menu, w.notice)
	}
}
