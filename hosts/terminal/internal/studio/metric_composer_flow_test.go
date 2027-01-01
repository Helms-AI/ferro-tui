package studio

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestMetricComposerFromChat(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private selection"
	const request = "Build a dashboard showing Git branch, last test and running agents"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.history.Revision() != 1 || b.original != nil || w.draft.text() != "" || !w.localDashboardRequest(request) {
		t.Fatal("expected one new local metric dashboard", w.menu, w.notice)
	}
	check := func(want ...string) {
		t.Helper()
		e := b.preview.entry
		if len(e.View) != len(want) || len(e.Commands) != 1 || e.Commands[0].Action != "render" {
			t.Fatal("expected render-only metric dashboard", e.View, e.Commands)
		}
		for i, id := range want {
			if c := e.View[i]; c.Kind != "metric" || c.Binding != id {
				t.Fatalf("metric %d should bind %s, got %+v", i, id, c)
			}
		}
		raw, err := json.Marshal(e.Manifest)
		if err != nil || strings.Contains(string(raw), "private selection") || w.attachment != "private selection" {
			t.Fatal("attachment was included or lost", err)
		}
		if b.stage != builderChat || b.request.Prompt != "" || b.replies != nil || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 {
			t.Fatal("unexpected dispatch or approval", w.notice)
		}
		if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 {
			t.Fatal("preview registered or wrote a Mod", err)
		}
	}
	check("git.branch", "run.test", "agents.running")
	if b.focus {
		keyboard(w, tcell.KeyTab)
	}
	typeText(w, "Add the file count")
	keyboard(w, tcell.KeyEnter)
	check("git.branch", "run.test", "agents.running", "workspace.files")
	keyboard(w, tcell.KeyCtrlZ)
	check("git.branch", "run.test", "agents.running")
}
