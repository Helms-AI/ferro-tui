package studio

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

// Measure builder rendering during typing, without terminal I/O or provider
// traffic. Each of the 20 retained requests is exactly 4 KiB of valid UTF-8.
func BenchmarkDashboardBuilderTail(b *testing.B) {
	for _, size := range []struct{ cols, rows int }{{40, 14}, {120, 32}} {
		b.Run(fmt.Sprintf("%dx%d", size.cols, size.rows), func(b *testing.B) {
			screen := tcell.NewSimulationScreen("UTF-8")
			if err := screen.Init(); err != nil {
				b.Fatal(err)
			}
			b.Cleanup(screen.Fini)
			screen.SetSize(size.cols, size.rows)
			w := &workspace{prefs: defaults()}
			p := painter{screen, w.prefs.palette(), size.cols, size.rows}
			m, err := mod.Dashboard("Release checks", []mod.Component{{Kind: "metric", Binding: "run.test"}, {Kind: "metric", Binding: "run.build"}})
			if err != nil {
				b.Fatal(err)
			}
			draft := &w.mods.builder
			if err := draft.history.Push(m); err != nil {
				b.Fatal(err)
			}
			draft.preview.update(m)
			const detail = "Keep the build and test metrics side by side. Show the team’s release notes under 概要 and mark completed tasks ✓. "
			for i := 1; i <= 20; i++ {
				request := fmt.Sprintf("Revision %02d — update the dashboard. ", i)
				request += strings.Repeat(detail, (4096-len(request))/len(detail))
				request += strings.Repeat("x", 4096-len(request))
				draft.turns = append(draft.turns, designTurn{request: request, result: "Metrics 1 → 2 · Groups 0 → 1"})
			}
			const input = "Add a link to Paused Mods"
			i := 0
			b.ReportAllocs()
			for b.Loop() {
				i = i%len(input) + 1
				draft.instruction.set(input[:i])
				w.drawBuilder(p)
			}
		})
	}
}
