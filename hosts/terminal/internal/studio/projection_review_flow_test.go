package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestProjectionSaveReviewFlow(t *testing.T) {
	source, err := mod.Dashboard("Private title", []mod.Component{{Kind: "metric", Binding: "run.test", Label: "Private test label"}, {Kind: "text", Value: "Private notes"}})
	if err != nil {
		t.Fatal(err)
	}
	source.ID, source.Name = "pulse", "Pulse"
	w, saved := withMod(t, source, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.prefs.ModDirectory = t.TempDir()
	w.draft.set("Build a dashboard with live metrics from dashboard Pulse")
	keyboard(w, tcell.KeyEnter)
	if w.menu != builderMenu || w.mods.builder.history.Revision() != 1 {
		t.Fatal("missing rollup preview", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != wizardMenu || w.mods.wizard.step != 5 {
		t.Fatal("expected save review", w.menu, w.notice)
	}
	s := composerScreen(t, 40, 14)
	draw := func() string {
		t.Helper()
		w.paint(s)
		text := screenText(s)
		if strings.Contains(text, "Private") {
			t.Fatal("source labels or text in save review", text)
		}
		return text
	}
	const summary = "pulse → Last test"
	first := draw()
	if !strings.Contains(first, "Save Mod") || !strings.Contains(first, summary) {
		t.Errorf("missing public metric summary\n%s", first)
	}
	keyboard(w, tcell.KeyTab)
	seen := false
	for {
		text := draw()
		if !strings.Contains(text, "Tab Back") || strings.Contains(text, "Last test") || strings.Contains(text, "run.test") {
			t.Fatal("JSON should show only the declaration", text)
		}
		seen = seen || strings.Contains(text, "dashboard:pulse")
		before := w.scroll
		keyboard(w, tcell.KeyPgDn)
		draw()
		if w.scroll == before {
			break
		}
	}
	if !seen {
		t.Fatal("missing reference in JSON")
	}
	keyboard(w, tcell.KeyTab)
	if draw() != first {
		t.Fatal("summary not restored")
	}
	keyboard(w, tcell.KeyEscape)
	if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || !saved.Current() || len(w.mods.entries) != 1 || w.menu != builderMenu || w.mods.builder.history.Revision() != 1 || w.busy != "" || w.mods.builder.request.Prompt != "" {
		t.Fatal("review wrote files, dispatched, or lost draft", err, w.notice)
	}
}
