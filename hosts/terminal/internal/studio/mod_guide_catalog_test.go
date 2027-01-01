package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestModGuideCatalogRoutes(t *testing.T) {
	want := []struct{ menu, title string }{
		{dashboardGuide, ""}, {formGuide, ""}, {builderMenu, "Agent monitor"}, {builderMenu, "Git dashboard"}, {projectBoardsMenu, ""}, {builderMenu, "Project board"}, {builderMenu, "Project explorer"}, {builderMenu, "Pull request review"},
		{workflowFileField, ""}, {workflowLibrary, ""}, {builderMenu, "Mod health"}, {pausedModsMenu, ""}, {"Pane bindings", ""}, {"Broken links", ""}, {builderMenu, "Workspace launcher"}, {workflowMenu, ""},
	}
	for i, route := range want {
		w, _ := templatePreviewFixture(t)
		w.history = []turn{{who: "You", body: "private prompt"}, {who: "Codex", body: "private answer"}}
		w.attachment = "private attachment"
		for _, id := range []string{"capabilities", "forms", "workflows", "templates", "dashboards", "guide"} {
			w.mods.entries = append(w.mods.entries, mod.Entry{Manifest: mod.Manifest{ID: id, Name: "private " + id}, Path: "/private/" + id})
		}
		rows := w.modGuideItems()
		if len(rows) != len(want) || !slices.Equal(rows, w.modGuideItems()) {
			t.Fatal("unexpected guide order or count", len(rows))
		}
		item := rows[i]
		if item.label == "" || item.detail == "" || item.request == "" || strings.Contains(strings.ToLower(item.label+item.detail+item.request), "private") || strings.HasPrefix(item.request, "/") {
			t.Fatal("missing or unsafe guide data", i)
		}
		if !w.localDashboardRequest(item.request) {
			t.Fatal("not isolated from follow-ups", i)
		}
		w.draft.set(item.request)
		if !w.modChat(item.request) || w.menu != route.menu || w.mods.builder.preview.entry.Title != route.title || w.busy != "" || w.mods.builder.request.Prompt != "" || w.attachment != "private attachment" || len(w.history) != 2 {
			t.Fatal("incorrect local route", i, w.menu, w.notice)
		}
	}
}

func TestModGuideCatalogPromptEligibility(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.history = nil
	base := w.modGuideItems()
	if len(base) != 15 {
		t.Fatal("unexpected base guide")
	}
	for _, q := range []string{"", "{target}", strings.Repeat("x", 8193), "line\x1b"} {
		w.history = []turn{{who: "You", body: q}, {who: "Codex", body: "Done"}}
		if !slices.Equal(w.modGuideItems(), base) {
			t.Fatal("unusable source offered")
		}
	}
	w.history = []turn{{who: "You", body: "private prompt"}, {who: "Codex", body: "partial", incomplete: true}}
	if !slices.Equal(w.modGuideItems(), base) {
		t.Fatal("unfinished exchange offered")
	}
	w.history[1].incomplete = false
	w.history = append(w.history, turn{who: "You", body: "{target}"}, turn{who: "Codex", body: "Done"})
	got := w.modGuideItems()
	if len(got) != len(base)+1 || !slices.Equal(got[:len(base)], base) || !workflowRequest(got[len(base)].request) {
		t.Fatal("earlier reusable prompt hidden")
	}
	got[0].request = "private"
	if w.modGuideItems()[0] != base[0] {
		t.Fatal("guide retained caller edits")
	}
}
