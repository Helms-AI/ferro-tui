package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestEditMyStatusForm(t *testing.T) {
	w, e := withMod(t, previewExample(), nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	other := modWizard{name: "Status report", menu: "Mods", kind: 2}.manifest()
	if err := w.modCatalog().Create(t.TempDir(), other); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 2 {
		t.Fatal("expected two saved forms", err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	w.layout = node{Split: "row", Ratio: 58, A: &node{Pane: "chat"}, B: &node{Pane: "status"}}
	w.prefs.Panes = map[string]paneBinding{"status": {Form: e.ID, Path: e.Path}}
	w.focus = 1
	screen := composerScreen(t, 120, 32)
	w.paint(screen)
	typeText(w, "private-answer")
	keyboard(w, tcell.KeyEnter)
	form := w.paintedStatusForm(w.layout.B, &e)
	if form == nil || !strings.Contains(form.result, "private-answer") {
		t.Fatal("missing private Status input")
	}
	result := form.result
	w.focus = 0
	w.attachment = "private context"
	typeText(w, "Edit my Status form")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.original == nil || b.original.ID != e.ID || b.original.Path != e.Path || b.original.Digest != e.Digest || w.draft.text() != "" {
		t.Fatal("expected revision of the bound form", w.menu, w.notice)
	}
	assertPaneChatLocal(t, w)
	if b.preview.form == nil || b.preview.form.fields["who"].text() != "" || b.preview.form.result != "" || b.request.Prompt != "" || b.replies != nil {
		t.Fatal("Status answer leaked or request dispatched")
	}
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyDown)
	w.paint(screen)
	if shown := screenText(screen); !strings.Contains(shown, "Original · "+e.Title) || strings.Contains(shown, "private-answer") {
		t.Error("expected the original form without the live Status answer")
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != builderMenu || b.focus || b.stage != builderChat {
		t.Fatal("expected Escape to return to the instruction")
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || b.original != nil || b.history.Revision() != 0 {
		t.Fatal("untouched form did not close directly", w.menu, b.stage)
	}
	w.paint(screen)
	if current := w.paintedStatusForm(w.layout.B, &e); w.menu != "" || current != form || current.fields["who"].text() != "private-answer" || current.result != result || !e.Current() {
		t.Fatal("cancel lost the original Status answer", w.menu, w.notice)
	}
	assertPaneChatLocal(t, w)
}

func TestEditMyStatusFormGuards(t *testing.T) {
	const request = "Edit my Status form"
	for _, mode := range []string{"unbound", "disabled", "missing", "wrong path", "stale"} {
		t.Run(mode, func(t *testing.T) {
			w, e := withMod(t, previewExample(), nil)
			t.Cleanup(w.mods.stop)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.attachment = "private context"
			w.prefs.Panes = map[string]paneBinding{"status": {Form: e.ID, Path: e.Path}}
			switch mode {
			case "unbound":
				delete(w.prefs.Panes, "status")
			case "disabled":
				w.prefs.Panes["status"] = paneBinding{Disabled: true}
			case "missing":
				w.mods.entries = nil
			case "wrong path":
				w.prefs.Panes["status"] = paneBinding{Form: e.ID, Path: e.Path + ".private"}
			case "stale":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			w.notice = ""
			typeText(w, request)
			keyboard(w, tcell.KeyEnter)
			assertPaneChatLocal(t, w)
			if !w.localDashboardRequest(request) || w.menu != "" || w.notice == "" || strings.Contains(w.notice, e.Path) || w.draft.text() != request || w.mods.builder.original != nil || w.mods.builder.replies != nil || w.mods.builder.request.Prompt != "" {
				t.Fatal("expected local correction without dispatch", w.menu, w.notice)
			}
		})
	}
}
