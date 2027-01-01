package studio

import (
	"strings"
	"testing"
)

func TestMissingSavedEditStaysLocal(t *testing.T) {
	for _, text := range []string{
		"Edit my saved dashboard Private Plan",
		"Edit my saved dashboard: Missing",
		"Please revise my saved Mod Missing.",
		"REVISE my saved dashboard Unknown.",
		"Edit  my saved  Mod\tMissing",
		"Edit my saved dashboard Private\nDetails",
	} {
		t.Run(text, func(t *testing.T) {
			w := fixture(t)
			scriptedChat(t, w, "provider received the request", false)
			w.attachText("context", "private")
			w.draft.set(text)
			w.submit()
			if w.busy != "" {
				finishChat(t, w, false)
				t.Fatal("saved edit and attachment reached provider")
			}
			if w.draft.text() != text || w.attachment != "private" || !strings.Contains(w.notice, "F9") || w.menu != "" || w.mods.builder.original != nil || len(w.history) != 0 || w.busy != "" || w.confirm != nil {
				t.Fatalf("missing edit must stay local and editable, notice %q", w.notice)
			}
		})
	}
}

func TestSavedEditRequestIsReadOnly(t *testing.T) {
	w, e := copyIntentSource(t)
	other := e
	other.ID, other.Path = "second", "elsewhere"
	w.mods.entries = append(w.mods.entries, other)
	w.mods.index = modIndex{}
	w.draft.set("private draft")
	w.notice = "preserve"
	for _, text := range []string{
		"Edit my saved dashboard Unknown",
		"Revise my saved Mod Unregistered",
		"Change my saved panel.",
		"Change my saved dashboard pulse",
		"Change my saved Mod Project Pulse.",
		"Edit my saved panel Project Pulse",
	} {
		if !w.savedEditRequest(text) {
			t.Errorf("missed %q", text)
		}
	}
	for _, text := range []string{
		"Change my saved panel colors in the app source",
		"How can I edit my saved dashboard?",
		"Edit my saved model settings",
		"Revise my saved dashboards in README",
		"Edit my saved Modifications",
	} {
		if w.savedEditRequest(text) || w.savedEdit(text) {
			t.Errorf("hijacked %q", text)
		}
	}
	if w.mods.index.first != nil || w.notice != "preserve" || w.draft.text() != "private draft" || w.attachment != "private" || w.menu != "" || w.mods.builder.original != nil || len(w.history) != 0 || w.busy != "" {
		t.Fatal("classification changed workspace")
	}
}
