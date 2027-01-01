package studio

import (
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func statusBindingFixture(t *testing.T) (*workspace, mod.Entry) {
	t.Helper()
	w, e := withMod(t, previewExample(), nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "status"}, 0
	w.menuAt("Pane bindings")
	return w, e
}

func TestPaneBindingForm(t *testing.T) {
	w, e := statusBindingFixture(t)
	for _, kind := range []string{"tools", "chat", "review", "agent", "panel"} {
		if got := w.choicesForPane(kind); len(got) != 2 {
			t.Fatalf("form offered on %s", kind)
		}
	}
	manageOption(t, w, "Status")
	manageOption(t, w, e.Name)
	b := w.binding(w.active())
	if !b.active() || b.Form != e.ID || b.Path != e.Path || b.description() != e.ID || w.active().Pane != "status" || w.boundDashboard(w.active()) != nil {
		t.Fatal("wrong binding", b)
	}
	prefs, err := loadSettings(w.config)
	if err != nil {
		t.Fatal(err)
	}
	w.prefs = prefs
	if got := w.boundForm(w.active()); got == nil || got.ID != e.ID || got.Path != e.Path {
		t.Fatal("lost saved binding")
	}
	manageOption(t, w, "Status")
	manageOption(t, w, "Built-in")
	prefs, err = loadSettings(w.config)
	if err != nil || prefs.Panes["status"].active() || w.boundForm(w.active()) != nil || w.active().Pane != "status" {
		t.Fatal("failed to restore original Status", err)
	}
}

func TestPaneBindingFormRejectsStaleChoice(t *testing.T) {
	for _, kind := range []string{"path", "schema", "duplicate", "duplicate path", "changed", "on disk", "hidden", "cli", "unbound", "action", "removed"} {
		t.Run(kind, func(t *testing.T) {
			w, e := statusBindingFixture(t)
			manageOption(t, w, "Status")
			if len(w.options()) != 3 {
				t.Fatal("missing initial choice")
			}
			current := &w.mods.entries[0]
			switch kind {
			case "path":
				current.Path = "elsewhere"
			case "schema":
				current.SchemaVersion = 2
			case "duplicate":
				w.mods.entries = append(w.mods.entries, e)
			case "duplicate path":
				other := e
				other.ID = "other"
				w.mods.entries = append(w.mods.entries, other)
			case "changed":
				current.Digest = "changed"
			case "on disk":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			case "hidden":
				current.Disabled = true
			case "cli":
				current.CLI = true
			case "unbound":
				w.prefs.Agent = "codex"
				scriptedChat(t, w, "no", false)
			case "action":
				current.Commands[0].Action = "exec"
			case "removed":
				w.mods.entries = nil
			}
			w.notice = ""
			manageOption(t, w, e.Name)
			if w.binding(w.active()).active() || w.notice == "" || w.menu != "Bind Status" {
				t.Fatal("stale choice accepted", w.menu, w.notice)
			}
			if kind != "changed" && kind != "on disk" {
				w.prefs.Panes = map[string]paneBinding{"status": {Form: e.ID, Path: e.Path}}
				if w.boundForm(w.active()) != nil {
					t.Fatal("stale binding resolved")
				}
			}
		})
	}
}

func TestPaneBindingFormKinds(t *testing.T) {
	w, e := statusBindingFixture(t)
	b := paneBinding{Form: e.ID, Path: e.Path}
	w.prefs.Panes = map[string]paneBinding{"tools": b, "status": b}
	if w.boundForm(&node{Pane: "tools"}) != nil {
		t.Fatal("non-Status form")
	}
	b.Disabled = true
	w.prefs.Panes["status"] = b
	if w.boundForm(w.active()) != nil {
		t.Fatal("disabled form")
	}
	b.Disabled = false
	b.Dashboard = e.ID
	w.prefs.Panes["status"] = b
	if w.boundForm(w.active()) != nil {
		t.Fatal("mixed binding")
	}
	w.mods.entries[0].SchemaVersion = 2
	if w.boundDashboard(w.active()) != nil {
		t.Fatal("mixed binding resolved as dashboard")
	}
}

func TestPaneBindingFormState(t *testing.T) {
	w, e := statusBindingFixture(t)
	w.prefs.Panes = map[string]paneBinding{"status": {Form: e.ID, Path: e.Path}}
	n := w.active()
	state := &statusFormView{}
	n.local().statusForm = state
	manageOption(t, w, "Status")
	manageOption(t, w, e.Name)
	if n.local().statusForm != state {
		t.Fatal("same binding cleared input")
	}
	manageOption(t, w, "Status")
	manageOption(t, w, "Disabled")
	if n.local().statusForm != nil {
		t.Fatal("disabled binding retained input")
	}
	w.prefs.Panes["status"] = paneBinding{Form: e.ID, Path: e.Path}
	n.local().statusForm = state
	w.mods.entries = nil
	s := composerScreen(t, 40, 14)
	w.drawBound(painter{s, w.prefs.palette(), 40, 14}, rect{0, 0, 40, 14}, n, true)
	if n.local().statusForm != nil {
		t.Fatal("unavailable binding retained input")
	}
}

func TestStatusFormDuplicatePathsRefresh(t *testing.T) {
	w, e := statusBindingFixture(t)
	w.prefs.Panes = map[string]paneBinding{"status": {Form: e.ID, Path: e.Path}}
	other := e
	other.ID = "other"
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e, other}})
	if !w.mods.catalogIndex().duplicatePaths[e.Path] || w.boundForm(w.active()) != nil || w.mods.catalogIndex().byPath[e.Path] != 0 {
		t.Fatal("duplicate should block form but preserve first catalog position")
	}
	other.Path = "other"
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e, other}})
	if w.mods.catalogIndex().duplicatePaths[e.Path] || w.boundForm(w.active()) == nil {
		t.Fatal("duplicate marker outlived rescan")
	}
}
