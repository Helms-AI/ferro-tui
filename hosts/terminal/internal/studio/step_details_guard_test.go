package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestStepDetailsGuards(t *testing.T) {
	for _, mode := range []string{"changed source", "escape"} {
		t.Run(mode, func(t *testing.T) {
			source, err := mod.TextWorkflow("Weekly Review", []string{"Owner", "Next action"})
			if err != nil {
				t.Fatal(err)
			}
			source.ID, source.Name = "weekly", "Weekly Review"
			source.Fields[0].Default = "private default"
			source.Template = "sensitive template {owner}"
			w, e := withMod(t, source, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.draft.set("private draft")
			w.attachment = "private notes"
			base, err := mod.TextWorkflow("Release", []string{"Branch"})
			if err != nil || !w.previewFormTemplate(base) {
				t.Fatal("missing target preview", err, w.notice)
			}
			b := &w.mods.builder
			b.preview.textField().set("private answer")
			if b.focus {
				keyboard(w, tcell.KeyTab)
			}
			typeText(w, "Add a workflow step")
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Add workflow step" || b.history.Revision() != 1 {
				t.Fatal("expected step picker", w.menu, w.notice)
			}
			typeText(w, "Review")
			rows := w.options()
			for i := 0; i < len(rows)-1 && !strings.Contains(rows[w.choice].label, e.Name); i++ {
				keyboard(w, tcell.KeyDown)
			}
			if len(rows) < 2 || !strings.Contains(rows[w.choice].label, e.Name) {
				t.Fatal("missing saved review among filtered results")
			}
			choice := w.choice
			instruction := b.instruction.text()
			screen := composerScreen(t, 110, 32)
			draw := func() string { w.paint(screen); return screenText(screen) }
			keyboard(w, tcell.KeyTab)
			if w.menu != "Workflow step details" {
				t.Fatal("missing workflow step details", w.menu, w.notice)
			}
			text := draw()
			for _, label := range []string{"Owner", "Next action"} {
				if !strings.Contains(text, label) {
					t.Fatal("missing field label", label, text)
				}
			}
			if strings.Contains(text, "private default") || strings.Contains(text, "sensitive template") || strings.Contains(text, "{owner}") {
				t.Fatal("details disclosed private source content")
			}
			expected := e.Source
			if mode == "changed source" {
				expected += " "
				if err := os.WriteFile(e.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
				w.notice = ""
				keyboard(w, tcell.KeyEnter)
				if w.notice == "" || !strings.Contains(draw(), w.notice) {
					t.Fatal("missing visible stale source notice", w.menu, w.notice, draw())
				}
			} else {
				keyboard(w, tcell.KeyEsc)
				rows = w.options()
				if w.menu != workflowStepMenu || w.query.text() != "Review" || w.choice != choice || choice >= len(rows) || !strings.Contains(rows[choice].label, e.Name) {
					t.Fatal("lost saved step selection or filter", w.menu, w.choice, w.query.text())
				}
			}
			if got, ok := b.history.Current(); !ok || !reflect.DeepEqual(got, base) || b.history.Revision() != 1 || !reflect.DeepEqual(b.preview.entry.Manifest, base) || b.preview.textField().text() != "private answer" || b.instruction.text() != instruction {
				t.Fatal("details changed builder state", w.menu, w.notice)
			}
			if string(mustRead(t, e.Path)) != expected || len(w.mods.entries) != 1 || w.draft.text() != "private draft" || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
				t.Fatal("details changed source, consumed Chat or dispatched work", w.notice)
			}
		})
	}
}
