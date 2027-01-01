package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestSaveSummaryFlow(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	const body = "Internal release note"
	m, err := mod.Dashboard("Release review", []mod.Component{{Kind: "text", Value: body}})
	if err != nil || !w.previewDashboardTemplate(m) {
		t.Fatal("expected local preview", err, w.notice)
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != wizardMenu || w.mods.wizard.step != 5 {
		t.Fatal("missing save review", w.menu, w.notice)
	}
	screen := composerScreen(t, 120, 60)
	draw := func(raw bool) string {
		t.Helper()
		w.paint(screen)
		text := screenText(screen)
		toggle := "Tab JSON"
		if raw {
			toggle = "Tab Back"
		}
		for _, cue := range []string{"Save Mod", "Enter Keep", toggle, "^E Edit", "Esc"} {
			if !strings.Contains(text, cue) {
				t.Errorf("missing control %q in raw mode %t", cue, raw)
			}
		}
		for _, marker := range []string{"schema_version", `"commands":`, `"view":`, body} {
			if strings.Contains(text, marker) != raw {
				t.Errorf("unexpected visibility of %q in raw mode %t", marker, raw)
			}
		}
		if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 || w.confirm != nil || w.busy != "" {
			t.Fatal("review caused side effects", err)
		}
		return text
	}
	first := draw(false)
	if !strings.Contains(first, "Release review") || !strings.Contains(first, "Dashboard content · Text") {
		t.Fatal("missing dashboard summary", first)
	}
	keyboard(w, tcell.KeyTab)
	draw(true)
	keyboard(w, tcell.KeyTab)
	if draw(false) != first {
		t.Fatal("Tab Back did not restore summary")
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != builderMenu || w.mods.builder.history.Revision() != 1 || w.draft.text() != "private draft" {
		t.Fatal("cancel lost preview or Chat")
	}
}
