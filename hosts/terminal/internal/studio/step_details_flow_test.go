package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestStepDetailsFlow(t *testing.T) {
	for _, tc := range []struct {
		query, title, state string
		labels              []string
	}{
		{"Status report", "Status report", "Ready", []string{"Subject", "Status", "Notes"}},
		{"i", "Mission planning", "Cannot add", []string{"Objective", "Scope", "Verification", "Stop condition"}},
	} {
		t.Run(tc.title, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.prefs.Agent = "offline"
			w.agents = nil
			w.draft.set("Create a workflow called Release using template mission-planning")
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.menu != builderMenu || b.preview.entry.Title != "Release" {
				t.Fatal("expected named mission preview", w.notice)
			}
			original := b.preview.entry.Manifest
			if b.focus {
				keyboard(w, tcell.KeyTab)
			}
			const ask = "Add a workflow step"
			typeText(w, ask)
			keyboard(w, tcell.KeyEnter)
			typeText(w, tc.query)
			rows := w.options()
			for i := 0; i < len(rows) && rows[w.choice].label != tc.title; i++ {
				keyboard(w, tcell.KeyDown)
			}
			if w.menu != "Add workflow step" || len(rows) == 0 || rows[w.choice].label != tc.title {
				t.Fatal("missing step", tc.title, w.menu, w.notice)
			}
			choice := w.choice
			checkOriginal := func() {
				t.Helper()
				if b.history.Revision() != 1 || !reflect.DeepEqual(b.preview.entry.Manifest, original) || b.instruction.text() != ask || w.confirm != nil || w.busy != "" || b.request.Prompt != "" || b.replies != nil {
					t.Fatal("details changed draft or dispatched work", w.notice)
				}
			}
			keyboard(w, tcell.KeyTab)
			if w.menu != "Workflow step details" {
				t.Fatal("expected step details", w.menu, w.notice)
			}
			checkOriginal()
			s := composerScreen(t, 100, 36)
			w.paint(s)
			text := screenText(s)
			for _, cue := range append([]string{tc.title, tc.state}, tc.labels...) {
				if !strings.Contains(text, cue) {
					t.Fatalf("missing %q in details\n%s", cue, text)
				}
			}
			for _, slot := range []string{"{subject}", "{status}", "{notes}", "{objective}", "{scope}", "{verification}", "{stop}"} {
				if strings.Contains(text, slot) {
					t.Fatalf("template body visible in details\n%s", text)
				}
			}
			keyboard(w, tcell.KeyEscape)
			if rows := w.options(); w.menu != "Add workflow step" || w.query.text() != tc.query || w.choice != choice || len(rows) <= choice || rows[choice].label != tc.title {
				t.Fatal("lost picker query or selection", w.menu, w.choice, w.query.text())
			}
			checkOriginal()
			keyboard(w, tcell.KeyTab)
			keyboard(w, tcell.KeyEnter)
			if tc.state == "Cannot add" {
				if w.menu != "Workflow step details" {
					t.Fatal("incompatible step should remain in details", w.menu, w.notice)
				}
				checkOriginal()
				return
			}
			report, err := mod.StatusReportTemplate()
			if err != nil {
				t.Fatal(err)
			}
			if w.menu != builderMenu || b.history.Revision() != 2 || len(b.preview.entry.Fields) != 7 || b.preview.entry.Template != original.Template+"\n\n## "+report.Title+"\n\n"+report.Template {
				t.Fatal("expected status report appended once", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyCtrlZ)
			if !reflect.DeepEqual(original, b.preview.entry.Manifest) {
				t.Fatal("undo failed to restore mission preview")
			}
		})
	}
}
