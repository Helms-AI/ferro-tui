package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardStarterSaved(t *testing.T) {
	const request = "Create a dashboard called My desk from a template"
	for _, mode := range []string{"fresh", "changed source", "changed draft"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.Dashboard("Weekly metrics", []mod.Component{
				{Kind: "group", Label: "Planning", Children: []mod.Component{{Kind: "navigate", Value: "layouts.saved"}}},
			})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name, m.Menu, m.OpenKey = "team-desk-42", "Planning desk", "Team", "3"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			w.prefs.ModDirectory = t.TempDir()
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.attachment, w.attachmentName = "private notes", "notes.txt"
			w.draft.set(request)
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Choose dashboard template" || !w.localDashboardRequest(request) {
				t.Fatal("expected local dashboard template picker", w.menu, w.notice)
			}
			templates, err := mod.DashboardTemplates()
			if err != nil {
				t.Fatal(err)
			}
			rows := w.options()
			for _, template := range templates {
				found := false
				for _, row := range rows {
					if strings.Contains(row.label, template.Title) {
						found = true
						break
					}
				}
				if !found {
					t.Fatal("missing built-in template", template.Title)
				}
			}
			typeText(w, e.ID)
			if filtered := w.options(); len(filtered) != 1 || !strings.Contains(filtered[0].label, e.Name) || filtered[0].detail != "Saved · "+e.ID {
				t.Fatal("expected one saved dashboard by ID", w.menu, w.notice)
			}
			expected, draft := e.Source, request
			switch mode {
			case "changed source":
				expected += " "
				if err := os.WriteFile(e.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			case "changed draft":
				draft = "new unrelated draft"
				w.draft.set(draft)
			}
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if mode == "fresh" {
				want, err := mod.Dashboard("My desk", e.View)
				got, ok := b.history.Current()
				if err != nil || !ok || w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(b.preview.entry.Manifest, want) || w.draft.text() != "" {
					t.Fatal("expected fresh My desk preview without source identity, menu or shortcut", w.menu, w.notice, err)
				}
				b.preview.entry.View[0].Children[0].Value = "themes.preview"
				if w.modNamed(e.ID).View[0].Children[0].Value != "layouts.saved" {
					t.Fatal("preview aliases registered source")
				}
			} else if w.menu == builderMenu || b.history.Revision() != 0 || w.notice == "" || w.draft.text() != draft {
				t.Fatal("stale selection created a fallback or lost draft", w.menu, w.notice)
			}
			files, err := os.ReadDir(w.prefs.ModDirectory)
			if err != nil || len(files) != 0 || string(mustRead(t, e.Path)) != expected || len(w.mods.entries) != 1 || w.attachment != "private notes" || w.attachmentName != "notes.txt" || w.confirm != nil || w.busy != "" || w.parallel.busy() || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
				t.Fatal("template selection wrote, consumed context or dispatched work", err, w.notice)
			}
		})
	}
}
