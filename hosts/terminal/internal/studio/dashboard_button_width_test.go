package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardButtonRequiresReadableAction(t *testing.T) {
	for _, action := range mod.DashboardCapabilities().Actions {
		t.Run(action, func(t *testing.T) {
			w := &workspace{commands: spec.Actions, ready: map[string]bool{action: true}}
			e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{{Kind: "button", Action: action, Label: "Alias"}}}}
			var d dashboardView
			label, _ := mod.DashboardActionLabel(mod.DashboardActionID(action))
			// Reserve the focus column on the left and the scroll column on the right.
			exact := width("↵ "+label) + 2
			for _, cols := range []int{40, exact, exact - 1, 3, exact, 40} {
				text := dashboardScreen(t, &d, w, e, cols, 12, false)
				want := ""
				if cols >= exact {
					want = action
					if !strings.Contains(text, "↵ "+label) {
						t.Errorf("%d columns: missing full action %q in %q", cols, label, text)
					}
				} else if d.selection() >= 0 {
					t.Errorf("%d columns: unreadable action remained selected in %q", cols, text)
				}
				if got := dashboardKey(&d, tcell.KeyEnter); got != want {
					t.Errorf("%d columns: Enter returned %q, want %q", cols, got, want)
				}
				if got := d.click(1, 0); got != want {
					t.Errorf("%d columns: click returned %q, want %q", cols, got, want)
				}
			}
		})
	}
}

func TestDashboardButtonWrapsInactiveLabel(t *testing.T) {
	w := &workspace{commands: spec.Actions, ready: map[string]bool{}}
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{{Kind: "button", Action: "check"}, {Kind: "text", Value: "Next row"}}}}
	var d dashboardView
	for _, state := range []string{"Preview", "Unavailable"} {
		preview := state == "Preview"
		w.ready["check"] = preview
		text := dashboardScreen(t, &d, w, e, 17, 6, preview)
		normalized := strings.Join(strings.Fields(text), " ")
		if !strings.Contains(normalized, "Check project") || !strings.Contains(normalized, state+" Next row") || strings.Contains(text, "…") {
			t.Errorf("missing wrapped %s label or overlapped neighbor: %q", state, text)
		}
		if d.selection() >= 0 || dashboardKey(&d, tcell.KeyEnter) != "" {
			t.Errorf("%s action can be selected", state)
		}
		for row := 0; row < 6; row++ {
			if got := d.click(1, row); got != "" {
				t.Errorf("%s row %d dispatched %s", state, row, got)
			}
		}
	}
}
