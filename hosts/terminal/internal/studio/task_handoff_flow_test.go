package studio

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestTaskHandoffFromChat(t *testing.T) {
	for _, mode := range []string{"preview", "stale"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{
				{Title: "Review API", Status: "In progress"},
				{Title: "Archived release", Status: "Done"},
				{Title: "Plan tests", Status: "To do"},
			})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "desk", "Desk"
			w, saved := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			t.Cleanup(w.parallel.stop)
			other, err := mod.ProjectBoardWithTasks("Other board", []mod.TaskSnapshot{{Title: "Private backlog", Status: "To do"}})
			if err != nil {
				t.Fatal(err)
			}
			other.ID, other.Name = "other", "Other board"
			if err := w.modCatalog().Create(t.TempDir(), other); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil || len(entries) != 2 {
				t.Fatal("expected two saved boards", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			w.agents = nil
			w.prefs.Agent = "offline"
			var calls atomic.Int32
			w.parallel.stream = func(context.Context, agent.Request, func(string)) error { calls.Add(1); return nil }
			keyboard(w, tcell.KeyF2)
			const request = "Create a handoff from open tasks on Desk"
			w.history = []turn{{who: "You", body: "private prompt"}, {who: "Codex", body: "private reply"}}
			w.attachment = "private notes"
			w.draft.set(request)
			expected := saved.Source
			if mode == "stale" {
				expected += " "
				if err := os.WriteFile(saved.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			}
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if calls.Load() != 0 || w.busy != "" || w.confirm != nil || b.replies != nil || b.request.Prompt != "" || len(w.runs.latest) != 0 || len(w.history) != 2 || w.attachment != "private notes" {
				t.Fatal("handoff contacted a provider or changed Chat", w.menu, w.notice)
			}
			after, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil || len(after) != 2 || len(w.mods.entries) != 2 || w.modNamed("task-handoff") != nil {
				t.Fatal("handoff registered before review", err)
			}
			if data, err := os.ReadFile(saved.Path); err != nil || string(data) != expected {
				t.Fatal("handoff changed source board", err)
			}
			if mode == "stale" {
				if w.menu != "" || b.history.Revision() != 0 || w.draft.text() != request || w.notice == "" || !w.localDashboardRequest(request) {
					t.Fatal("expected local stale board rejection with draft preserved", w.menu, w.notice)
				}
				return
			}
			if w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 || !w.localDashboardRequest(request) {
				t.Fatal("expected independent local workflow preview", w.menu, w.notice)
			}
			form := b.preview.entry
			if form.Title != "Task handoff" || form.SchemaVersion != 1 || len(form.Commands) != 1 || form.Commands[0].Action != "render" || len(form.Fields) != 3 {
				t.Fatal("expected a three-field render-only Task handoff")
			}
			values := make(map[string]string)
			for _, field := range form.Fields {
				values[field.ID] = "entered " + field.Label
			}
			result, err := form.PreviewTemplate(values)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"Review API", "In progress", "Plan tests", "To do", "entered Owner", "entered Next step", "entered Risks"} {
				if !strings.Contains(result.Template, want) {
					t.Errorf("missing %q in handoff", want)
				}
			}
			raw, err := json.Marshal(form.Manifest)
			if err != nil {
				t.Fatal(err)
			}
			for _, excluded := range []string{"Archived release", "Other board", "Private backlog", "private prompt", "private reply", w.attachment, saved.Path, request} {
				if strings.Contains(string(raw), excluded) {
					t.Errorf("unexpected handoff content %q", excluded)
				}
			}
		})
	}
}
