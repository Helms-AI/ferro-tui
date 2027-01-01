package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"testing"
)

func TestBindingRowsNameActivePresentations(t *testing.T) {
	w, e := editDashboardFixture(t, "tools")
	detail := func(label string) string {
		for _, row := range w.bindingOptions() {
			if row.label == label {
				return row.detail
			}
		}
		t.Fatal("missing pane", label)
		return ""
	}
	if got := detail("Tools"); got != e.Title {
		t.Errorf("wanted dashboard title, got %q", got)
	}
	w.mods.entries = nil
	if got := detail("Tools"); got != "Unavailable" {
		t.Errorf("stale dashboard shown as %q", got)
	}
	w.prefs.Panes["tools"] = paneBinding{Disabled: true}
	if got := detail("Tools"); got != "Disabled" {
		t.Error(got)
	}
	if got := detail("Chat"); got != "Built-in" {
		t.Error(got)
	}
	w, e = statusBindingFixture(t)
	w.prefs.Panes = map[string]paneBinding{"status": {Form: e.ID, Path: e.Path}}
	if got := detail("Status"); got != e.Name {
		t.Errorf("wanted form name, got %q", got)
	}
	w.mods.entries = append(w.mods.entries, mod.Entry{Manifest: e.Manifest, Path: "duplicate"})
	if got := detail("Status"); got != "Unavailable" {
		t.Errorf("ambiguous form shown as %q", got)
	}
}
