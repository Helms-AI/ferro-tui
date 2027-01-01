package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestWorkflowCompositionFlow(t *testing.T) {
	first, err := mod.StarterDraft("Mission planning", "Release")
	if err != nil {
		t.Fatal(err)
	}
	second, err := mod.PullRequestReviewTemplate()
	if err != nil {
		t.Fatal(err)
	}
	const prefix = "Create a workflow called Release using templates"
	const valid = prefix + " Mission planning and Pull request review"
	for _, request := range []string{
		valid,
		prefix,
		prefix + " Mission planning and",
		prefix + " Mission planning and Unknown",
		prefix + " Mission planning and mission-planning",
		prefix + " Mission planning and Git dashboard",
		valid + " and save",
		valid + "; run tests",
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
				t.Error("workflow composition could escape local routing")
			}
			checkLocal()
			if request != valid {
				if w.menu != "" || w.draft.text() != request || w.notice == "" || strings.Contains(w.notice, "Choose an agent") || strings.Contains(w.notice, "Select an agent") || b.history.Revision() != 0 {
					t.Fatal("expected local guidance without partial preview or changed request", w.menu, w.notice)
				}
				return
			}
			combined := b.preview.entry.Manifest
			if w.menu != builderMenu || b.original != nil || b.history.Revision() != 2 || w.draft.text() != "" || combined.Title != "Release" || combined.SchemaVersion != 1 {
				t.Fatal("expected combined Release preview", w.menu, w.notice)
			}
			if len(combined.Fields) != 7 || !reflect.DeepEqual(combined.Fields[:4], first.Fields) || !reflect.DeepEqual(combined.Fields[4:], second.Fields) {
				t.Fatal("expected both sets of fields and choices in starter order")
			}
			_, tail, ok := strings.Cut(combined.Template, first.Template)
			if !ok || !strings.Contains(tail, second.Template) || strings.Contains(combined.Template, w.attachment) {
				t.Fatal("expected original planning and review text in order")
			}
			if len(combined.Commands) != 1 || combined.Commands[0].Action != "render" || combined.Commands[0].Label != "Show workflow" {
				t.Fatal("expected only Show workflow")
			}
			keyboard(w, tcell.KeyCtrlZ)
			if !reflect.DeepEqual(b.preview.entry.Manifest, first) {
				t.Fatal("undo must restore Mission planning renamed Release")
			}
			keyboard(w, tcell.KeyCtrlY)
			if !reflect.DeepEqual(b.preview.entry.Manifest, combined) {
				t.Fatal("redo changed the combined workflow")
			}
			keyboard(w, tcell.KeyCtrlS)
			if w.menu != wizardMenu || w.mods.wizard.step != 5 {
				t.Fatal("expected save review", w.menu, w.notice)
			}
			review := w.mods.wizard.manifest()
			if review.ID != "release" || review.Title != "Release" || review.Template != combined.Template || !reflect.DeepEqual(review.Fields, combined.Fields) || !reflect.DeepEqual(review.Commands, combined.Commands) {
				t.Fatal("save review changed the combined workflow")
			}
			checkLocal()
		})
	}
}
