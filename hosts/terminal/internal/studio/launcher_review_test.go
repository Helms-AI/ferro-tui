package studio

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestLauncherReviewOrder(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment, w.attachmentName = "unsent notes", "unshared.txt"
	w.draft.set("Build a workspace launcher")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.preview.entry.Title != "Workspace launcher" {
		t.Fatal("missing launcher preview", w.notice)
	}
	w.draft.set("unrelated message")
	keyboard(w, tcell.KeyTab)
	typeText(w, "Keep as My desk")
	keyboard(w, tcell.KeyEnter)
	if w.menu != wizardMenu || w.mods.wizard.step != 5 || w.mods.wizard.manifest().Name != "My desk" {
		t.Fatal("missing launcher save review", w.notice)
	}
	screen := composerScreen(t, 110, 36)
	w.paint(screen)
	text := screenText(screen)
	if strings.Contains(text, w.attachment) || strings.Contains(text, w.attachmentName) || strings.Contains(text, w.draft.text()) && w.draft.text() != "" {
		t.Error("private context leaked into save review")
	}
	var got []string
	for _, line := range strings.Split(text, "\n") {
		if i := strings.Index(line, "Opens · "); i >= 0 {
			got = append(got, strings.TrimRight(line[i:], " ┃│"))
		}
	}
	want := []string{
		"Opens · Saved layouts",
		"Opens · Theme picker",
		"Opens · Saved dashboards",
		"Opens · Saved workflows",
		"Opens · Project files",
		"Opens · Agent activity",
	}
	if !slices.Equal(got, want) {
		t.Errorf("launcher review order %q, want %q", got, want)
	}
	keyboard(w, tcell.KeyEscape)
	files, err := os.ReadDir(w.prefs.ModDirectory)
	if err != nil || len(files) != 0 || len(w.mods.entries) != 0 || w.menu != builderMenu || w.draft.text() != "unrelated message" || w.attachment != "unsent notes" || w.attachmentName != "unshared.txt" || len(w.history) != 0 || b.request.Prompt != "" || b.replies != nil || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 {
		t.Fatal("review wrote, dispatched work, or changed private context", err, w.notice)
	}
}

func TestLauncherReviewNestedLinks(t *testing.T) {
	board, err := mod.Dashboard("Nested", []mod.Component{
		{Kind: "navigate", Value: "project.files"},
		{Kind: "group", Label: "Shortcuts", Children: []mod.Component{
			{Kind: "navigate", Value: "themes.preview"},
			{Kind: "navigate", Value: "project.files"},
			{Kind: "navigate", Value: "agents.status"},
		}},
		{Kind: "navigate", Value: "themes.preview"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := (dependencyReview{}).dashboardReviewDetails(board)
	want := []string{"Opens · Project files", "Opens · Theme picker", "Opens · Agent activity"}
	if !slices.Equal(got, want) {
		t.Fatalf("expected first occurrence order %q, got %q", want, got)
	}
}
