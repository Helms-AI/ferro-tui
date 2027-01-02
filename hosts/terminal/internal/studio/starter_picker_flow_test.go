package studio

import (
	"context"
	"os"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestStarterPickerFlow(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Create a workflow called Weekly from a template"
	w.draft.set(request)
	w.attachment = "private notes"
	var calls atomic.Int32
	w.parallel.stream = func(context.Context, agent.Request, func(string)) error { calls.Add(1); return nil }
	b := &w.mods.builder
	checkLocal := func() {
		t.Helper()
		if calls.Load() != 0 || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
			t.Fatal("picker dispatched work or lost private context", w.notice)
		}
		if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 {
			t.Fatal("picker registered or wrote a Mod", err)
		}
	}
	selectMission := func() {
		t.Helper()
		keyboard(w, tcell.KeyEnter)
		if w.menu != "Workflow templates" || !w.localDashboardRequest(request) || len(w.options()) != len(mod.WorkflowStarters().Starters) || b.history.Revision() != 0 {
			t.Fatal("expected local template picker", w.menu, w.notice)
		}
		typeText(w, "Mission planning")
		if rows := w.options(); len(rows) != 1 || rows[0].label != "Mission planning" {
			t.Fatal("expected only the mission planning template", w.query.text())
		}
		checkLocal()
	}
	selectMission()
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.draft.text() != request || b.history.Revision() != 0 {
		t.Fatal("cancel lost the original request or created a draft")
	}
	checkLocal()
	selectMission()
	keyboard(w, tcell.KeyEnter)
	want, err := mod.StarterDraft("Mission planning", "Weekly")
	if err != nil {
		t.Fatal(err)
	}
	if w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 || w.draft.text() != "" || !reflect.DeepEqual(b.preview.entry.Manifest, want) {
		t.Fatal("expected an independent Weekly mission draft", w.menu, w.notice)
	}
	checkLocal()
}
