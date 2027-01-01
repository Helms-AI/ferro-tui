package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"testing"
)

func TestCheckpointInvalidatesInterruptedBinding(t *testing.T) {
	for _, kind := range []string{"unchanged", "removed", "provider", "rebound", "reverted"} {
		t.Run(kind, func(t *testing.T) {
			w, e, s := statusInputFixture(t)
			t.Cleanup(w.mods.stop)
			typeText(w, "temporary")
			original := *e
			w.installDashboard(node{Pane: "chat"})
			switch kind {
			case "removed":
				w.receiveMods(modEvent{done: true})
			case "provider":
				old := w.prefs.Agent
				w.selectProvider("other")
				w.selectProvider(old)
			case "reverted":
				next := original
				next.Digest = "modified"
				w.receiveMods(modEvent{done: true, entries: []mod.Entry{next}})
			case "rebound":
				w.openStatusChoices("", "")
				w.options()[w.choice].choose()
				if !w.openStatusChoices(original.ID, original.Path) {
					t.Fatal("missing choice")
				}
				w.options()[w.choice].choose()
			}
			w.receiveMods(modEvent{done: true, entries: []mod.Entry{original}})
			w.undoDashboard()
			w.paint(s)
			f := w.paintedStatusForm(w.active(), w.boundForm(w.active()))
			if f == nil {
				t.Fatal("missing restored form", w.notice)
			}
			want := ""
			if kind == "unchanged" {
				want = "temporary"
			}
			if f.fields["who"].text() != want {
				t.Fatal("incorrect answer after binding interruption", kind)
			}
		})
	}
}

func TestProviderChangeDropsHiddenFormAnswers(t *testing.T) {
	w, _, _ := statusInputFixture(t)
	t.Cleanup(w.mods.stop)
	typeText(w, "temporary")
	w.layout.divide("row", "chat")
	w.zoom = true
	w.focus = 1
	old := w.prefs.Agent
	w.selectProvider("other")
	w.selectProvider(old)
	if w.layout.A.state.statusForm != nil {
		t.Fatal("previous provider input survived a round trip")
	}
}
