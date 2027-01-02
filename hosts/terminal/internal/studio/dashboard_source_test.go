package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

func TestVerifiedDashboardSourceInBuilder(t *testing.T) {
	w, e := copyIntentSource(t)
	other := e
	other.ID, other.Name, other.Path = "alias", e.ID, "elsewhere"
	w.mods.entries = append(w.mods.entries, other)
	w.menuAt(builderMenu)
	w.mods.builder.instruction.set("pending edit")
	w.notice = "existing notice"
	for _, query := range []string{e.ID, strings.ToUpper(e.Name)} {
		found, err := w.verifiedDashboardSource(query)
		if err != nil || found == nil || found.Path != e.Path || found.Digest != e.Digest || w.notice != "existing notice" || w.menu != builderMenu || w.mods.builder.instruction.text() != "pending edit" {
			t.Fatalf("lookup %q changed the builder or failed: %v", query, err)
		}
	}
}

func TestVerifiedDashboardSourceRejections(t *testing.T) {
	for _, tc := range []string{"missing", "disabled", "form", "duplicate name", "duplicate ID", "unsupported", "stale"} {
		t.Run(tc, func(t *testing.T) {
			w, e := offlineRevisionFixture(t, "chat")
			query := e.Name
			switch tc {
			case "missing":
				query = "unregistered"
			case "disabled":
				w.mods.entries[0].Disabled = true
			case "form":
				w, e = withMod(t, previewExample(), nil)
				query = e.ID
			case "duplicate name", "duplicate ID":
				other := e
				other.Path = "elsewhere"
				if tc == "duplicate name" {
					other.ID = "other"
					other.Name = strings.ToUpper(e.Name)
				} else {
					other.Name = "Other"
				}
				w.mods.entries = append(w.mods.entries, other)
			case "unsupported":
				w.agents = []agent.Provider{{ID: "codex"}}
				w.prefs.Agent = "codex"
			case "stale":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			w.notice = "prior notice"
			found, err := w.verifiedDashboardSource(query)
			if found != nil || err == nil || err.Error() == "" || w.notice != "prior notice" {
				t.Fatalf("lookup should fail without changing notice: %v, %q", err, w.notice)
			}
		})
	}
}

func TestCopyDashboardRetainsMenuSnapshot(t *testing.T) {
	for _, field := range []string{"digest", "path"} {
		w, old := offlineRevisionFixture(t, "mod")
		if field == "digest" {
			old.Digest = "old"
		} else {
			old.Path = "elsewhere"
		}
		if w.copyDashboard(old, "Release") || w.notice != revisionChanged || w.mods.builder.history.Revision() != 0 {
			t.Fatal("stale menu snapshot opened a different dashboard", field, w.notice)
		}
	}
}
