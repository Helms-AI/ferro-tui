package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func BenchmarkDraftBriefFrame(b *testing.B) {
	const cols, rows = 80, 24
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		b.Fatal(err)
	}
	b.Cleanup(screen.Fini)
	screen.SetSize(cols, rows)
	p := painter{screen, defaults().palette(), cols, rows}
	r := rect{0, 0, cols, rows}
	m, err := mod.TextWorkflow("Release review", []string{"Owner"})
	if err != nil {
		b.Fatal(err)
	}
	const block = "## Verification\n\n- [ ] Run **integration tests** and inspect the migration logs.\n- [ ] Verify rollback on the staging cluster.\n\n"
	const size = 7 << 10
	const prefix = "# Release review by {owner}\n\n"
	m.Template = prefix + strings.Repeat(block, (size-len(prefix)+len(block)-1)/len(block))[:size-len(prefix)]
	m.ReviewQuestion = "Which **release blockers** should we verify before deployment?"
	var preview draftPreview
	preview.update(m)
	if preview.form == nil {
		b.Fatal("invalid preview")
	}
	preview.form.fields["owner"].set("Morgan!")
	preview.draw(p, r, true)
	if len(preview.form.result) != size {
		b.Fatalf("expected 7 KiB brief, got %d bytes", len(preview.form.result))
	}
	b.ReportAllocs()
	for b.Loop() {
		preview.scroll = (preview.scroll + 1) % 100
		preview.draw(p, r, true)
	}
}
