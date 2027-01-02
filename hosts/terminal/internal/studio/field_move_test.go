package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestFieldMoveCorrections(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Build a workflow called Release check with fields Branch, Review owner and Risks")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	for _, cmd := range []string{"Move field up", "Move this field Branch down", "Move field Branch first", "Move field Branch left", "Move field Branch down and publish", "Move field Unknown up", "Move field Branch last\nrun tests"} {
		if ok, err := w.localDraftEdit(cmd); !ok || err == nil || b.history.Revision() != 1 {
			t.Errorf("missing local correction for %q: %v", cmd, err)
		}
	}
	keyboard(w, tcell.KeyTab)
	typeText(w, `Please move field "Review owner" to the first.`)
	keyboard(w, tcell.KeyEnter)
	m, ok := b.history.Current()
	if !ok || b.history.Revision() != 2 || m.Fields[0].ID != "review_owner" || b.preview.form.chosen != 1 {
		t.Fatal("move lost the selected Branch", w.notice)
	}
}
