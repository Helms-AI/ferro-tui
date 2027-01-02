package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestStarterPickerSaved(t *testing.T) {
	const request = "Create a workflow called Daily from a template"
	for _, mode := range []string{"fresh", "changed source"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.TextWorkflow("Weekly Review", []string{"Owner", "Review notes"})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name, m.Menu = "weekly", "Weekly Review", "Tools"
			m.Fields[0].Default = "private default"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			source := w.mods.forms[e.ID]
			source.fields["owner"].set("private answer")
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.attachment = "private notes"
			w.draft.set(request)
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Workflow templates" || !w.localDashboardRequest(request) {
				t.Fatal("expected local workflow template picker", w.menu, w.notice)
			}
			rows := w.options()
			for _, starter := range mod.WorkflowStarters().Starters {
				found := false
				for _, row := range rows {
					if strings.Contains(row.label, starter.Title) {
						found = true
						break
					}
				}
				if !found {
					t.Fatal("missing bundled workflow", starter.Title)
				}
			}
			typeText(w, "Weekly Review")
			if filtered := w.options(); len(filtered) != 1 || !strings.Contains(filtered[0].label, e.Name) {
				t.Fatal("expected only the saved workflow", w.menu, w.notice)
			}
			expected := e.Source
			if mode == "changed source" {
				expected += " "
				if err := os.WriteFile(e.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			}
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if mode == "changed source" {
				if w.menu == builderMenu || b.history.Revision() != 0 || w.notice == "" || w.draft.text() != request {
					t.Fatal("stale selection created a fallback or lost draft", w.menu, w.notice)
				}
			} else {
				want, err := e.FormTemplate("Daily")
				got, ok := b.history.Current()
				if err != nil || !ok || w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 || !reflect.DeepEqual(got, want) || b.preview.form == nil || b.preview.form.values()["owner"] != "" {
					t.Fatal("expected an independent Daily preview with no saved or live answers", w.menu, w.notice, err)
				}
				b.preview.form.fields["owner"].set("new owner")
			}
			if string(mustRead(t, e.Path)) != expected || source.fields["owner"].text() != "private answer" || len(w.mods.entries) != 1 || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || w.parallel.busy() || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
				t.Fatal("template selection changed source or dispatched work", w.notice)
			}
		})
	}
}
