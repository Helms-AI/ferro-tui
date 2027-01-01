package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestChoiceRedoAcrossOptionChanges(t *testing.T) {
	for _, tc := range []struct {
		name  string
		edits []tcell.Key
		want  string
	}{
		{"restore unavailable choice", nil, "Deferred"},
		{"keep new answer", []tcell.Key{tcell.KeyRight}, "Ready"},
		{"keep deliberate return to fallback", []tcell.Key{tcell.KeyRight, tcell.KeyLeft}, "In progress"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.modChat("Build me a status report form")
			b := &w.mods.builder
			report, ok := b.history.Current()
			if !ok {
				t.Fatal("missing status report")
			}
			report.Fields[1].Options = append(report.Fields[1].Options, "Deferred")
			if err := b.history.Push(report); err != nil {
				t.Fatal(err)
			}
			b.recordRevision(report)
			keyboard(w, tcell.KeyDown)
			keyboard(w, tcell.KeyLeft)
			status := func() string { return b.preview.form.values()["status"] }
			if got := status(); got != "Deferred" {
				t.Fatalf("selected %q", got)
			}
			keyboard(w, tcell.KeyCtrlZ)
			if got := status(); got != "In progress" {
				t.Fatalf("fallback %q", got)
			}
			for _, key := range tc.edits {
				keyboard(w, key)
			}
			keyboard(w, tcell.KeyCtrlY)
			if got := status(); got != tc.want {
				t.Fatalf("redo selected %q, want %q", got, tc.want)
			}
		})
	}
}
