package studio

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestStandaloneFormActionCues(t *testing.T) {
	m := modWizard{name: "Greeting", menu: "Utilities"}.manifest()
	build := mod.Command{ID: "build", Label: "Build", Action: "build"}
	m.Commands = append(m.Commands, build)
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	typeText(w, "Ada")
	check := func(want string) {
		t.Helper()
		for _, cols := range []int{40, 80, 120} {
			hint := w.footer(cols)
			if strings.Contains(hint, "Enter Preview") != (want == "preview") || strings.Contains(hint, "Enter Run") != (want == "run") {
				t.Errorf("expected %s cue at %d columns, got %q", want, cols, hint)
			}
		}
	}
	check("preview")
	keyboard(w, tcell.KeyEnter)
	if !strings.Contains(w.mods.forms[e.ID].result, "Hello, Ada!") {
		t.Fatal("expected a local greeting", w.notice)
	}
	for range m.Fields {
		keyboard(w, tcell.KeyDown)
	}
	check("preview")
	keyboard(w, tcell.KeyDown)
	check("run")
	keyboard(w, tcell.KeyUp)
	check("preview")
	keyboard(w, tcell.KeyUp)
	m.Commands = []mod.Command{build}
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(e.Path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 1 || entries[0].Problem != "" {
		t.Fatal("invalid reloaded form", err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	f := w.mods.forms[e.ID]
	if !f.reselect {
		t.Fatal("removed action must require reselection")
	}
	check("blocked")
	keyboard(w, tcell.KeyEnter)
	if !f.reselect || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 {
		t.Fatal("blocked action was invoked", w.notice)
	}
	keyboard(w, tcell.KeyDown)
	if f.reselect || f.primary.ID != build.ID || f.fields[m.Fields[0].ID].text() != "Ada" {
		t.Fatal("selection or answer lost on reload")
	}
	check("run")
}
