package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestPaneBindingRecovery(t *testing.T) {
	p := newPointerTest(t, "Tools")
	w := p.workspace
	choose := func(name string) {
		t.Helper()
		for _, opt := range w.options() {
			if opt.label == name {
				opt.choose()
				return
			}
		}
		t.Fatal("missing", name)
	}
	w.menuAt("Settings")
	choose("Pane bindings")
	choose("Tools")
	choose("Disabled")
	if w.active().Pane != "tools" {
		t.Fatal("binding replaced saved identity")
	}
	w.menuAt("")
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Tools disabled") {
		t.Fatal("missing disabled pane")
	}
	keyboard(w, tcell.KeyDown)
	if w.tool != 0 {
		t.Fatal("hidden tools received input")
	}
	prefs, err := loadSettings(w.config)
	if err != nil {
		t.Fatal(err)
	}
	w.prefs = prefs
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Tools disabled") {
		t.Fatal("lost binding after reload")
	}
	w.menuAt("Settings")
	choose("Pane bindings")
	choose("Tools")
	choose("Built-in")
	w.menuAt("")
	keyboard(w, tcell.KeyDown)
	if w.tool != 1 {
		t.Fatal("did not restore tool selection")
	}
}

func TestPaneBindingSwap(t *testing.T) {
	p := newPointerTest(t, "Tools")
	w := p.workspace
	m, err := decodeDashboardDesign(roundTripDashboard)
	if err != nil {
		t.Fatal(err)
	}
	catalog, e := withMod(t, m, nil)
	t.Cleanup(catalog.mods.stop)
	w.mods.entries = []mod.Entry{e}
	w.reconcileForm(e)
	w.menuAt("Settings")
	for _, name := range []string{"Pane bindings", "Tools", "Project Pulse"} {
		found := false
		for _, opt := range w.options() {
			if opt.label == name {
				opt.choose()
				found = true
				break
			}
		}
		if !found {
			t.Fatal("missing", name)
		}
	}
	w.menuAt("")
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Project Pulse") || w.active().Pane != "tools" {
		t.Fatal("binding not resolved")
	}
	keyboard(w, tcell.KeyDown)
	if w.tool != 0 {
		t.Fatal("hidden action selected")
	}
	w.mods.entries[0].Path = "other"
	if w.boundDashboard(w.active()) != nil {
		t.Fatal("different dashboard inherited binding")
	}
	w.mods.entries[0].Path = e.Path
	w.mods.entries[0].Disabled = true
	p.paint(p.screen)
	if strings.Contains(screenText(p.screen), "Project Pulse") || !strings.Contains(screenText(p.screen), "unavailable") {
		t.Fatal("missing fallback")
	}
}
