package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestOperationPreviewIsLocalAndCached(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.dir = t.TempDir()
	git := filepath.Join(w.dir, ".git")
	if err := os.MkdirAll(git, 0700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"HEAD", "CHERRY_PICK_HEAD"} {
		if err := os.WriteFile(filepath.Join(git, file), []byte(strings.Repeat("e", 40)+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	w.refresh()
	if err := os.Remove(filepath.Join(git, "CHERRY_PICK_HEAD")); err != nil {
		t.Fatal(err)
	}
	const op = panelBinding("git.operation")
	if got := w.observe(op); got.value != "Cherry-pick" || got.at.IsZero() || !got.at.Equal(w.observe("git.branch").at) {
		t.Fatal("missing cached operation", got)
	}
	m, err := mod.Dashboard("Project", []mod.Component{{Kind: "metric", Binding: "git.operation"}})
	if err != nil || !w.previewDashboardTemplate(m) {
		t.Fatal(err, w.notice)
	}
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "Cherry-pick") {
		t.Fatal(screenText(s))
	}
	prompt, err := dashboardPrompt("Make it compact", &m)
	if err != nil || !strings.Contains(prompt, "git.operation") {
		t.Fatal("missing binding", err)
	}
	for _, private := range []string{"Cherry-pick", "CHERRY_PICK_HEAD", w.dir, strings.Repeat("e", 40)} {
		if strings.Contains(prompt, private) {
			t.Fatal("prompt contains local observation")
		}
	}
	w.refresh()
	if got := w.observe(op); got.value != "No operation" {
		t.Fatal("stale observation", got)
	}
}
