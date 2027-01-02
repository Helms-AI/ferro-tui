package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestDirectProjectPulse(t *testing.T) {
	w, _ := revisionFixture(t, previewExample())
	if !w.modChat("Build Project Pulse beside Chat.") || w.mods.builder.stage != builderReview || !strings.Contains(w.mods.builder.request.Prompt, "workspace.files") {
		t.Fatal("dashboard request skipped design review")
	}
}
func TestSavedPanelIntent(t *testing.T) {
	m, err := mod.Dashboard("Pulse", []mod.Component{{Kind: "text", Value: "first"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name, m.Menu = "pulse", "Pulse", "Project"
	w, e := revisionFixture(t, m)
	for _, request := range []string{"Change my saved panel.", "Edit my saved Mod " + e.Name + "."} {
		if !w.modChat(request) || w.mods.builder.original == nil || w.mods.builder.original.Path != e.Path || w.mods.builder.request.Prompt != "" {
			t.Fatalf("edit was not staged locally for %q", request)
		}
		keyboard(w, tcell.KeyEscape)
		w.key(tcell.NewEventKey(tcell.KeyRune, 'y', 0))
	}
	if w.modChat("Change my saved panel colors in the app source") {
		t.Fatal("ordinary chat hijacked")
	}
}

func TestAmbiguousSavedPanelIntent(t *testing.T) {
	m, err := mod.Dashboard("Pulse", []mod.Component{{Kind: "text", Value: "first"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name, m.Menu = "pulse", "Pulse", "Project"
	w, e := revisionFixture(t, m)
	other := e
	other.ID, other.Name, other.Path = "other", "Other", "elsewhere"
	w.mods.entries = append(w.mods.entries, other)
	w.draft.set("Change my saved panel.")
	if !w.modChat(w.draft.text()) || w.mods.builder.original != nil || w.draft.text() == "" || !strings.Contains(w.notice, "name") {
		t.Fatal("must disambiguate without consuming the request", w.notice)
	}
}

func TestChatDescribesDashboardRevision(t *testing.T) {
	m, err := mod.Dashboard("Pulse", []mod.Component{{Kind: "metric", Binding: "run.check"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name, m.Menu = "pulse", "Pulse", "Project"
	w, _ := revisionFixture(t, m)
	w.modChat("Change my saved panel.")
	revisionReply(t, w, `{"title":"Pulse","view":[{"kind":"group","children":[{"kind":"metric","binding":"run.check"},{"kind":"metric","binding":"run.test"}]}]}`)
	for _, size := range [][2]int{{40, 14}, {128, 36}} {
		screen := composerScreen(t, size[0], size[1])
		w.paint(screen)
		if text := screenText(screen); !strings.Contains(text, "Metrics 1 → 2") {
			t.Fatal("missing change summary", text)
		}
	}
}
