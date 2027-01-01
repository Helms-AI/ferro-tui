package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

func TestBuiltinOutputSnapshot(t *testing.T) {
	w := workspace{output: "old report"}
	p := painter{palette: defaults().palette()}
	r := rect{0, 0, 80, 5}
	empty := w.outputSnapshot()
	if rows := empty.lines(p, r); empty.title() != "Output" || len(rows) != 1 || rows[0] != (line{"Select a tool and press Enter to see its output.", p.Muted, false}) {
		t.Fatal(empty.title(), rows)
	}
	w.resultName = "Check"
	w.runs.displayed = &runEntry{id: "check", label: "Check"}
	fresh := w.outputSnapshot()
	w.runs.revision++
	stale := w.outputSnapshot()
	w.runs.displayed.label = "Changed"
	w.output = "new report"
	if fresh.title() != "Check" || stale.title() != "Stale · Check" {
		t.Fatal(fresh.title(), stale.title())
	}
	if rows := stale.lines(p, r); len(rows) != 1 || rows[0] != (line{"old report", p.Text, false}) {
		t.Fatal(rows)
	}
}

func TestBuiltinOutputDiagnostics(t *testing.T) {
	screen := composerScreen(t, 60, 8)
	p := painter{screen, defaults().palette(), 60, 8}
	r := rect{1, 1, 50, 5}
	w := workspace{resultName: "Check", output: "Complete report"}
	w.diagnostics = diagnosticList{items: []runner.Diagnostic{
		{File: "main.ferro", Line: 2, Column: 1, Message: "Unknown name"},
		{File: "main.ferro", Line: 3, Column: 4, Message: "Bad declaration"},
	}, selected: 1, page: 9, offset: 12}
	n := &node{Pane: "output"}
	n.local().scroll = 8
	s := w.outputSnapshot()
	w.diagnostics.items[1].Message = "Changed"
	w.diagnostics.selected = 0
	s.drawDiagnostics(p, r, true)
	screen.Show()
	text := screenText(screen)
	for _, want := range []string{"▌", "main.ferro:3:4", "Bad declaration", "2 / 2   r Full output"} {
		if !strings.Contains(text, want) {
			t.Fatal(want, text)
		}
	}
	w.paintOutput(p, r, n, false)
	if w.diagnostics.page != 9 {
		t.Fatal("unfocused diagnostics changed page size")
	}
	w.paintOutput(p, r, n, true)
	if w.diagnostics.page != 2 {
		t.Fatal(w.diagnostics.page)
	}
	w.diagnostics.raw = true
	w.paintOutput(p, r, n, false)
	if w.diagnostics.page != 2 || w.diagnostics.offset != 12 {
		t.Fatal("unfocused raw pane changed scroll state")
	}
	screen.Clear()
	w.paintOutput(p, r, n, true)
	screen.Show()
	text = screenText(screen)
	if !strings.Contains(text, "Complete report") || !strings.Contains(text, "r Diagnostics") || w.diagnostics.page != 4 || w.diagnostics.offset != 0 || n.local().scroll != 8 {
		t.Fatal(text, w.diagnostics, n.local().scroll)
	}
	w.setDiagnostics(nil)
	w.paintOutput(p, r, n, false)
	if n.local().scroll != 0 {
		t.Fatal("plain output did not clamp its own pane offset")
	}
}
