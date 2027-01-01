package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestManageDashboardDependencies(t *testing.T) {
	for _, label := range []string{"Find uses", "Unregister"} {
		w := sharedMetricHealthFixture(t)
		w.mods.path = w.modNamed("pulse").Path
		w.menuAt(modDetailMenu)
		found := false
		for _, row := range w.modActions() {
			if row.label == label {
				row.choose()
				found = true
				break
			}
		}
		if !found {
			t.Fatal("missing action", label)
		}
		if label == "Find uses" {
			if w.menu != "Used by dashboards" || len(w.mods.library) != 4 || w.mods.library[0].id != "before" || w.mods.library[1].id != "pulse" || w.mods.library[2].id != "after" || w.mods.library[3].id != "mixed" {
				t.Fatal(w.menu, w.mods.library)
			}
		} else {
			if w.confirm == nil || !strings.Contains(w.question, "Available dashboards · before") || !strings.Contains(w.question, "Files will stay on disk") {
				t.Fatal(w.question)
			}
			keyboard(w, tcell.KeyEscape)
			if w.confirm != nil || w.modNamed("pulse") == nil {
				t.Fatal("unregistered on cancel")
			}
		}
	}
}
