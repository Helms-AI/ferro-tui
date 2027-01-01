package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestModActivationReview(t *testing.T) {
	w, e := workflowLookupFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	if err := w.modCatalog().SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	w.beginModScan("", true)
	finishRevisionScan(t, w)
	w.menuAt("")
	if !w.mods.entries[0].ChatEnabled {
		t.Fatal("missing grant")
	}
	for _, request := range []string{"Disable Mod Weekly Review", "Enable Mod brief"} {
		enable := strings.HasPrefix(request, "Enable")
		w.draft.set(request)
		keyboard(w, tcell.KeyEnter)
		if !w.localDashboardRequest(request) || w.confirm == nil || !strings.Contains(w.question, "Chat access") || !strings.Contains(w.question, "Weekly Review") || strings.Contains(w.question, "private instructions") || w.mods.entries[0].Disabled != enable {
			t.Fatal("missing local review", w.notice, w.question)
		}
		typeText(w, "n")
		if w.draft.text() != request || w.mods.entries[0].Disabled != enable || w.mods.events != nil {
			t.Fatal("cancel changed registration")
		}
		keyboard(w, tcell.KeyEnter)
		typeText(w, "y")
		finishRevisionScan(t, w)
		w.menuAt("")
		if w.mods.entries[0].Disabled == enable || w.mods.entries[0].ChatEnabled || w.draft.text() != "" || w.attachment != "private notes" || len(w.history) != 0 || w.busy != "" || len(w.runs.latest) != 0 {
			t.Fatal("failed reviewed toggle", w.notice)
		}
		w.draft.set(request)
		w.submit()
		if w.confirm != nil || w.draft.text() != request || !strings.Contains(w.notice, "already") {
			t.Fatal("expected already in state", w.notice)
		}
	}
}

func TestModActivationStale(t *testing.T) {
	w, e := workflowLookupFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Disable Mod Weekly Review"
	w.draft.set(request)
	w.submit()
	if w.confirm == nil {
		t.Fatal("missing approval")
	}
	if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
		t.Fatal(err)
	}
	typeText(w, "y")
	current, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil || len(current) != 1 || current[0].Disabled || w.mods.events != nil || w.draft.text() != request || w.notice == "" {
		t.Fatal("stale decision applied", err, w.notice)
	}
}
