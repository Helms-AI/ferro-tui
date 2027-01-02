package studio

import (
	"os"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestDashboardSnapshotEligibility(t *testing.T) {
	w, e := editDashboardFixture(t, "chat")
	for _, kind := range []string{"disabled", "invalid", "form", "cli", "missing digest", "unbound", "duplicate", "duplicate"} {
		other := e
		other.ID, other.Path = kind, kind
		switch kind {
		case "disabled":
			other.Disabled = true
		case "invalid":
			other.Problem = "paused"
		case "form":
			other.SchemaVersion = 1
		case "cli":
			other.CLI = true
		case "missing digest":
			other.Digest = ""
		case "unbound":
			other.Bindings = nil
		case "duplicate":
			other.Path = t.TempDir()
		}
		w.mods.entries = append(w.mods.entries, other)
	}
	w.menuAt(dashboardLibrary)
	w.mods.library = w.dashboardSnapshot()
	rows := w.dashboardOptions()
	if len(rows) != 1 || rows[0].label != e.Name || rows[0].detail != e.ID {
		t.Fatal("expected only the active dashboard with its exact ID", len(rows))
	}
}

func TestDashboardSnapshotSurvivesInsertion(t *testing.T) {
	w, e := editDashboardFixture(t, "chat")
	w.draft.set("unsent")
	w.attachment = "private"
	w.menuAt(dashboardLibrary)
	w.mods.library = w.dashboardSnapshot()
	other := e.Manifest
	other.ID = "another"
	if err := w.modCatalog().Create(t.TempDir(), other); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
	if err != nil || len(entries) != 2 {
		t.Fatal("expected same-name dashboards", err)
	}
	if entries[0].ID == e.ID {
		entries[0], entries[1] = entries[1], entries[0]
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: w.agents})
	rows := w.dashboardOptions()
	if len(rows) != 1 || rows[0].detail != e.ID || len(w.dashboardSnapshot()) != 2 {
		t.Fatal("live catalog replaced the frozen selection")
	}
	rows[0].choose()
	if w.menu != modDetailMenu || w.mods.path != e.Path || w.draft.text() != "unsent" || w.attachment != "private" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || string(mustRead(t, e.Path)) != e.Source {
		t.Fatal("expected original dashboard management only", w.menu, w.notice)
	}
}

func TestDashboardSnapshotRefusesStaleSelection(t *testing.T) {
	for _, kind := range []string{"missing", "disabled", "duplicate", "unbound", "disk", "digest", "replaced", "closed"} {
		t.Run(kind, func(t *testing.T) {
			w, e := editDashboardFixture(t, "chat")
			w.menuAt(dashboardLibrary)
			w.mods.library = w.dashboardSnapshot()
			rows := w.dashboardOptions()
			if len(rows) != 1 {
				t.Fatal("missing dashboard")
			}
			typeText(w, e.ID)
			screen := composerScreen(t, 40, 14)
			w.paint(screen)
			w.mods.path = "unchanged"
			w.notice = ""
			switch kind {
			case "missing":
				w.mods.entries = nil
			case "disabled":
				if err := w.modCatalog().SetEnabled(e.Path, false); err != nil {
					t.Fatal(err)
				}
			case "duplicate":
				w.mods.entries = append(w.mods.entries, e)
			case "unbound":
				w.mods.entries[0].Bindings = nil
			case "disk":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			case "digest", "replaced":
				if kind == "digest" {
					if err := w.modCatalog().Save(e.Path, e.Digest, e.Source+" "); err != nil {
						t.Fatal(err)
					}
				} else {
					if err := w.modCatalog().Unregister(e.Path); err != nil {
						t.Fatal(err)
					}
					if err := w.modCatalog().Create(t.TempDir(), e.Manifest); err != nil {
						t.Fatal(err)
					}
				}
				entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
				if err != nil || len(entries) != 1 || !entries[0].Current() {
					t.Fatal("expected a live replacement", err)
				}
				w.mods.entries = entries
			case "closed":
				w.mods.library = nil
			}
			switch kind {
			case "closed":
				rows[0].choose()
			case "digest", "duplicate", "missing":
				r := w.menuBox(painter{screen, w.prefs.palette(), 40, 14})
				w.mouse(screen, tcell.NewEventMouse(r.x+1, r.y+4, tcell.Button1, tcell.ModNone))
			default:
				keyboard(w, tcell.KeyEnter)
			}
			if w.mods.path != "unchanged" || w.menu == modDetailMenu || w.confirm != nil || w.busy != "" || kind != "closed" && w.notice == "" {
				t.Fatal("stale selection opened or failed silently", w.menu, w.notice)
			}
		})
	}
}
