package studio

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestMetricRollupFromChat(t *testing.T) {
	for _, tc := range []struct {
		name, second string
		valid        bool
	}{
		{"two dashboards", "Team", true},
		{"missing second source", "Absent", false},
		{"same ID via name and ID", "release-pulse", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := func(id, name, binding string) mod.Manifest {
				t.Helper()
				m, err := mod.Dashboard("Private "+name, []mod.Component{{Kind: "metric", Binding: binding, Label: "Private metric"}, {Kind: "text", Value: "Private notes"}, {Kind: "button", Action: "build", Label: "Private action"}})
				if err != nil {
					t.Fatal(err)
				}
				m.ID, m.Name = id, name
				return m
			}
			w, _ := revisionFixture(t, source("release-pulse", "Pulse", "run.build"))
			if err := w.modCatalog().Create(t.TempDir(), source("delivery-team", "Team", "run.test")); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
			if err != nil || len(entries) != 2 {
				t.Fatal("expected two registered dashboards", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: w.agents})
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.prefs.ModDirectory = t.TempDir()
			w.attachment = "private selection"
			request := "Build a dashboard with live metrics from dashboards Pulse and " + tc.second
			w.draft.set(request)
			w.submit()
			b := &w.mods.builder
			if tc.valid {
				expected := []mod.Component{{Kind: "metrics", Value: "dashboard:release-pulse"}, {Kind: "metrics", Value: "dashboard:delivery-team"}}
				if w.menu != builderMenu || b.stage != builderChat || b.history.Revision() != 1 || !reflect.DeepEqual(b.preview.entry.View, expected) || w.draft.text() != "" {
					t.Errorf("expected one preview with stable references in request order, got %v, %s", b.preview.entry.View, w.notice)
				}
				raw, err := json.Marshal(b.preview.entry.Manifest)
				if err != nil || strings.Contains(string(raw), "Private") || len(b.preview.entry.Commands) != 1 || b.preview.entry.Commands[0].Action != "render" {
					t.Error("source data or actions entered preview", err)
				}
			} else if w.menu != "" || w.draft.text() != request || w.notice == "" || strings.Contains(w.notice, "Choose an agent") || b.history.Revision() != 0 {
				t.Error("invalid request must stay editable with a local diagnostic", w.menu, w.notice)
			}
			if w.attachment != "private selection" || b.request.Prompt != "" || b.replies != nil || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 {
				t.Error("request exposed context or staged remote work")
			}
			if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 2 || !entries[0].Current() || !entries[1].Current() {
				t.Error("request changed saved Mods", err)
			}
		})
	}
}
