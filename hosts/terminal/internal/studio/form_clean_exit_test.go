package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestCleanExitSavedForm(t *testing.T) {
	for _, key := range []tcell.Key{tcell.KeyEscape, tcell.KeyCtrlC} {
		t.Run(tcell.KeyNames[key], func(t *testing.T) {
			m := previewExample()
			m.Title = "Daily"
			m.Fields[0].Default = "Ada"
			m.Fields[1].Default = "High"
			m.Fields[2].Default = "true"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			w.layout, w.focus = node{Pane: "chat"}, 0
			origin := w.active()
			w.editSavedForm(e.ID)
			w.draft.set("unsent message")
			s := composerScreen(t, 120, 32)
			w.paint(s)
			if w.menu != builderMenu || !strings.Contains(screenText(s), "Hello Ada / High / true") {
				t.Fatal("missing initial form preview", w.notice)
			}
			keyboard(w, tcell.KeyTab)
			keyboard(w, tcell.KeyDown)
			keyboard(w, tcell.KeyDown)
			keyboard(w, tcell.KeyTab)
			w.paint(s)
			if !strings.Contains(screenText(s), "Original · Daily") {
				t.Error("untouched saved form not labeled Original")
			}
			keyboard(w, key)
			if w.menu != "" || w.active() != origin || w.confirm != nil || w.mods.builder.original != nil || w.draft.text() != "unsent message" || !e.Current() {
				t.Fatal("pristine form did not close cleanly", w.menu, w.mods.builder.stage)
			}
		})
	}
}

func TestFormExitKeepsTemporaryAnswers(t *testing.T) {
	for _, tc := range []struct{ kind, field, want string }{
		{"text", "who", "Ada"}, {"whitespace", "who", " "}, {"cleared default", "who", ""}, {"toggle", "done", "true"}, {"choice", "rank", "High"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			m := previewExample()
			if tc.kind == "cleared default" {
				m.Fields[0].Default = "Ada"
			}
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			w.editSavedForm(e.ID)
			b := &w.mods.builder
			s := composerScreen(t, 120, 32)
			w.paint(s)
			keyboard(w, tcell.KeyTab)
			switch tc.kind {
			case "toggle":
				keyboard(w, tcell.KeyDown)
				keyboard(w, tcell.KeyDown)
				typeText(w, " ")
			case "choice":
				keyboard(w, tcell.KeyDown)
				keyboard(w, tcell.KeyRight)
			case "cleared default":
				keyboard(w, tcell.KeyCtrlU)
			default:
				typeText(w, tc.want)
			}
			keyboard(w, tcell.KeyTab)
			w.paint(s)
			if b.focus || b.preview.form.fields[tc.field].text() != tc.want {
				t.Fatal("answer not staged")
			}
			keyboard(w, tcell.KeyEscape)
			if w.menu != builderMenu || b.stage != builderDiscard {
				t.Fatal("discarded a changed temporary answer")
			}
			keyboard(w, tcell.KeyEscape)
			w.paint(s)
			if w.menu != builderMenu || b.stage != builderChat || b.preview.form.fields[tc.field].text() != tc.want || !e.Current() {
				t.Fatal("cancel lost temporary answer or changed saved form")
			}
		})
	}
}
