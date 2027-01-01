package studio

import (
	"os"
	"slices"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestEditChoicesFlow(t *testing.T) {
	for _, target := range []string{"Status", "this field"} {
		for _, tc := range []struct {
			key           tcell.Key
			before, after string
		}{
			{tcell.KeyRight, "Ready", "Ready"},
			{tcell.KeyLeft, "Blocked", "Queued"},
		} {
			t.Run(target+"/"+tc.before, func(t *testing.T) {
				w, _ := templatePreviewFixture(t)
				w.modChat("Build me a status report form")
				b := &w.mods.builder
				if w.menu != builderMenu || !b.focus || len(b.preview.entry.Fields) != 3 || b.preview.entry.Fields[1].Label != "Status" {
					t.Fatal("expected local status report", w.notice)
				}
				id := b.preview.entry.Fields[1].ID
				original := []string{"In progress", "Ready", "Blocked"}
				updated := []string{"Queued", "Active", "Ready"}
				typeText(w, "private subject")
				keyboard(w, tcell.KeyDown)
				keyboard(w, tc.key)
				if target == "Status" {
					keyboard(w, tcell.KeyUp)
				}
				keyboard(w, tcell.KeyTab)
				check := func(options []string, answer string) {
					t.Helper()
					fields := b.preview.entry.Fields
					if len(fields) != 3 || fields[1].ID != id || fields[1].Kind != "select" || !slices.Equal(fields[1].Options, options) {
						t.Fatal("expected Status with choices", options, w.notice)
					}
					values := b.preview.form.values()
					if values[id] != answer || values["subject"] != "private subject" {
						t.Fatalf("expected retained subject and %q selection, got %q", answer, values[id])
					}
					files, err := os.ReadDir(w.prefs.ModDirectory)
					if err != nil || len(files) != 0 || len(w.mods.entries) != 0 || w.confirm != nil || b.instruction.text() != "" || b.request.Prompt != "" || b.replies != nil || w.busy != "" || len(w.runs.latest) != 0 {
						t.Fatal("unexpected write, dispatch or pending instruction", w.notice, err)
					}
				}
				check(original, tc.before)
				typeText(w, "Change choices for "+target+" to Queued, Active, Ready")
				keyboard(w, tcell.KeyEnter)
				check(updated, tc.after)
				keyboard(w, tcell.KeyCtrlZ)
				check(original, tc.before)
				keyboard(w, tcell.KeyCtrlY)
				check(updated, tc.after)
			})
		}
	}
}
