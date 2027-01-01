package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestReviewQuestionFooter(t *testing.T) {
	m := modWizard{name: "Welcome", menu: "Mods"}.manifest()
	m.ReviewQuestion = "What needs review?"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}}})
	w.prefs.Agent = "codex"
	const hint = "Ctrl+P → Review workflow"
	if strings.Contains(w.footer(120), hint) {
		t.Fatal("offered review before rendering")
	}
	typeText(w, "Ship")
	keyboard(w, tcell.KeyEnter)
	for size := 40; size < 150; size++ {
		text := w.footer(size)
		if width(text) > size-2 || size >= 80 && !strings.Contains(text, hint) {
			t.Fatalf("review cue at %d: %q", size, text)
		}
	}
	w.mods.forms[e.ID].fields["name"].set("changed")
	if strings.Contains(w.footer(120), hint) {
		t.Fatal("stale action")
	}
	w.mods.forms[e.ID].fields["name"].set("Ship")
	w.agents = nil
	if strings.Contains(w.footer(120), hint) {
		t.Fatal("unavailable agents")
	}
}
