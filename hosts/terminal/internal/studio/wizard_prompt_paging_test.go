package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestWizardFormPromptPageOverlap(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.menuAt(wizardMenu)
	d := &w.mods.wizard.design
	d.stage = designPreviewing
	d.request.Prompt = strings.Repeat("Example\n", 90)
	s := composerScreen(t, 40, 14)
	w.paint(s)
	keyboard(w, tcell.KeyPgDn)
	w.paint(s)
	if w.scroll != 6 {
		t.Fatalf("offset %d should retain the last of 7 lines", w.scroll)
	}
	keyboard(w, tcell.KeyPgUp)
	if w.scroll != 0 || d.stage != designPreviewing || w.busy != "" {
		t.Fatal("lost review")
	}
}
