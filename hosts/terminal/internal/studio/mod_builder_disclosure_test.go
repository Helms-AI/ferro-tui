package studio

import (
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardReviewDisclosesSavedContent(t *testing.T) {
	source, err := mod.Dashboard("Status", []mod.Component{
		{Kind: "text", Value: "release-note"},
		{Kind: "list", Rows: [][]string{{"release-task"}}},
		{Kind: "table", Columns: []string{"Owner"}, Rows: [][]string{{"private-cell"}}},
		{Kind: "metric", Binding: "run.build"},
	})
	if err != nil {
		t.Fatal(err)
	}
	source.ID, source.Name = "roadmap", "Release roadmap"
	w, _ := revisionFixture(t, source)
	w.agents = nil
	templates, err := mod.DashboardTemplates()
	if err != nil || !w.previewDashboardTemplate(templates[0]) {
		t.Fatal("template", err, w.notice)
	}
	keyboard(w, tcell.KeyTab)
	typeText(w, "Add saved dashboard roadmap as a section")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if b.history.Revision() != 2 {
		t.Fatal("missing section", w.notice)
	}
	w.runs.facts = map[string]runObservation{"build": {outcome: "private-live-result", at: time.Now()}}
	w.history = []turn{{who: "You", body: "private-conversation"}}
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	typeText(w, "Change the title")
	keyboard(w, tcell.KeyEnter)
	if b.stage != builderReview || b.replies != nil {
		t.Fatal("expected explicit provider review", w.notice)
	}
	for _, value := range []string{"release-note", "release-task", "private-cell"} {
		if !strings.Contains(b.request.Prompt, value) {
			t.Fatal("review omitted", value)
		}
	}
	for _, value := range []string{"private-live-result", "private-conversation", "Release roadmap"} {
		if strings.Contains(b.request.Prompt, value) {
			t.Fatal("unexpected disclosure", value)
		}
	}
	s := composerScreen(t, 40, 14)
	w.paint(s)
	text := screenText(s)
	if !strings.Contains(text, "Includes text, lists and table data") || !strings.Contains(text, "No live readings or chat history") || strings.Contains(text, "No chat history or preview values") {
		t.Fatal("missing disclosure", text)
	}
	keyboard(w, tcell.KeyEscape)
	if b.stage != builderChat || b.replies != nil || b.history.Revision() != 2 {
		t.Fatal("cancel changed the preview")
	}
}
