package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestAgentLinkDiscovery(t *testing.T) {
	for _, tc := range []struct{ label, id string }{
		{"Agent activity", "agents.status"},
		{"Ask agents", "agents.ask"},
		{"Project tasks", "tasks.local"},
		{"Open tasks", "tasks.open"},
		{"Active tasks", "tasks.active"},
		{"Pending tasks", "tasks.pending"},
		{"Completed tasks", "tasks.completed"},
		{"Search tables", "tables.local"},
		{"Project files", "project.files"},
		{"Preview theme", "themes.preview"},
		{"Saved layouts", "layouts.saved"},
	} {
		request := "Build a dashboard with a link to " + tc.label + "."
		if _, matched, err := parseTableSearch(request); matched || err != nil {
			t.Fatalf("table browser claimed %q", request)
		}
		t.Run(tc.id+"/prompt", func(t *testing.T) {
			prompt, err := dashboardPrompt(request, nil)
			if err != nil || !strings.Contains(prompt, `{"kind":"navigate","value":"`+tc.id+`"}`) {
				t.Fatal("missing host link in provider instructions", err)
			}
		})
		for _, route := range []string{"chat", "guide", "tab"} {
			t.Run(tc.id+"/"+route, func(t *testing.T) {
				w, _ := templatePreviewFixture(t)
				w.layout, w.focus = node{Pane: "chat"}, 0
				w.attachment = "private note"
				if route == "chat" {
					w.draft.set(request)
				} else {
					w.draft.set("/mod capabilities")
					w.submit()
					typeText(w, tc.label)
					rows := w.options()
					if tc.id == "agents.status" {
						if len(rows) != 2 || rows[0].detail != "agents.activity" {
							t.Fatal("expected separate activity metric and link")
						}
						keyboard(w, tcell.KeyDown)
					}
					if w.choice >= len(rows) || rows[w.choice].label != "Link · "+tc.label || rows[w.choice].detail != tc.id {
						t.Fatal("missing navigation example")
					}
					if route == "tab" {
						keyboard(w, tcell.KeyTab)
					} else {
						keyboard(w, tcell.KeyEnter)
					}
				}
				if route != "tab" {
					if w.draft.text() != request || !w.localDashboardRequest(request) {
						t.Fatal("missing local link request")
					}
					keyboard(w, tcell.KeyEnter)
				}
				b := &w.mods.builder
				view := b.preview.entry.View
				if w.menu != builderMenu || len(view) != 1 || view[0].Kind != "navigate" || view[0].Value != tc.id {
					t.Fatal("missing link preview", w.notice)
				}
				if w.attachment != "private note" || w.busy != "" || w.confirm != nil || w.parallel.threads != nil || len(w.history) != 0 || b.request.Prompt != "" || b.replies != nil {
					t.Fatal("link preview dispatched or consumed context")
				}
			})
		}
		t.Run(tc.id+"/edit", func(t *testing.T) {
			w, e := offlineRevisionFixture(t, "chat")
			w.draft.set("Edit dashboard Quality: Add a link to " + tc.label)
			w.submit()
			b := &w.mods.builder
			view := b.preview.entry.View
			if len(view) != 2 || view[1].Kind != "navigate" || view[1].Value != tc.id {
				t.Fatal("missing local edit", w.notice)
			}
			typeText(w, "Remove the link to "+tc.label)
			keyboard(w, tcell.KeyEnter)
			if len(b.preview.entry.View) != 1 || b.history.Revision() != 3 || !e.Current() || b.request.Prompt != "" || w.confirm != nil {
				t.Fatal("local removal failed", w.notice)
			}
		})
	}
}
