package studio

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestReloadCommandIdentity(t *testing.T) {
	for _, change := range []string{"insert", "replace", "retarget"} {
		t.Run(change, func(t *testing.T) {
			m := modWizard{name: "Greeting", menu: "Utilities"}.manifest()
			w, e := withMod(t, m, nil)
			typeText(w, "Ad")
			build := mod.Command{ID: "build", Label: "Build", Action: "build"}
			switch change {
			case "insert":
				m.Commands = append([]mod.Command{build}, m.Commands...)
			case "replace":
				m.Commands = []mod.Command{build}
			case "retarget":
				build.ID = "greet"
				m.Commands = []mod.Command{build}
			}
			raw, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(e.Path, raw, 0600); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil || len(entries) != 1 || entries[0].Problem != "" {
				t.Fatal(entries, err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			typeText(w, "a")
			keyboard(w, tcell.KeyEnter)
			f := w.mods.forms[e.ID]
			if change == "insert" {
				if !strings.Contains(f.result, "Hello, Ada!") || w.confirm != nil || w.busy != "" {
					t.Fatal("lost primary action", w.notice, f.result)
				}
				return
			}
			keyboard(w, tcell.KeyEnter)
			if !f.reselect || w.confirm != nil || w.busy != "" || !strings.Contains(w.notice, "Choose") {
				t.Fatal("action changed without selection", w.notice)
			}
			keyboard(w, tcell.KeyDown)
			if f.reselect {
				t.Fatal("could not select new action")
			}
		})
	}
}
func TestModSaveMatchesRevision(t *testing.T) {
	for _, change := range []string{"path", "revision"} {
		t.Run(change, func(t *testing.T) {
			w, e := withMod(t, modWizard{name: "Greeting", menu: "Utilities"}.manifest(), nil)
			defer w.mods.stop()
			w.editMod(e)
			w.mods.edit.buffer.set(e.Source + " ")
			keyboard(w, tcell.KeyCtrlS)
			if w.menu != modSetup {
				t.Fatal(w.notice)
			}
			if change == "path" {
				e.Digest = w.mods.openTarget.digest
				e.Path = t.TempDir() + "/mod.json"
			}
			w.receiveMods(modEvent{done: true, entries: []mod.Entry{e}})
			if w.menu != modSetup || strings.Contains(w.notice, "Ready") {
				t.Fatal("reopened unrelated file or revision", w.notice)
			}
		})
	}
}

func TestModSaveDuplicateKeepsDraft(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Next", menu: "Tools"}.manifest(), nil)
	if err := w.modCatalog().Create(t.TempDir(), modWizard{name: "Other", menu: "Tools"}.manifest()); err != nil {
		t.Fatal(err)
	}
	before := w.focus
	w.editMod(e)
	draft := strings.Replace(e.Source, `"next"`, `"other"`, 1)
	w.mods.edit.buffer.set(draft)
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != modEditor || w.mods.edit == nil || w.mods.edit.buffer.text() != draft || w.mods.edit.entry.Path != e.Path || w.focus != before || string(mustRead(t, e.Path)) != e.Source {
		t.Fatal("duplicate lost draft", w.notice)
	}
}

func TestWizardSaveCannotOpenOtherPath(t *testing.T) {
	p, e := fixtureMod(t)
	w := p.workspace
	defer w.mods.stop()
	w.mods.wizard = modWizard{name: e.Name, menu: e.Menu, folder: t.TempDir(), step: 5}
	w.menuAt(wizardMenu)
	keyboard(w, tcell.KeyEnter)
	if w.menu != modSetup {
		t.Fatal("did not create", w.notice)
	}
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e}})
	if w.menu != modSetup || strings.Contains(w.notice, "Ready") {
		t.Fatal("opened wrong path", w.notice)
	}
}

func TestModRenameKeepsPaneAndFields(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Greeting", menu: "Tools"}.manifest(), nil)
	defer w.mods.stop()
	before, focus := len(w.layout.leaves()), w.focus
	typeText(w, "Grace")
	w.editMod(e)
	w.mods.edit.buffer.set(strings.Replace(e.Source, `"greeting"`, `"welcome"`, 1))
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != modSetup {
		t.Fatal(w.notice)
	}
	for w.mods.events != nil {
		select {
		case event := <-w.mods.events:
			w.receiveMods(event)
		case <-t.Context().Done():
			t.Fatal("scan canceled")
		}
	}
	if w.active().Mod != "welcome" || w.focus != focus || len(w.layout.leaves()) != before || w.mods.forms["welcome"].fields["name"].text() != "Grace" {
		t.Fatal("rename lost form identity", w.notice, w.focus)
	}
}
