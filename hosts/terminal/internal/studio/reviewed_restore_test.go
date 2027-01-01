package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestReviewedRestore(t *testing.T) {
	for _, scenario := range []string{"cancel", "changed predecessor"} {
		t.Run(scenario, func(t *testing.T) {
			m := modWizard{name: "Greeting", menu: "Utilities"}.manifest()
			m.Template = "private template A " + m.Template
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			scan := func(source string) {
				t.Helper()
				if err := os.WriteFile(e.Path, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
				entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
				if err != nil || len(entries) != 1 || entries[0].Problem != "" || entries[0].Source != source || !entries[0].CanRestore {
					t.Fatal("missing predecessor", err)
				}
				w.receiveMods(modEvent{done: true, entries: entries})
			}
			current := strings.Replace(e.Source, "private template A", "private template B", 1)
			scan(current)
			keyboard(w, tcell.KeyF9)
			manageOption(t, w, "Manage Greeting")
			manageOption(t, w, "Restore previous version")
			if w.confirm == nil {
				t.Fatal("missing confirmation")
			}
			if !strings.Contains(w.question, "whole file") || !strings.Contains(w.question, "Chat access") || strings.Contains(w.question, "private template") {
				t.Error("review must explain whole file and Chat access without exposing template text")
			}
			if scenario == "cancel" {
				typeText(w, "n")
			} else {
				// B is byte-identical to the reviewed file but now has predecessor C instead of A.
				scan(strings.Replace(e.Source, "private template A", "private template C", 1))
				scan(current)
				if w.confirm == nil {
					t.Fatal("lost pending confirmation before decision")
				}
				w.notice = ""
				typeText(w, "y")
				if !strings.Contains(strings.ToLower(w.notice), "changed") || strings.Contains(w.notice, "private template") {
					t.Error("expected a safe notice explaining why the reviewed restore was rejected")
				}
			}
			if string(mustRead(t, e.Path)) != current {
				t.Fatal("restore wrote an unapproved predecessor")
			}
			if w.confirm != nil || w.mods.events != nil {
				t.Fatal("restore left pending work")
			}
		})
	}
}
