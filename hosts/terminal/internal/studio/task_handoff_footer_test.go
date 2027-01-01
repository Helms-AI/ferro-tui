package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestHandoffFooter(t *testing.T) {
	w := taskShortcutFixture(t)
	for _, offline := range []bool{false, true} {
		if offline {
			w.agents = nil
		}
		for _, cols := range []int{40, 52, 62, 80, 110} {
			hint := w.footer(cols)
			if !strings.Contains(hint, "^R Handoff") || strings.Contains(hint, "^K Ask") == offline || width(hint) > cols-2 {
				t.Errorf("width %d offline %v %q", cols, offline, hint)
			}
		}
	}
	typeText(w, "no results")
	if strings.Contains(w.footer(80), "Handoff") {
		t.Fatal("offered empty handoff")
	}
}

func TestWorkflowHandoffFooter(t *testing.T) {
	w := taskShortcutFixture(t)
	if strings.Contains(w.footer(100), "^O Workflow") {
		t.Fatal("offered workflow without saved forms")
	}
	form, err := mod.TextWorkflow("Release", []string{"Owner"})
	if err != nil {
		t.Fatal(err)
	}
	form.ID, form.Name = "release", "Release"
	if err := w.modCatalog().Create(t.TempDir(), form); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: w.agents})
	if w.menu != taskListMenu || len(w.workflowSnapshot()) != 1 {
		t.Fatal("expected a saved workflow and open task list")
	}
	check := func(offline bool) {
		t.Helper()
		for cols := 40; cols <= 110; cols++ {
			hint := w.footer(cols)
			if width(hint) > cols-2 || !strings.Contains(hint, "Esc") || !strings.Contains(hint, "^R Handoff") || !strings.Contains(hint, "^O Workflow") || strings.Contains(hint, "^K Ask") == offline || !offline && cols >= 52 && !strings.Contains(hint, "^L Plan") {
				t.Fatalf("width %d offline %v %q", cols, offline, hint)
			}
		}
	}
	check(false)
	typeText(w, "no results")
	if strings.Contains(w.footer(100), "^O Workflow") {
		t.Fatal("offered workflow with no tasks")
	}
	keyboard(w, tcell.KeyCtrlU)
	keyboard(w, tcell.KeyCtrlT)
	typeText(w, "no results")
	if w.mods.taskTarget.marks == 0 || len(w.options()) != 0 {
		t.Fatal("expected a hidden marked task")
	}
	check(false)
	w.agents = nil
	w.prefs.Agent = "offline"
	check(true)
}
