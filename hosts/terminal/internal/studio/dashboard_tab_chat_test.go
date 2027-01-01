package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestDashboardTabComposition(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Build a Git dashboard")
	w.submit()
	b := &w.mods.builder
	keyboard(w, tcell.KeyTab)
	typeText(w, "Add Agent monitor as a tab")
	keyboard(w, tcell.KeyEnter)
	if b.history.Revision() != 2 || len(b.preview.entry.View) != 1 || b.preview.entry.View[0].Kind != "tabs" {
		t.Fatal(b.turns, w.notice)
	}
	s := composerScreen(t, 120, 28)
	w.paint(s)
	if !strings.Contains(screenText(s), "Agent requests") {
		t.Fatal(screenText(s))
	}
	typeText(w, "Add Test monitor as a tab")
	keyboard(w, tcell.KeyEnter)
	w.paint(s)
	if b.history.Revision() != 3 || len(b.preview.entry.View[0].Children) != 3 || !strings.Contains(screenText(s), "Open Runs") {
		t.Fatal(screenText(s))
	}
	keyboard(w, tcell.KeyCtrlZ)
	if len(b.preview.entry.View[0].Children) != 2 {
		t.Fatal("undo failed")
	}
	keyboard(w, tcell.KeyCtrlY)
	if len(b.preview.entry.View[0].Children) != 3 || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) > 0 || b.request.Prompt != "" {
		t.Fatal("redo dispatched")
	}
}

func TestDashboardTabSources(t *testing.T) {
	for _, mode := range []string{"saved", "pack", "self", "missing"} {
		t.Run(mode, func(t *testing.T) {
			w, e := offlineRevisionFixture(t, "chat")
			w.draft.set("Build a Git dashboard")
			w.submit()
			b := &w.mods.builder
			keyboard(w, tcell.KeyTab)
			req := "Add saved dashboard Quality as a tab"
			switch mode {
			case "pack":
				var err error
				b.sections, err = mod.NewDashboardSections([]mod.Manifest{e.Manifest})
				if err != nil {
					t.Fatal(err)
				}
				req = "Add pack template Build status as a tab"
			case "self":
				b.original = &e
			case "missing":
				req = "Add saved dashboard Missing as a tab"
			}
			typeText(w, req)
			keyboard(w, tcell.KeyEnter)
			if mode == "self" || mode == "missing" {
				if b.history.Revision() != 1 || b.instruction.text() != req || w.notice == "" {
					t.Fatal(w.notice)
				}
			} else if b.history.Revision() != 2 || b.preview.entry.View[0].Children[1].Label != "Build status" {
				t.Fatal(b.turns, w.notice)
			}
			if w.confirm != nil || !e.Current() || w.busy != "" || b.request.Prompt != "" {
				t.Fatal("changed source")
			}
		})
	}
}
