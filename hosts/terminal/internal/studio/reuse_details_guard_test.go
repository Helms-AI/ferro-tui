package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestReuseDetailsGuards(t *testing.T) {
	for _, mode := range []string{"changed source", "changed draft", "mismatch", "no overlap"} {
		t.Run(mode, func(t *testing.T) {
			label := "Objective"
			if mode == "no overlap" {
				label = "Owner"
			}
			source, err := mod.TextWorkflow("Weekly Review", []string{label, "Next action"})
			if err != nil {
				t.Fatal(err)
			}
			source.ID, source.Name = "weekly", "Weekly Review"
			source.Fields[0].Default = "private default"
			if mode == "mismatch" {
				source.Fields[0].Label = "Goal"
			}
			w, e := withMod(t, source, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.draft.set("private draft")
			w.attachment = "private notes"
			base, err := mod.TextWorkflow("Release", []string{"Objective"})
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
			typeText(w, "Weekly Review")
			if rows := w.options(); len(rows) != 1 || rows[0].label != e.Name {
				t.Fatal("missing saved step")
			}
			instruction := b.instruction.text()
			screen := composerScreen(t, 110, 32)
			draw := func() string { w.paint(screen); return screenText(screen) }
			keyboard(w, tcell.KeyTab)
			if w.menu != "Workflow step details" {
				t.Fatal("missing workflow step details", w.menu, w.notice)
			}
			text := draw()
			eligible := mode == "changed source" || mode == "changed draft"
			if strings.Contains(text, "Ctrl+R") != eligible {
				t.Errorf("incorrect reuse affordance for %s", mode)
			}
			expected := e.Source
			switch mode {
			case "changed source":
				expected += " "
				if err := os.WriteFile(e.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			case "changed draft":
				if err := b.history.Push(base); err != nil || !b.history.Undo() {
					t.Fatal("could not prepare newer revision", err)
				}
			}
			revision := b.history.Revision()
			w.notice = ""
			keyboard(w, tcell.KeyCtrlR)
			if eligible && (w.notice == "" || !strings.Contains(draw(), w.notice)) {
				t.Error("missing visible stale notice", w.menu, w.notice)
			}
			if got, ok := b.history.Current(); !ok || !reflect.DeepEqual(got, base) || b.history.Revision() != revision || !reflect.DeepEqual(b.preview.entry.Manifest, base) || b.preview.textField().text() != "private answer" || b.instruction.text() != instruction {
				t.Fatal("details changed builder state", w.menu, w.notice)
			}
			if string(mustRead(t, e.Path)) != expected || len(w.mods.entries) != 1 || w.draft.text() != "private draft" || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
				t.Fatal("details changed source, consumed Chat or dispatched work", w.notice)
			}
		})
	}
}
