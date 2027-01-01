package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestCreationReviewSummaryAndManifest(t *testing.T) {
	for _, cols := range []int{40, 120} {
		w, m := templatePreviewFixture(t)
		if !w.previewDashboardTemplate(m) {
			t.Fatal(w.notice)
		}
		keyboard(w, tcell.KeyTab)
		typeText(w, "Keep as Review desk")
		keyboard(w, tcell.KeyEnter)
		screen := composerScreen(t, cols, 14)
		draw := func() string { w.paint(screen); return screenText(screen) }
		first := draw()
		for _, label := range []string{"Review desk", "Menu", "Dashboard", "Tab JSON", "Save Mod"} {
			if !strings.Contains(first, label) {
				t.Fatalf("missing %s in %s", label, first)
			}
		}
		keyboard(w, tcell.KeyPgDn)
		keyboard(w, tcell.KeyTab)
		if raw := draw(); !strings.Contains(raw, "schema_version") || !strings.Contains(raw, "Tab Back") {
			t.Fatal(raw)
		}
		keyboard(w, tcell.KeyTab)
		if draw() != first {
			t.Fatal("summary failed to reset")
		}
		z := w.mods.wizard
		if _, err := os.Stat(filepath.Join(z.folder, z.manifest().ID, "mod.json")); !os.IsNotExist(err) {
			t.Fatal("premature write")
		}
		keyboard(w, tcell.KeyEscape)
		if w.menu != builderMenu {
			t.Fatal("lost draft")
		}
	}
}
