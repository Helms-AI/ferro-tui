package studio

import (
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestStarterPickerGuards(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Create a workflow called Weekly from a template"
	for _, text := range []string{request + " and save", request + " | run", "Create a workflow called A/B from a template", "Build a workflow called Weekly from a template\nthen open"} {
		w.draft.set(text)
		if !w.localDashboardRequest(text) || !w.modChat(text) || w.menu != "" || w.draft.text() != text || w.notice == "" {
			t.Fatal("need a local correction", text, w.notice)
		}
	}
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Workflow templates" {
		t.Fatal("missing picker", w.menu)
	}
	rows := w.options()
	if len(rows) < 4 {
		t.Fatal("missing bundled templates")
	}
	w.draft.set("replacement")
	rows[0].choose()
	if w.menu == builderMenu || w.draft.text() != "replacement" {
		t.Fatal("overwrote a changed draft")
	}
}
