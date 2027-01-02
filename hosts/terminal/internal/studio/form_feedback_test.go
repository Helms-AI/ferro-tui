package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestStatusReportNarrowFeedback(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Status report", menu: "Mods", kind: 2}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "status"}, 0
	w.prefs.Panes = map[string]paneBinding{"status": {Form: e.ID, Path: e.Path}}
	const cols, rows = 24, 14
	s := composerScreen(t, cols, rows)
	p := painter{s, w.prefs.palette(), cols, rows}
	draw := func() string {
		s.Clear()
		w.drawStatusForm(p, rect{0, 0, cols, rows}, w.active(), &e, true)
		s.Show()
		lines := strings.Split(screenText(s), "\n")
		return strings.Join(strings.Fields(strings.Join(lines[len(e.Fields)+len(e.Commands):], " ")), " ")
	}
	hint := draw()
	if !strings.Contains(hint, "Enter") || !strings.Contains(hint, "Preview") || strings.Contains(hint, "…") {
		t.Errorf("incomplete initial preview hint: %q", hint)
	}
	typeText(w, "Release")
	keyboard(w, tcell.KeyEnter)
	if body := draw(); !strings.Contains(body, "Release") {
		t.Fatal("missing rendered report", body, w.notice)
	}
	e.Digest = "reloaded"
	guidance := draw()
	lower := strings.ToLower(guidance)
	if strings.Count(lower, "changed") != 1 || strings.Count(guidance, "↑") != 1 || strings.Count(guidance, "↓") != 1 || !strings.Contains(guidance, "↑↓") || !strings.Contains(lower, "action") || (!strings.Contains(lower, "select") && !strings.Contains(lower, "choose") && !strings.Contains(lower, "pick")) || strings.Contains(guidance, "…") {
		t.Errorf("expected a single readable action selection warning: %q", guidance)
	}
	if strings.Contains(guidance, "Release") || w.paintedStatusForm(w.active(), &e).result != "" {
		t.Error("stale report survived reload")
	}
}
