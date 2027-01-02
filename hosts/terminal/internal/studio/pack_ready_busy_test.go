package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestCombinedPreviewRespectsPendingWork(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	pack, err := mod.LoadDashboardTemplates("../../../../docs/examples/team-dashboards.json")
	if err != nil {
		t.Fatal(err)
	}
	w.openTemplatePack(pack)
	keyboard(w, tcell.KeyTab)
	for cols := 40; cols <= 100; cols++ {
		hint := w.footer(cols)
		if !strings.Contains(hint, "Ctrl+T") || width(hint) > cols-2 {
			t.Fatalf("width %d %q", cols, hint)
		}
	}
	w.busy = "active"
	keyboard(w, tcell.KeyCtrlT)
	if w.menu != templateDetailMenu || w.mods.builder.history.Revision() != 0 || w.busy != "active" || w.notice == "" {
		t.Fatal("lost active work or missing guidance", w.menu, w.notice)
	}
	w.busy = ""
	keyboard(w, tcell.KeyCtrlT)
	if w.menu != builderMenu || w.mods.builder.history.Revision() != 2 {
		t.Fatal("could not retry", w.menu, w.notice)
	}
}
