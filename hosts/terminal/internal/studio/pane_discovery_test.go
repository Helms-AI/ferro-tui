package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestPaneAvailability(t *testing.T) {
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "codex"}, {ID: "claude"}}
	w.prefs.Agent = "codex"
	check := func(kind, want string, count int) {
		t.Helper()
		slot, ok := contribution(kind)
		if !ok {
			t.Fatal("missing slot", kind)
		}
		if got := w.paneAvailability(slot); got != want {
			t.Errorf("%s got %q; want %q", kind, got, want)
		}
		rows, _ := w.paneChoices(kind, paneBinding{})
		if len(rows) != count+2 {
			t.Fatal("picker disagrees", kind, len(rows))
		}
	}
	const empty = "No matches · F9 to add"
	check("status", empty, 0)
	entry := func(id string, version int) mod.Entry {
		m := modWizard{name: id, menu: "Mods"}.manifest()
		if version == 2 {
			var err error
			m, err = decodeDashboardDesign(roundTripDashboard)
			if err != nil {
				t.Fatal(err)
			}
			m.ID = id
		}
		return mod.Entry{Manifest: m, Path: "unregistered/" + id, Digest: id, Bindings: []mod.Binding{{Provider: "codex"}}}
	}
	a, b, f := entry("pulse", 2), entry("git", 2), entry("note", 1)
	a.Bindings = append(a.Bindings, mod.Binding{Provider: "claude"})
	refresh := func(entries ...mod.Entry) { w.receiveMods(modEvent{done: true, entries: entries, providers: w.agents}) }
	refresh(a, b, f)
	check("status", "2 dashboards · 1 form", 3)
	check("tools", "2 dashboards", 2)
	w.prefs.Agent = "claude"
	check("status", "1 dashboard", 1)
	w.prefs.Agent = "codex"
	check("status", "2 dashboards · 1 form", 3)
	b.Disabled = true
	refresh(entry("survey", 1), b, f)
	check("status", "2 forms", 2)
	check("tools", empty, 0)
	refresh()
	check("status", empty, 0)
}

func TestPaneAvailabilitySkipsIneligible(t *testing.T) {
	w := fixture(t)
	w.prefs.Agent = "offline"
	for _, name := range []string{"valid", "disabled", "broken", "cli", "no digest", "no path", "commands", "duplicate", "path"} {
		e := mod.Entry{Manifest: modWizard{name: name, menu: "Mods"}.manifest(), Path: name, Digest: "digest"}
		switch name {
		case "disabled":
			e.Disabled = true
		case "broken":
			e.Problem = "invalid"
		case "cli":
			e.CLI = true
		case "no digest":
			e.Digest = ""
		case "no path":
			e.Path = ""
		case "commands":
			e.Commands[0].Action = "test"
		case "duplicate":
			other := e
			other.Path = "alternate"
			w.mods.entries = append(w.mods.entries, other)
		case "path":
			other := e
			other.ID = "alternate"
			w.mods.entries = append(w.mods.entries, other)
		}
		w.mods.entries = append(w.mods.entries, e)
	}
	slot, _ := contribution("status")
	if got := w.paneAvailability(slot); got != "1 form" {
		t.Fatal("wrong eligible count", got)
	}
}
