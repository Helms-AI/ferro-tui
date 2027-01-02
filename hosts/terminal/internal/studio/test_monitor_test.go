package studio

import (
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"github.com/gdamore/tcell/v2"
)

func TestTestMonitorChat(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private context"
	w.recordRun(runner.Command{ID: "test", Risk: "execute"}, runner.Result{Failed: true, Text: "private logs"}, time.Now())
	w.recordRun(runner.Command{ID: "test", Risk: "private"}, runner.Result{Text: "private action"}, time.Now())
	const request = "Add a panel showing failing tests"
	w.draft.set(request)
	w.submit()
	b := &w.mods.builder
	if w.menu != builderMenu || b.preview.entry.Title != "Test monitor" || !w.localDashboardRequest(request) || w.attachment != "private context" || w.busy != "" || w.confirm != nil {
		t.Fatal(w.menu, w.notice)
	}
	w.ready["test"] = true
	s := composerScreen(t, 112, 26)
	w.paint(s)
	got := screenText(s)
	if strings.Contains(got, "private") || !strings.Contains(got, "Failed") || !strings.Contains(got, "Runs") || !strings.Contains(got, "Run tests") {
		t.Fatal(got)
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil || w.busy != "" || w.menu != builderMenu || len(w.history) > 0 {
		t.Fatal("preview dispatched")
	}
}
func TestDashboardRunsNavigation(t *testing.T) {
	m, err := mod.Dashboard("Tests", []mod.Component{{Kind: "navigate", Value: "runs.menu"}})
	if err != nil {
		t.Fatal(err)
	}
	w, _ := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.recordRun(runner.Command{ID: "test", Label: "Run tests", Risk: "execute"}, runner.Result{Failed: true, Text: "private logs"}, time.Now())
	s := composerScreen(t, 120, 30)
	w.paint(s)
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Runs" || len(w.runs.latest) != 1 || w.busy != "" || w.confirm != nil {
		t.Fatal(w.menu, w.notice)
	}
	w.paint(s)
	if got := screenText(s); !strings.Contains(got, "Failed") || strings.Contains(got, "private logs") {
		t.Fatal(got)
	}
}
