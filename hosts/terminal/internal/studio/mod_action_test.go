package studio

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"github.com/gdamore/tcell/v2"
)

func withMod(t *testing.T, m mod.Manifest, code []byte) (*workspace, mod.Entry) {
	t.Helper()
	t.Setenv("PATH", t.TempDir())
	w := fixture(t)
	dir := t.TempDir()
	if len(code) != 0 {
		if err := os.WriteFile(filepath.Join(dir, "show"), code, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.modCatalog().Create(dir, m); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 1 || entries[0].Problem != "" {
		t.Fatal(err, entries)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	w.openMod(m.ID)
	return w, entries[0]
}
func TestModActionApproval(t *testing.T) {
	for _, changed := range []bool{true, false} {
		code := []byte("#!/bin/sh\nprintf 'result %s' \"$1\"\n")
		m := modWizard{name: "Greeting", menu: "Utilities"}.manifest()
		m.Commands = []mod.Command{{ID: "cli", Label: "Run CLI", Action: "exec", Program: "show", SHA256: fmt.Sprintf("%x", sha256.Sum256(code)), Args: []string{"{name}"}}}
		w, e := withMod(t, m, code)
		typeText(w, "hello")
		keyboard(w, tcell.KeyEnter)
		if w.confirm == nil || !strings.Contains(w.question, "hello") || w.busy != "" {
			t.Fatal("missing one-time approval", w.notice)
		}
		if changed {
			if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
				t.Fatal(err)
			}
		}
		typeText(w, "y")
		if changed {
			if w.busy != "" || w.notice == "" {
				t.Fatal("stale approval")
			}
			continue
		}
		if w.busy == "" {
			t.Fatal("approval did not launch", w.notice)
		}
		for w.busy != "" {
			select {
			case u := <-w.updates:
				w.receive(u)
			case <-time.After(3 * time.Second):
				t.Fatal("timed out")
			}
		}
		if !strings.Contains(w.output, "result hello") || !strings.Contains(w.modContext(m.ID).body, "result hello") {
			t.Fatal(w.output, w.notice)
		}
	}
}
func TestModProjectChecks(t *testing.T) {
	m := modWizard{name: "Checks", menu: "Quality", kind: 1}.manifest()
	w, _ := withMod(t, m, nil)
	w.bin = t.TempDir()
	if err := os.WriteFile(filepath.Join(w.bin, "ferro"), []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	typeText(w, "second")
	keyboard(w, tcell.KeyEnter)
	if w.busy == "" || w.active().Pane != "output" {
		t.Fatal("did not start check", w.notice)
	}
	for {
		select {
		case u := <-w.updates:
			if !u.done {
				continue
			}
			u.result = &runner.Result{Failed: true, Text: "all output", Diagnostics: []runner.Diagnostic{{File: "first", Line: 1, Column: 1, Message: "one"}, {File: "second", Line: 1, Column: 1, Message: "two"}}}
			w.receive(u)
			if len(w.diagnostics.items) != 1 || w.diagnostics.items[0].File != "second" || len(w.runs.latest[0].result.Diagnostics) != 2 {
				t.Fatal("filter damaged history or did not apply")
			}
			w.openMod(m.ID)
			if w.modTextField().text() != "second" {
				t.Fatal("lost filter")
			}
			return
		case <-time.After(3 * time.Second):
			t.Fatal("check stalled")
		}
	}
}

func TestUnrelatedModFieldsNeverFilterCLIOutput(t *testing.T) {
	p, e := fixtureMod(t)
	w := p.workspace
	w.mods.running = &modRequest{source: e, command: "greet", fields: map[string]string{"filter": "not in result", "failures": "true"}}
	w.finishModTool(runner.Result{Text: "raw"}, false)
	if w.modContext(e.ID).body != "raw" {
		t.Fatal("unrelated command's result was filtered")
	}
}
func TestModOfflinePlacement(t *testing.T) {
	p, e := fixtureMod(t)
	w := p.workspace
	e.Menu = "Agents"
	e.Digest = "agents"
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e}})
	keyboard(w, tcell.KeyF8)
	if w.menu != "Agents" {
		t.Fatal("cannot access a Mod in Agents offline")
	}
	e.Menu = "Choose pane"
	e.Digest = "pane"
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e}})
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyCtrlO)
	for _, o := range w.options() {
		if o.label == e.Name {
			o.choose()
			break
		}
	}
	if w.active().Mod != e.ID || len(w.layout.leaves()) != 2 {
		t.Fatal("change pane unexpectedly split")
	}
}
func TestModEditorSurvivesAutoEdit(t *testing.T) {
	p, e := fixtureMod(t)
	w := p.workspace
	if err := os.WriteFile(filepath.Join(w.dir, "demo.ferro"), []byte("old\n"), 0600); err != nil {
		t.Fatal(err)
	}
	w.prefs.Mode = "Auto edit"
	w.editMod(e)
	w.answer("```diff\n--- a/demo.ferro\n+++ b/demo.ferro\n@@ -1,1 +1,1 @@\n-old\n+new\n```")
	if w.menu != modEditor || w.mods.edit == nil || w.edits.undo == nil {
		t.Fatal("auto edit interrupted the Mod editor", w.menu, w.notice)
	}
}

func TestModToolKeepsFullLayout(t *testing.T) {
	m := modWizard{name: "Checks", menu: "Quality", kind: 1}.manifest()
	w, _ := withMod(t, m, nil)
	w.bin = t.TempDir()
	if err := os.WriteFile(filepath.Join(w.bin, "ferro"), []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	for range 4 {
		old := w.layout
		w.layout = node{Split: "row", Ratio: 50, A: &old, B: &node{Pane: "chat"}}
	}
	if err := w.layout.validate(0); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyEnter)
	if w.busy != "" || w.active().Mod != m.ID || w.notice == "" {
		t.Fatal("overflow discarded layout", w.name, w.busy)
	}
}
func TestModRenderedResultReload(t *testing.T) {
	m := modWizard{name: "Greeting", menu: "Home"}.manifest()
	w, e := withMod(t, m, nil)
	typeText(w, "Ava")
	keyboard(w, tcell.KeyEnter)
	if !strings.Contains(w.modContext(e.ID).body, "Hello, Ava") {
		t.Fatal("initial render failed")
	}
	if err := os.WriteFile(e.Path, []byte(strings.Replace(e.Source, "Hello,", "Howdy,", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	if !strings.Contains(w.modContext(e.ID).body, "Howdy, Ava") {
		t.Fatal("rendered result not refreshed")
	}
	keyboard(w, tcell.KeyCtrlG)
	if w.active().Pane != "chat" || !strings.Contains(w.attachment, "Howdy, Ava") {
		t.Fatal("render wasn't staged")
	}
}
func TestModStartupDoesNotInterrupt(t *testing.T) {
	w := fixture(t)
	w.receiveMods(modEvent{progress: mod.Progress{Step: 1, Total: 5, Path: "/usr/local/bin/demo.plugin.json", Message: "Found Demo"}})
	w.receiveMods(modEvent{progress: mod.Progress{Step: 3, Total: 5, Path: "/config/codex.json", Message: "Checking provider binding"}})
	if w.menu != "" {
		t.Fatal("existing CLI interrupted startup")
	}
}
