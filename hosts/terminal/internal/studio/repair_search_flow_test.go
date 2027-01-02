package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestDraftRepairSearchFlow(t *testing.T) {
	w, _, ref := draftRepairFixture(t, true)
	t.Cleanup(w.mods.builder.stop)
	other := w.modNamed(ref.id).Manifest
	other.ID = "weekly-ops"
	if err := w.modCatalog().Create(t.TempDir(), other); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	screen := composerScreen(t, 40, 14)
	draw := func() string { w.paint(screen); return screenText(screen) }
	typeText(w, "Fix broken links")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	initial := draw()
	if !strings.Contains(initial, "Choose replacement") || strings.Count(initial, ref.name) != 2 || !strings.Contains(initial, ref.id) || !strings.Contains(initial, other.ID) {
		t.Fatal("expected two identically named workflows with distinct IDs", initial)
	}
	// Select whichever ID is second to catch a stale unfiltered index.
	id := other.ID
	if strings.Index(initial, id) < strings.Index(initial, ref.id) {
		id = ref.id
	}
	b := &w.mods.builder
	typeText(w, "no-such-target")
	if text := draw(); strings.Contains(text, ref.name) || strings.Contains(text, "Enter Choose") {
		t.Error("no-match query left selectable rows", text)
	}
	keyboard(w, tcell.KeyEnter)
	if text := draw(); !strings.Contains(text, "Choose replacement") || b.history.Revision() != 1 || b.preview.entry.View[1].Value != "workflow:lost" {
		t.Fatal("Enter without a match must not apply a repair", text)
	}
	keyboard(w, tcell.KeyCtrlU)
	if text := draw(); strings.Count(text, ref.name) != 2 || strings.Contains(text, "no-such-target") {
		t.Fatal("Ctrl+U did not restore both workflows", text)
	}
	typeText(w, id)
	if text := draw(); strings.Count(text, ref.name) != 1 || !strings.Contains(text, id) {
		t.Fatal("ID did not isolate a single workflow", text)
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != builderMenu || b.history.Revision() != 2 || b.preview.entry.View[1].Value != "workflow:"+id || b.repairs != nil || w.draft.text() != "private draft" || w.attachment != "private notes" || w.busy != "" || b.request.Prompt != "" || !w.modNamed("desk").Current() {
		t.Fatal("expected a local draft-only repair using the selected ID", w.notice)
	}
}
