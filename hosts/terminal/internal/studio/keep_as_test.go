package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestKeepAsReview(t *testing.T) {
	w, m := templatePreviewFixture(t)
	if !w.previewDashboardTemplate(m) {
		t.Fatal(w.notice)
	}
	b := &w.mods.builder
	b.destination = "Quality"
	keyboard(w, tcell.KeyTab)
	const request = "Keep as Release Watch"
	typeText(w, request)
	keyboard(w, tcell.KeyEnter)
	z := w.mods.wizard
	if w.menu != wizardMenu || z.step != 5 || z.manifest().Title != "Release Watch" || z.manifest().Menu != "Quality" || z.folder != w.prefs.ModDirectory {
		t.Fatal("missing named review", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != builderMenu || b.instruction.text() != request || b.history.Revision() != 1 || b.preview.entry.Title != m.Title {
		t.Fatal("cancel changed preview")
	}
	keyboard(w, tcell.KeyEnter)
	w.mods.entries = []mod.Entry{{Manifest: mod.Manifest{Name: "release watch", ID: "different"}}}
	keyboard(w, tcell.KeyEnter)
	if w.menu != wizardMenu || !strings.Contains(w.notice, "already") {
		t.Fatal("late name collision", w.notice)
	}
	if _, err := os.Stat(filepath.Join(z.folder, "release-watch")); !os.IsNotExist(err) {
		t.Fatal("wrote before conflict resolution")
	}
	w.mods.entries = nil
	keyboard(w, tcell.KeyEnter)
	finishRevisionScan(t, w)
	if e := w.modNamed("release-watch"); e == nil || e.Title != "Release Watch" || e.Name != e.Title || e.ChatEnabled {
		t.Fatal("missing reviewed save", w.notice)
	}
}

func TestKeepAsStaysLocal(t *testing.T) {
	w, e := offlineRevisionFixture(t, "mod")
	if !w.reviseMod(e) {
		t.Fatal(w.notice)
	}
	b := &w.mods.builder
	for _, text := range []string{"Keep as Beta", "Keep as", "Save as ../Other", "Keep as Alpha then run tests"} {
		b.instruction.set(text)
		if !w.localBuilderAction() || w.menu != builderMenu || b.instruction.text() != text || w.notice == "" || w.confirm != nil {
			t.Fatal(text, w.notice)
		}
	}
	if string(mustRead(t, e.Path)) != e.Source {
		t.Fatal("overwrote original")
	}
}

func TestKeepAsInvalid(t *testing.T) {
	w, m := templatePreviewFixture(t)
	if !w.previewDashboardTemplate(m) {
		t.Fatal(w.notice)
	}
	for _, text := range []string{"Keep as", "Save as ../Other", "Keep as Alpha then run tests", "Keep as Alpha and run tests", "Keep as " + strings.Repeat("a", 65)} {
		w.mods.builder.instruction.set(text)
		if !w.localBuilderAction() || w.menu != builderMenu || w.mods.builder.instruction.text() != text || w.notice == "" {
			t.Fatal(text, w.notice)
		}
	}
}

func TestKeepAsLiteralName(t *testing.T) {
	w, m := templatePreviewFixture(t)
	if !w.previewDashboardTemplate(m) {
		t.Fatal(w.notice)
	}
	w.mods.builder.instruction.set(`Save as "Build and Test".`)
	if !w.localBuilderAction() || w.menu != wizardMenu || w.mods.wizard.manifest().Title != "Build and Test" {
		t.Fatal("missing literal name", w.notice)
	}
}
