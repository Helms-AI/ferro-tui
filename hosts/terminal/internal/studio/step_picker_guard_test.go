package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestStepPickerGuards(t *testing.T) {
	for _, mode := range []string{"changed source", "draft revision", "changed instruction", "escaped callback"} {
		t.Run(mode, func(t *testing.T) {
			source, err := mod.TextWorkflow("Weekly Review", []string{"Owner"})
			if err != nil {
				t.Fatal(err)
			}
			source.ID, source.Name = "weekly", "Weekly Review"
			source.Fields[0].Default = "private default"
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
			typeText(w, "Weekly Review")
			rows := w.options()
			if len(rows) != 1 || !strings.Contains(rows[0].label, e.Name) {
				t.Fatal("missing filtered saved step")
			}
			expected := e.Source
			switch mode {
			case "changed source":
				expected += " "
				if err := os.WriteFile(e.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			case "draft revision":
				if err := b.history.Push(base); err != nil || !b.history.Undo() {
					t.Fatal("could not prepare newer revision", err)
				}
			case "changed instruction":
				b.instruction.set("Rename to Launch")
			case "escaped callback":
				keyboard(w, tcell.KeyEsc)
				if w.menu != builderMenu {
					t.Fatal("escape did not return to builder", w.menu)
				}
			}
			revision, instruction := b.history.Revision(), b.instruction.text()
			w.notice = ""
			if mode == "escaped callback" {
				rows[0].choose()
				if w.menu != builderMenu {
					t.Fatal("stale callback left builder", w.menu)
				}
			} else {
				keyboard(w, tcell.KeyEnter)
				if w.notice == "" {
					t.Error("missing stale selection guidance")
				}
			}
			if got, ok := b.history.Current(); !ok || !reflect.DeepEqual(got, base) || b.history.Revision() != revision || !reflect.DeepEqual(b.preview.entry.Manifest, base) || b.preview.textField().text() != "private answer" || b.instruction.text() != instruction {
				t.Fatal("stale selection changed builder state", w.menu, w.notice)
			}
			if mode == "draft revision" && !b.history.Redo() {
				t.Fatal("stale selection discarded redo")
			}
			if string(mustRead(t, e.Path)) != expected || len(w.mods.entries) != 1 || w.draft.text() != "private draft" || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
				t.Fatal("selection changed source, consumed Chat or dispatched work", w.notice)
			}
		})
	}
}
