package studio

import (
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestStarterCatalogFormGuide(t *testing.T) {
	seen := make(map[string]bool)
	for _, starter := range mod.WorkflowStarters().Starters {
		id := starter.ID
		if id == "" || seen[id] {
			t.Fatalf("empty or duplicate starter ID %q", id)
		}
		seen[id] = true
		t.Run(id, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.attachment = "private notes"
			w.draft.set("/mod forms")
			keyboard(w, tcell.KeyEnter)
			if w.menu != formGuide {
				t.Fatal("missing local form guide", w.menu, w.notice)
			}
			index := -1
			for i, row := range w.options() {
				if row.label != starter.Title {
					continue
				}
				if index >= 0 || row.detail != starter.Detail {
					t.Fatal("duplicate or inconsistent starter", row.label, row.detail)
				}
				index = i
			}
			if index < 0 {
				t.Fatal("starter absent from guide", starter.Title)
			}
			w.choice = index
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.menu != "" || w.draft.text() != starter.Prompt || !w.localDashboardRequest(starter.Prompt) || b.history.Revision() != 0 {
				t.Fatal("expected exact unsent starter prompt", w.menu, w.draft.text())
			}
			keyboard(w, tcell.KeyEnter)
			form, ok := b.history.Current()
			if !ok || w.menu != builderMenu || b.stage != builderChat || b.original != nil || b.history.Revision() != 1 || form.Title != starter.Title || form.SchemaVersion != 1 || len(form.Fields) == 0 || len(form.Commands) != 1 || form.Commands[0].Action != "render" || mod.Validate(form) != nil {
				t.Fatal("expected a fresh render-only workflow", form.Title, w.menu, w.notice)
			}
			if b.request.Prompt != "" || b.replies != nil || w.busy != "" || w.parallel.busy() || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.draft.text() != "" || w.attachment != "private notes" {
				t.Fatal("starter changed Chat or dispatched work", w.notice)
			}
			if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 {
				t.Fatal("starter registered before approval", err)
			}
		})
	}
	for _, id := range []string{"status-report", "greeting", "pull-request-review", "mission-planning"} {
		if !seen[id] {
			t.Errorf("missing required workflow starter %q", id)
		}
	}
}
