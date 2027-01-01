package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDependencyReviewFlow(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{
		{Kind: "text", Value: "private dashboard body"},
		{Kind: "navigate", Value: "workflow:release-gate"},
	})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, saved := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.prefs.ModDirectory = t.TempDir()
	w.prefs.Agent = "offline"
	w.agents = nil
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Create missing workflow release-gate for dashboard Desk"
	w.draft.set(request)
	w.attachment = "private notes"
	keyboard(w, tcell.KeyEnter)
	typeText(w, "Mission planning")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	preview := b.preview.entry.Manifest
	if w.menu != builderMenu || preview.Title != "release-gate" || len(preview.Fields) != 4 {
		t.Fatal("expected mission preview", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != wizardMenu || w.mods.wizard.step != 5 || w.mods.wizard.manifest().ID != "release-gate" {
		t.Fatal("expected review of the missing workflow", w.menu, w.notice)
	}
	screen := composerScreen(t, 110, 32)
	w.paint(screen)
	text := screenText(screen)
	if !strings.Contains(text, "Desk") || !strings.Contains(text, "release-gate") || strings.Contains(text, "private") || strings.Contains(text, request) {
		t.Error("expected source dashboard and target ID without private content")
	}
	checkLocal := func() {
		t.Helper()
		if w.draft.text() != request || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
			t.Fatal("unexpected dispatch or Chat change", w.notice)
		}
		if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 1 {
			t.Fatal("unexpected registration or write", err)
		}
	}
	checkLocal()
	changed := saved.Source + " "
	if err := os.WriteFile(saved.Path, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	w.notice = ""
	keyboard(w, tcell.KeyEnter)
	if w.menu != wizardMenu || w.notice == "" {
		t.Error("expected stale dashboard guidance in save review", w.menu, w.notice)
	}
	checkLocal()
	keyboard(w, tcell.KeyEscape)
	if w.menu != builderMenu || !reflect.DeepEqual(b.preview.entry.Manifest, preview) || string(mustRead(t, saved.Path)) != changed {
		t.Fatal("expected intact preview and unchanged external edit", w.menu, w.notice)
	}
	checkLocal()
}
