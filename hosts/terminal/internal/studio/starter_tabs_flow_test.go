package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestStarterTabsFlow(t *testing.T) {
	templates, err := mod.DashboardTemplates()
	if err != nil {
		t.Fatal(err)
	}
	var groups []mod.Component
	for _, title := range []string{"Git dashboard", "Agent monitor"} {
		for _, m := range templates {
			if m.Title == title {
				groups = append(groups, mod.Component{Kind: "group", Label: m.Title, Children: m.View})
				break
			}
		}
	}
	if len(groups) != 2 {
		t.Fatal("missing bundled templates")
	}
	initial, err := mod.Dashboard("Ops", groups[0].Children)
	if err != nil {
		t.Fatal(err)
	}
	combined, err := mod.Dashboard("Ops", []mod.Component{{Kind: "tabs", Children: groups}})
	if err != nil {
		t.Fatal(err)
	}
	const prefix = "Create a dashboard called Ops with tabs"
	const valid = prefix + " Git dashboard and Agent monitor"
	for _, request := range []string{
		valid,
		prefix + " Git dashboard and git-dashboard",
		prefix + " Git dashboard and Unknown",
		prefix + " Git dashboard",
		valid + " and save",
		valid + "; run tests",
		prefix,
		prefix + " Git dashboard and",
		"Create a dashboard called with tabs Git dashboard and Agent monitor",
	} {
		t.Run(request, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.prefs.Agent = "offline"
			w.attachment = "private notes"
			w.draft.set(request)
			b := &w.mods.builder
			checkLocal := func() {
				t.Helper()
				if w.attachment != "private notes" || w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.parallel.busy() {
					t.Fatal("unexpected dispatch or lost context", w.notice)
				}
				if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 {
					t.Fatal("unexpected registration or write", err)
				}
			}
			keyboard(w, tcell.KeyEnter)
			if !w.localDashboardRequest(request) {
				t.Error("starter tab creation could escape local routing")
			}
			checkLocal()
			if request != valid {
				if w.menu != "" || w.draft.text() != request || w.notice == "" || strings.Contains(w.notice, "Choose an agent") || strings.Contains(w.notice, "Select an agent") || b.history.Revision() != 0 {
					t.Fatal("expected local guidance and original request without partial preview", w.menu, w.notice)
				}
				return
			}
			check := func(revision uint64, want mod.Manifest) {
				t.Helper()
				if w.menu != builderMenu || b.original != nil || b.history.Revision() != revision || w.draft.text() != "" || !reflect.DeepEqual(b.preview.entry.Manifest, want) {
					t.Fatalf("expected Ops preview at revision %d, got %d %s %s", revision, b.history.Revision(), w.menu, w.notice)
				}
				checkLocal()
			}
			check(2, combined)
			keyboard(w, tcell.KeyCtrlZ)
			check(3, initial)
			keyboard(w, tcell.KeyCtrlY)
			check(4, combined)
			keyboard(w, tcell.KeyCtrlS)
			if w.menu != wizardMenu || w.mods.wizard.step != 5 {
				t.Fatal("expected save review", w.menu, w.notice)
			}
			review := w.mods.wizard.manifest()
			if review.ID != "ops" || review.Title != "Ops" || !reflect.DeepEqual(review.View, combined.View) {
				t.Fatal("save review changed name or tabs")
			}
			checkLocal()
		})
	}
}
