package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestReviewWarningTarget(t *testing.T) {
	owner, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "workflow:release-gate"}})
	if err != nil {
		t.Fatal(err)
	}
	owner.ID, owner.Name = "desk", "Desk"
	w, saved := withMod(t, owner, nil)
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
	preview, ok := b.history.Current()
	if !ok || w.menu != builderMenu {
		t.Fatal("missing dependency preview", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyCtrlS)
	screen := composerScreen(t, 100, 28)
	draw := func() string { w.paint(screen); return screenText(screen) }
	if w.menu != wizardMenu || w.mods.wizard.manifest().ID != "release-gate" || !strings.Contains(draw(), "Enter Keep") {
		t.Fatal("expected available save action", w.menu, w.notice)
	}
	target, err := mod.TextWorkflow("Team gate", []string{"Owner"})
	if err != nil {
		t.Fatal(err)
	}
	target.ID, target.Name = "release-gate", "Team gate"
	if err := w.modCatalog().Create(t.TempDir(), target); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 2 {
		t.Fatal("missing concurrent registration", err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	registered := w.modNamed(target.ID)
	if registered == nil {
		t.Fatal("missing registered target after rescan")
	}
	checkBlocked := func() {
		t.Helper()
		w.notice = "Catalog refreshed"
		text := draw()
		if w.menu != wizardMenu || !strings.Contains(text, "Target") || strings.Contains(text, "Enter Keep") {
			t.Errorf("expected persistent target warning without save action\n%s", text)
		}
		if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || !saved.Current() || !registered.Current() || len(w.mods.entries) != 2 {
			t.Fatal("review changed files or registrations", err)
		}
	}
	checkBlocked()
	keyboard(w, tcell.KeyEnter)
	checkBlocked()
	keyboard(w, tcell.KeyEscape)
	after, ok := b.history.Current()
	if !ok || w.menu != builderMenu || !reflect.DeepEqual(after, preview) || !reflect.DeepEqual(b.preview.entry.Manifest, preview) || w.draft.text() != request || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
		t.Fatal("cancel lost draft or dispatched work", w.menu, w.notice)
	}
}
