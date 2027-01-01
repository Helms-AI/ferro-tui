package studio

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

// Measure moving the selection in an open picker, without history setup,
// provider calls or terminal I/O. Each prompt is 8 KiB of valid UTF-8.
func BenchmarkWorkflowPickerFrame(b *testing.B) {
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
			const detail = "Review the API changes in 東京 and compare the café’s retry behavior.\nCheck error handling and Unicode labels 👩‍💻. "
			const exchanges = 15
			for i := 1; i <= exchanges; i++ {
				prompt := fmt.Sprintf("Change %02d — ", i)
				prompt += strings.Repeat(detail, ((8<<10)-len(prompt))/len(detail))
				prompt += strings.Repeat("x", (8<<10)-len(prompt))
				w.history = append(w.history, turn{who: "You", body: prompt}, turn{who: "Codex", body: "Review complete.", report: &requestReport{state: requestComplete}})
			}
			w.draft.set(reuseConversation)
			w.chooseWorkflowSource()
			if w.menu != workflowMenu || len(w.options()) != exchanges {
				b.Fatal("expected 15 selectable prompts")
			}
			b.ReportAllocs()
			for b.Loop() {
				w.choice = exchanges - 1 - w.choice
				w.drawMenu(p)
			}
		})
	}
}
