package studio

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestBuilderDashboardCompatibility(t *testing.T) {
	original, err := decodeDashboardDesign(roundTripDashboard)
	if err != nil {
		t.Fatal(err)
	}
	original.ID, original.Name, original.Menu = "pulse", "Pulse", "Team"
	w, e := revisionFixture(t, original)
	if !w.reviseMod(e) {
		t.Fatal(w.notice)
	}
	const instruction = "Add a metric"
	typeText(w, instruction)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if b.stage != builderReview {
		t.Fatal("missing review")
	}
	w.parallel.stream = func(_ context.Context, _ agent.Request, emit func(string)) error {
		emit(requestPulsePrefix)
		emit(`,{"kind":"group","children":[{"kind":"metric","binding":"private-invalid-metric"}]}]}`)
		return nil
	}
	keyboard(w, tcell.KeyEnter)
	select {
	case reply := <-b.replies:
		w.receiveBuilder(reply)
	case <-time.After(3 * time.Second):
		t.Fatal("missing design reply")
	}
	if b.stage != builderChat || b.replies != nil || b.partial != nil || b.history.Revision() != 1 || b.preview.entry.Title != original.Title || b.instruction.text() != instruction || w.confirm != nil || w.busy != "" {
		t.Fatal("failed edit must preserve the original dashboard and instruction without retrying")
	}
	screen := composerScreen(t, 40, 14)
	for _, cols := range []int{40, 84, 128} {
		screen.SetSize(cols, 14)
		w.paint(screen)
		text := screenText(screen)
		if strings.Contains(text, "private-invalid-metric") {
			t.Fatal("provider content reached the diagnostic")
		}
		for _, required := range append([]string{"view[1].children[0].binding", instruction}, mod.DashboardCapabilities().Bindings...) {
			if !strings.Contains(text, required) {
				t.Fatalf("%d columns: missing %q in %s", cols, required, text)
			}
		}
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "Use run.test")
	keyboard(w, tcell.KeyEnter)
	if b.stage != builderReview || b.replies != nil || !strings.Contains(b.request.Prompt, "Use run.test") || strings.Contains(b.request.Prompt, "private-invalid-metric") {
		t.Fatal("retry must require review and exclude rejected output")
	}
	keyboard(w, tcell.KeyEscape)
	w.paint(screen)
	if strings.Contains(screenText(screen), "view[1].children[0].binding") {
		t.Fatal("stale compatibility diagnosis on new review")
	}
}
