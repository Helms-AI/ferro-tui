package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestBranchOnlyChangesOnRefresh(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.dir = t.TempDir()
	git := filepath.Join(w.dir, ".git")
	if err := os.Mkdir(git, 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name string) {
		if err := os.WriteFile(filepath.Join(git, "HEAD"), []byte("ref: refs/heads/"+name+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("topic/local-private")
	w.refresh()
	write("second")
	b := panelBinding("git.branch")
	if got := w.observe(b); got.value != "topic/local-private" || got.at.IsZero() {
		t.Fatal("missing cached observation", got)
	}
	m, err := mod.Dashboard("Project", []mod.Component{{Kind: "metric", Binding: "git.branch"}})
	if err != nil || !w.previewDashboardTemplate(m) {
		t.Fatal(err, w.notice)
	}
	prompt, err := dashboardPrompt("Make it compact", &m)
	if err != nil || strings.Contains(prompt, "local-private") || !strings.Contains(prompt, "git.branch") {
		t.Fatal("wrong request scope", err)
	}
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "topic/local-private") {
		t.Fatal(screenText(s))
	}
	w.refresh()
	if got := w.observe(b); got.value != "second" {
		t.Fatal("refresh failed", got)
	}
}

func TestLongBranchShowsLeaf(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.branchName = "topic/" + strings.Repeat("very-long-", 5) + "leaf-42"
	w.scanned = time.Now()
	m, err := mod.Dashboard("Project", []mod.Component{{Kind: "metric", Binding: "git.branch"}})
	if err != nil || !w.previewDashboardTemplate(m) {
		t.Fatal(err, w.notice)
	}
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "leaf-42") {
		t.Fatal(screenText(s))
	}
}
