package studio

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestSaveDependencyReview(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private"
	w.draft.set("Build a dashboard with a link to workflow missing")
	keyboard(w, tcell.KeyEnter)
	if w.menu != builderMenu || w.mods.builder.history.Revision() != 1 {
		t.Fatal("expected dashboard preview", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyCtrlS)
	z := w.mods.wizard
	if w.menu != wizardMenu || z.step != 5 || z.showJSON {
		t.Fatal("expected save review", w.menu, w.notice)
	}
	screen := composerScreen(t, 40, 14)
	draw := func() string { w.paint(screen); return screenText(screen) }
	first := draw()
	if strings.Contains(first, "Opens · Workflow · missing") {
		t.Error("unavailable workflow advertised as ready")
	}
	for _, label := range []string{"Workflow · missing · Missing", "Tab JSON", "Save Mod"} {
		if !strings.Contains(first, label) {
			t.Errorf("missing %q on first screen\n%s", label, first)
		}
	}
	raw, err := json.MarshalIndent(z.manifest(), "", "  ")
	if err != nil || !strings.Contains(string(raw), `"workflow:missing"`) {
		t.Fatal("missing declaration", err)
	}
	keyboard(w, tcell.KeyTab)
	rows := wrap(string(raw), 32)
	for i, want := range rows {
		text := draw()
		if !strings.Contains(text, "Tab Back") || strings.Contains(text, "Workflow · missing · Missing") {
			t.Fatal("advisory obscures JSON", text)
		}
		lines := strings.Split(text, "\n")
		if i < w.scroll || i-w.scroll >= 7 || strings.TrimRight(lines[4+i-w.scroll], " ┃") != "    "+want {
			t.Fatalf("manifest line %d, expected %q\n%s", i, want, text)
		}
		keyboard(w, tcell.KeyDown)
	}
	keyboard(w, tcell.KeyTab)
	if got := draw(); got != first {
		t.Fatal("summary not restored", got)
	}
	keyboard(w, tcell.KeyEscape)
	files, err := os.ReadDir(z.folder)
	if err != nil || len(files) != 0 || len(w.mods.entries) != 0 || w.menu != builderMenu || w.mods.builder.history.Revision() != 1 || w.active().Pane != "chat" || w.attachment != "private" || w.busy != "" || len(w.history) != 0 || w.mods.builder.request.Prompt != "" {
		t.Fatal("review wrote, opened, dispatched or lost the draft", err, w.menu, w.notice)
	}
}
