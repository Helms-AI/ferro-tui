package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestLibrarySearchBehavior(t *testing.T) {
	for _, menu := range []string{dashboardLibrary, workflowLibrary} {
		t.Run(menu, func(t *testing.T) {
			w := fixture(t)
			w.menuAt(menu)
			refs := []libraryRef{
				{name: "Équipe Tokyo", id: "alpha-01", path: "private/path"},
				{name: "東京 QA", id: "tokyo-02", digest: "private-digest"},
				{name: "Équipe Tokyo", id: "beta-03"},
				{name: "Straße", id: "gate-04"},
			}
			w.mods.library = slices.Clone(refs)
			s := composerScreen(t, 40, 14)
			action := "Enter Manage"
			if menu == workflowLibrary {
				action = "Enter Open"
			}
			for _, query := range []string{"", "éQUIPE", "東京", "ALPHA-01", "Tokyo BETA", "QA tokyo-", "STRASSE", "straße", "private", "missing", "", "éQUIPE", "ALPHA-01"} {
				keyboard(w, tcell.KeyCtrlU)
				typeText(w, query)
				var expected []libraryRef
				for _, ref := range refs {
					if strings.Contains(strings.ToLower(ref.name+" "+ref.id), strings.ToLower(query)) {
						expected = append(expected, ref)
					}
				}
				for range 2 {
					rows := w.options()
					if len(rows) != len(expected) {
						t.Fatalf("query %q: got %d options, want %d", query, len(rows), len(expected))
					}
					for i, ref := range expected {
						if rows[i].label != ref.name || rows[i].detail != ref.id {
							t.Fatalf("query %q: wrong option %d: %q %q", query, i, rows[i].label, rows[i].detail)
						}
					}
				}
				w.paint(s)
				shown := screenText(s)
				if strings.Contains(shown, "No matches") != (len(expected) == 0) || strings.Contains(shown, action) != (len(expected) > 0) {
					t.Fatalf("wrong hints for %q: %s", query, shown)
				}
				if !slices.Equal(w.mods.library, refs) {
					t.Fatal("search changed frozen snapshot")
				}
			}
		})
	}
}

func TestLibrarySearchSnapshotAndMenuIdentity(t *testing.T) {
	for _, menu := range []string{workflowLibrary, dashboardLibrary} {
		t.Run(menu, func(t *testing.T) {
			w := fixture(t)
			w.menuAt(menu)
			w.mods.library = []libraryRef{{name: "Original", id: "match-old"}, {name: "Other", id: "other"}}
			w.query.set("match")
			old := w.options()
			if len(old) != 1 {
				t.Fatal("missing original result")
			}
			oldChoose := old[0].choose
			refs := []libraryRef{{name: "Other", id: "other"}, {name: "Replacement", id: "match-new"}}
			w.mods.library = refs
			rows := w.options()
			if len(rows) != 1 || rows[0].detail != "match-new" {
				t.Fatal("equal-length snapshot retained original result")
			}
			w.notice = "unchanged"
			oldChoose()
			if w.menu != menu || w.notice != "unchanged" {
				t.Fatal("obsolete snapshot callback activated")
			}
			previous := rows[0].choose
			next, action, notice := workflowLibrary, "Enter Open", "Workflow changed"
			if menu == workflowLibrary {
				next, action, notice = dashboardLibrary, "Enter Manage", "Dashboard changed"
			}
			w.menuAt(next)
			w.mods.library = refs
			w.query.set("match")
			rows = w.options()
			if len(rows) != 1 || rows[0].detail != "match-new" || !strings.Contains(w.footer(40), action) {
				t.Fatal("wrong result after switching library")
			}
			w.notice = "unchanged"
			previous()
			if w.menu != next || w.notice != "unchanged" {
				t.Fatal("callback crossed library menus")
			}
			// Synthetic entries have no backing registration. The live callback must
			// reach the new menu's stale-entry guard, not the previous menu's action.
			rows[0].choose()
			if !strings.Contains(w.notice, notice) {
				t.Fatal("wrong callback after switching library", w.notice)
			}
		})
	}
}
