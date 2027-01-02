package studio

import (
	"slices"
	"testing"
)

func TestDiagnosisReturn(t *testing.T) {
	for _, menu := range []string{linkHealthMenu, dashboardUsageMenu} {
		t.Run(menu, func(t *testing.T) {
			w := sharedMetricHealthFixture(t)
			if menu == linkHealthMenu {
				w.browseBrokenLinks()
			} else {
				w.showDashboardUsage("dashboard:missing")
			}
			w.query.set("i")
			rows := w.libraryResults()
			if len(rows) != 2 || rows[1].detail != "missing-only" {
				t.Fatal("expected two matches", len(rows))
			}
			w.choice = 1
			back := w.captureDiagnosisReturn()
			if back == nil {
				t.Fatal("lost parent menu")
			}
			w.menuAt(diagnosisMenu)
			w.mods.usageTarget = ""
			w.scroll = 4
			w.query.set("unrelated")
			w.modNamed("both").Name = "First item"
			entries := slices.Clone(w.mods.entries)
			last := len(entries) - 1
			entries = append(entries[last:], entries[:last]...)
			// An earlier newly matching row should move the selected identity.
			w.mods.entries = entries
			if !w.restoreDiagnosisReturn(back) || w.menu != menu || w.query.text() != "i" || w.scroll != 0 {
				t.Fatal("lost menu context")
			}
			if menu == dashboardUsageMenu && w.mods.usageTarget != "dashboard:missing" {
				t.Fatal("lost lookup target")
			}
			rows = w.libraryResults()
			if len(rows) != 3 || rows[0].detail != "both" || w.choice != 2 || rows[w.choice].detail != "missing-only" {
				t.Fatal("lost selected dashboard", w.choice, len(rows))
			}
			w.menuAt(diagnosisMenu)
			w.modNamed("missing-only").Disabled = true
			if !w.restoreDiagnosisReturn(back) || w.choice != 0 || len(w.libraryResults()) != 2 || w.libraryResults()[0].detail != "both" {
				t.Fatal("did not fall back after removal")
			}
			w.menuAt(diagnosisMenu)
			w.mods.entries = nil
			if !w.restoreDiagnosisReturn(back) || w.choice != 0 || w.query.text() != "i" || w.libraryMatch() {
				t.Fatal("lost query for empty refreshed menu")
			}
		})
	}
}

func TestDiagnosisReturnUnrelated(t *testing.T) {
	w := sharedMetricHealthFixture(t)
	w.browseSavedDashboards()
	w.query.set("mixed")
	if w.captureDiagnosisReturn() != nil || w.restoreDiagnosisReturn(nil) || w.menu != dashboardLibrary || w.query.text() != "mixed" {
		t.Fatal("interfered with unrelated menu")
	}
}
