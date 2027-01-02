package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardApprovalFreshness(t *testing.T) {
	for _, change := range []string{"unchanged", "tool replaced", "invalid then restored"} {
		t.Run(change, func(t *testing.T) {
			m, err := mod.Dashboard("Review", []mod.Component{{Kind: "button", Action: "test"}})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "review", "Review"
			w, e := withMod(t, m, nil)
			w.bin = t.TempDir()
			write := func(path, content string) {
				t.Helper()
				if err := os.WriteFile(path, []byte(content), 0700); err != nil {
					t.Fatal(err)
				}
			}
			tool := filepath.Join(w.bin, "ferro")
			write(tool, "before")
			w.ready["test"] = true
			w.dashboardAction(&e, "test")
			if w.confirm == nil {
				t.Fatal("missing approval", w.notice)
			}
			scan := func() {
				t.Helper()
				entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				w.receiveMods(modEvent{done: true, entries: entries})
			}
			switch change {
			case "tool replaced":
				write(tool, "replacement")
			case "invalid then restored":
				write(e.Path, "{")
				scan()
				write(e.Path, e.Source)
			}
			scan()
			// Stop before launching even if the freshness check regresses.
			w.busy = "occupied"
			w.confirm()
			if change == "unchanged" {
				if w.notice != "Finish the active task first" {
					t.Fatal(w.notice)
				}
			} else if !strings.Contains(w.notice, "changed") {
				t.Fatalf("stale approval reached launch guard: %s", w.notice)
			}
		})
	}
}
