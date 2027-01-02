package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestLiveMetricProjection(t *testing.T) {
	m, err := mod.ProjectBoardWithTasks("Pulse", []mod.TaskSnapshot{{Title: "private", Status: "Done"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "pulse", "Pulse"
	w, child := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	parent := mod.Entry{Digest: "stable", Manifest: mod.Manifest{ID: "summary", SchemaVersion: 2, View: []mod.Component{{Kind: "metrics", Value: "dashboard:pulse"}, {Kind: "text", Value: "After"}}}}
	var d dashboardView
	draw := func(preview bool) string {
		got := dashboardScreen(t, &d, w, &parent, 36, 12, preview)
		if len(d.links) != 0 || d.selected != "" || strings.Contains(got, "private") || !strings.Contains(got, "After") || parent.Digest != "stable" {
			t.Fatal(got)
		}
		return got
	}
	if got := draw(false); !strings.Contains(got, "Branch") || !strings.Contains(got, "pulse") {
		t.Fatal(got)
	}
	if got := draw(true); strings.Contains(got, "Branch") || !strings.Contains(got, "Preview") {
		t.Fatal(got)
	}
	child.Digest = "changed"
	child.View = []mod.Component{{Kind: "metric", Binding: string(lastTest), Label: "private"}, {Kind: "metrics", Value: "dashboard:summary"}, {Kind: "button", Action: "check"}}
	refresh := func(entries ...mod.Entry) string {
		w.receiveMods(modEvent{done: true, entries: entries})
		return draw(false)
	}
	if got := refresh(child); !strings.Contains(got, lastTest.title()) || strings.Contains(got, "Branch") || strings.Contains(got, "Check project") {
		t.Fatal(got)
	}
	disabled := child
	disabled.Disabled = true
	for _, list := range [][]mod.Entry{{disabled}, {child, child}, nil} {
		if got := refresh(list...); !strings.Contains(got, "Unavailable") || strings.Contains(got, lastTest.title()) {
			t.Fatal(got)
		}
	}
	if got := refresh(child); !strings.Contains(got, lastTest.title()) {
		t.Fatal(got)
	}
	parent.ID = "pulse"
	if got := draw(false); !strings.Contains(got, "Unavailable") || strings.Contains(got, lastTest.title()) {
		t.Fatal(got)
	}
}
