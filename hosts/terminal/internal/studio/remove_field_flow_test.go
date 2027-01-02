package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestRemoveFieldFlow(t *testing.T) {
	for _, instruction := range []string{"Remove field Owner", "Remove this field"} {
		t.Run(instruction, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.attachment = "private notes"
			w.draft.set("Build a workflow called Release check with fields Branch, Owner and Risks")
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.menu != builderMenu || !b.focus || len(b.preview.entry.Fields) != 3 || b.preview.entry.Fields[1].Label != "Owner" {
				t.Fatal("expected Release check preview", w.notice)
			}
			const answer = "private reviewer"
			id := b.preview.entry.Fields[1].ID
			typeText(w, "develop")
			keyboard(w, tcell.KeyDown)
			typeText(w, answer)
			if instruction == "Remove field Owner" {
				keyboard(w, tcell.KeyUp)
			}
			keyboard(w, tcell.KeyTab)
			original := b.preview.entry.Template
			parts := strings.Split(original, "\n\n")
			if len(parts) != 4 || !strings.Contains(parts[2], "Owner") {
				t.Fatal("expected Owner paragraph between Branch and Risks")
			}
			reduced := strings.Join([]string{parts[0], parts[1], parts[3]}, "\n\n")
			check := func(withOwner bool) {
				t.Helper()
				form := b.preview.entry
				values := b.preview.form.values()
				result, err := form.PreviewTemplate(values)
				if err != nil || !strings.Contains(result.Template, "develop") {
					t.Fatal("missing Branch answer in brief", err)
				}
				if withOwner {
					if len(form.Fields) != 3 || form.Fields[1].ID != id || form.Template != original || values[id] != answer || !strings.Contains(result.Template, answer) {
						t.Fatal("expected original Owner field, answer and brief", w.notice)
					}
				} else {
					if len(form.Fields) != 2 || form.Fields[0].Label != "Branch" || form.Fields[1].Label != "Risks" || form.Template != reduced || strings.Contains(result.Template, answer) || strings.Contains(result.Template, "Owner") {
						t.Fatal("expected only Branch and Risks in form and brief", w.notice)
					}
				}
				files, err := os.ReadDir(w.prefs.ModDirectory)
				if err != nil || len(files) != 0 || len(w.mods.entries) != 0 || w.confirm != nil || w.attachment != "private notes" || b.instruction.text() != "" || b.request.Prompt != "" || b.replies != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 {
					t.Fatal("unexpected write, dispatch or Chat change", w.notice, err)
				}
			}
			check(true)
			typeText(w, instruction)
			keyboard(w, tcell.KeyEnter)
			check(false)
			keyboard(w, tcell.KeyCtrlZ)
			check(true)
			keyboard(w, tcell.KeyCtrlY)
			check(false)
		})
	}
}
