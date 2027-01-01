package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestAgentAppendChecklistChoice(t *testing.T) {
	original := mod.TaskSnapshot{Title: "Review API", Status: "In progress"}
	m, err := mod.ProjectBoardWithTasks("Sprint", []mod.TaskSnapshot{original})
	if err != nil {
		t.Fatal(err)
	}
	m.Name, m.ID = "Checkout team", "release"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.parallel.stop)
	m.Name, m.ID = "Other team", "other"
	if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	w.layout, w.focus = node{Pane: "agent", Agent: "codex"}, 0
	w.draft.set("private Chat draft")
	w.attachment, w.attachmentName = "private attachment", "private.ferro"
	w.history = []turn{{who: "You", body: "private main prompt"}, {who: "Codex", body: "- [ ] private Chat task"}}
	w.parallel.session("codex").history = []turn{{who: "You", body: "private agent question"}, {who: "Codex", body: "- [x] Write tests\n- [ ] Confirm fix", report: &requestReport{side: true, state: requestComplete}}}
	keyboard(w, tcell.KeyCtrlP)
	const command = "Add checklist to board"
	typeText(w, command)
	if rows := w.options(); len(rows) != 1 || rows[0].label != command {
		t.Fatal("missing focused agent checklist append action", w.menu, len(rows))
	}
	keyboard(w, tcell.KeyEnter)
	if len(w.options()) != 2 {
		t.Fatal("expected choice of saved boards", w.menu, w.notice)
	}
	typeText(w, "Checkout")
	if rows := w.options(); len(rows) != 1 || !strings.Contains(rows[0].label, "Checkout team") {
		t.Fatal("could not filter by saved name", w.menu)
	}
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.original == nil || b.original.Path != e.Path || !e.Current() || w.confirm != nil || b.request.Prompt != "" || w.parallel.busy() {
		t.Fatal("expected local revision preview", w.menu, w.notice)
	}
	want := []mod.TaskSnapshot{original, {Title: "Write tests", Status: "Done"}, {Title: "Confirm fix", Status: "To do"}}
	for i := 0; i < 2; i++ {
		if i == 1 {
			keyboard(w, tcell.KeyCtrlZ)
			want = want[:1]
		}
		got, err := b.preview.entry.Manifest.DashboardTasks()
		if err != nil || !slices.Equal(got, want) || !e.Current() {
			t.Fatal("unexpected tasks or saved board changed", i, err)
		}
		if w.draft.text() != "private Chat draft" || w.attachment != "private attachment" || w.attachmentName != "private.ferro" {
			t.Fatal("changed main Chat context")
		}
		for _, turn := range b.turns {
			if strings.Contains(turn.request+turn.result, "private") {
				t.Fatal("leaked private context into builder turns")
			}
		}
	}
}
