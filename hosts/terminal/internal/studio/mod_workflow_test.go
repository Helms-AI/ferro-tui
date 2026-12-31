package studio

import (
	"encoding/json"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestModChatWizard(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	typeText(w, "Create a mod called Welcome")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Create Mod" || w.busy != "" || w.query.text() != "Welcome" {
		t.Fatal("expected a local wizard with prefilled name", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	folder := filepath.Join(t.TempDir(), "my mod")
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, folder)
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "Utilities")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Create Mod") || !strings.Contains(screenText(p.screen), "Utilities") {
		t.Fatal(screenText(p.screen))
	}
	if _, err := os.Stat(filepath.Join(folder, "welcome", "mod.json")); !os.IsNotExist(err) {
		t.Fatal("wrote before review")
	}
	keyboard(w, tcell.KeyEnter)
	defer w.mods.stop()
	if _, err := os.Stat(filepath.Join(folder, "welcome", "mod.json")); err != nil {
		t.Fatal(err, w.notice)
	}
}
func TestModsEntryPoints(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	keyboard(w, tcell.KeyF9)
	p.paint(p.screen)
	if w.menu != "Mods" || !strings.Contains(screenText(p.screen), "Create Mod") {
		t.Fatal("missing Mod manager")
	}
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "Create Mod")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Create Mod" {
		t.Fatal("missing palette action")
	}
	keyboard(w, tcell.KeyEscape)
	typeText(w, "/mod new")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Create Mod" {
		t.Fatal("missing chat command")
	}
}

func fixtureMod(t *testing.T) (*pointerTest, mod.Entry) {
	t.Helper()
	p := newPointerTest(t, "Chat")
	m := modWizard{name: "Greeting", menu: "Utilities"}.manifest()
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	e := mod.Entry{Manifest: m, Source: string(raw), Digest: "initial", Path: filepath.Join(t.TempDir(), "mod.json")}
	p.receiveMods(modEvent{done: true, entries: []mod.Entry{e}})
	return p, e
}
func TestModPaneAndMenus(t *testing.T) {
	p, e := fixtureMod(t)
	w := p.workspace
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "Utilities")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	if w.active().Pane != "mod" {
		t.Fatal("Mod menu did not open a dockable pane", w.menu)
	}
	typeText(w, "Ada")
	keyboard(w, tcell.KeyEnter)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Ada") {
		t.Fatal("missing form text")
	}
	e.Digest = "second"
	e.Title = "Morning"
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e}})
	p.paint(p.screen)
	if v := screenText(p.screen); !strings.Contains(v, "Ada") || !strings.Contains(v, "Morning") {
		t.Fatal("reload discarded field or title")
	}
	w.saveAs("Mods1")
	cfg, err := loadSettings(w.config)
	if err != nil || cfg.Layouts["Mods1"].A == nil {
		t.Fatal("cannot save Mod pane", err)
	}
	if strings.Contains(string(mustRead(t, filepath.Join(w.config, "settings.json"))), "Ada") {
		t.Fatal("form contents leaked into preferences")
	}
	if _, err = decodeLayout(`{"pane":"mod","mod":"greeting"}`); err == nil {
		t.Fatal("agent opened a local Mod")
	}
	e.Problem = "line 7 · invalid"
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e}})
	keyboard(w, tcell.KeyEnter)
	p.paint(p.screen)
	if w.busy != "" || w.confirm != nil || !strings.Contains(screenText(p.screen), "line 7") {
		t.Fatal("invalid save not isolated", w.notice)
	}
}
func mustRead(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func TestModPlacementAndEditor(t *testing.T) {
	p, e := fixtureMod(t)
	w := p.workspace
	e.Menu = "Settings"
	e.Before = "Agent"
	e.Digest = "other"
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e}})
	keyboard(w, tcell.KeyF5)
	options := w.options()
	if options[2].label != "Greeting" || options[3].label != "Agent" {
		t.Fatal("placement ignored", options[2].label)
	}
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlE)
	p.screen.SetSize(40, 14)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "mod.json") || !strings.Contains(w.footer(40), "Save") {
		t.Fatal("no compact editor", w.menu)
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "{")
	keyboard(w, tcell.KeyEscape)
	if w.confirm == nil {
		t.Fatal("discarded unsaved changes")
	}
	typeText(w, "n")
	keyboard(w, tcell.KeyCtrlS)
	if w.menu == "" || w.notice == "" {
		t.Fatal("failed save lost draft")
	}
}
func TestModFormFields(t *testing.T) {
	p, e := fixtureMod(t)
	w := p.workspace
	e.Fields = append(e.Fields, mod.Field{ID: "status", Label: "Status", Kind: "select", Options: []string{"Ready", "Blocked"}}, mod.Field{ID: "flag", Label: "Flag", Kind: "toggle"})
	e.Digest = "extended"
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e}})
	typeText(w, "/mod greeting")
	keyboard(w, tcell.KeyEnter)
	if w.active().Pane != "mod" {
		t.Fatal("no form")
	}
	typeText(w, "Iris")
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyRight)
	keyboard(w, tcell.KeyDown)
	typeText(w, " ")
	p.paint(p.screen)
	if text := screenText(p.screen); !strings.Contains(text, "Blocked") || !strings.Contains(text, "On") {
		t.Fatal(text)
	}
}

func TestRememberModDirectory(t *testing.T) {
	p, _ := fixtureMod(t)
	w := p.workspace
	dir := filepath.Join(t.TempDir(), "Shared Mods")
	w.createMod("First")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, dir)
	for range 4 {
		keyboard(w, tcell.KeyEnter)
	}
	defer w.mods.stop()
	prefs, err := loadSettings(w.config)
	if err != nil {
		t.Fatal(err)
	}
	restored := newWorkspace(w.dir, w.config, w.bin, prefs, nil)
	restored.createMod("Second")
	keyboard(restored, tcell.KeyEnter)
	keyboard(restored, tcell.KeyEnter)
	if restored.query.text() != dir {
		t.Fatalf("forgot plugins directory %q after restart, got %q", dir, restored.query.text())
	}
	if _, err := os.Stat(filepath.Join(dir, "first", "mod.json")); err != nil {
		t.Fatal(err)
	}
}

func TestModResultComparison(t *testing.T) {
	p, e := fixtureMod(t)
	w := p.workspace
	w.openMod(e.ID)
	if w.active().Pane != "mod" {
		t.Fatal("no Mod selected")
	}
	w.mods.forms[e.ID].result = "only this"
	if got := w.comparisonContext(); got.body != "only this" {
		t.Fatal("comparison omitted mod result", got)
	}
}

func TestModToolAndDisable(t *testing.T) {
	p, e := fixtureMod(t)
	w := p.workspace
	e.Menu = "Tools"
	e.Before = w.commands[0].Label
	e.Digest = "next"
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e}})
	if w.commands[0].Label != e.Name {
		t.Fatal("missing from toolbox")
	}
	w.open("Tools")
	w.tool = 0
	keyboard(w, tcell.KeyEnter)
	if w.active().Mod != e.ID {
		t.Fatal("not dispatched")
	}
	e.Disabled = true
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e}})
	if w.commands[0].Label == e.Name {
		t.Fatal("disabled entry remains")
	}
}
func TestModCustomHeader(t *testing.T) {
	p, _ := fixtureMod(t)
	p.screen.SetSize(170, 35)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "F10 Utilities") {
		t.Fatal("missing custom header")
	}
	keyboard(p.workspace, tcell.KeyF10)
	if len(p.options()) != 1 || p.options()[0].label != "Greeting" {
		t.Fatal("missing custom menu")
	}
}

func TestModProcessingDoesNotInterruptDraft(t *testing.T) {
	p, e := fixtureMod(t)
	w := p.workspace
	w.openMod(e.ID)
	typeText(w, "Personal note")
	cli := mod.Entry{CLI: true, Path: "/local/task.plugin.json", Manifest: modWizard{name: "Task", menu: "Tools"}.manifest(), Digest: "new"}
	w.receiveMods(modEvent{progress: mod.Progress{Step: 1, Total: 5, Message: "Found Task", Path: cli.Path}})
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e, cli}})
	if w.menu != "" || w.modTextField().text() != "Personal note" {
		t.Fatal("CLI interrupted editing", w.menu)
	}
	w.receiveMods(modEvent{done: true})
	e.Path = "unrelated/mod.json"
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e}})
	if w.modTextField().text() != "" {
		t.Fatal("another Mod inherited private form input")
	}
}

func TestModProcessingSteps(t *testing.T) {
	p, e := fixtureMod(t)
	w := p.workspace
	cli := mod.Entry{CLI: true, Path: "/local/task.plugin.json", Manifest: modWizard{name: "Task", menu: "Tools"}.manifest(), Digest: "new"}
	w.receiveMods(modEvent{progress: mod.Progress{Step: 1, Total: 5, Message: "Found Task", Path: cli.Path}})
	if w.menu != modSetup {
		t.Fatal("did not open processing dialog during discovery")
	}
	w.receiveMods(modEvent{progress: mod.Progress{Step: 3, Total: 5, Message: "Writing provider binding", Provider: "codex"}})
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e, cli}})
	p.paint(p.screen)
	if got := screenText(p.screen); !strings.Contains(got, "Writing provider binding") || !strings.Contains(got, "Codex") {
		t.Fatal("missing progress after generation")
	}
	keyboard(w, tcell.KeyEscape)
	w.openMod(cli.ID)
	keyboard(w, tcell.KeyCtrlE)
	if w.menu == modEditor {
		t.Fatal("attempted to edit a package-managed CLI")
	}
}

func TestModFieldReloadKeepsIdentity(t *testing.T) {
	p, e := fixtureMod(t)
	w := p.workspace
	w.openMod(e.ID)
	typeText(w, "Lee")
	e.Fields = append([]mod.Field{{ID: "extra", Kind: "text", Label: "Extra"}}, e.Fields...)
	e.Digest = "reordered"
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e}})
	if w.modTextField().text() != "Lee" {
		t.Fatal("reload moved keyboard focus to a different field")
	}
}
func TestModReloadDoesNotRetarget(t *testing.T) {
	p, e := fixtureMod(t)
	w := p.workspace
	w.openMod(e.ID)
	alt := e
	alt.Name = e.ID
	alt.ID = "alt"
	alt.Path += "-other"
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{alt}})
	if w.modNamed(e.ID) != nil {
		t.Fatal("bound a saved Mod ID to a name")
	}
	w.menuAt("Settings")
	w.choice = 2
	e.Menu = "Settings"
	e.Before = "Agent"
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e}})
	if w.options()[w.choice].label != "Agent" {
		t.Fatal("retargeted menu selection")
	}
}
