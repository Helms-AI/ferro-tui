package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestTemplateFileLocations(t *testing.T) {
	for _, location := range []string{"project", "absolute", "home"} {
		t.Run(location, func(t *testing.T) {
			w := fixture(t)
			w.draft.set("pending chat")
			w.attachment = "private"
			const base = "team pack.json"
			path, input := filepath.Join(w.dir, base), base
			switch location {
			case "absolute":
				path = filepath.Join(t.TempDir(), base)
				input = path
			case "home":
				home := t.TempDir()
				t.Setenv("HOME", home)
				path = filepath.Join(home, base)
				input = "~/" + base
			}
			const pack = `[{"title":"Release","view":[{"kind":"button","action":"test"}]}]`
			if err := os.WriteFile(path, []byte(pack), 0600); err != nil {
				t.Fatal(err)
			}
			w.chooseTemplateFile()
			if w.input == nil || w.menu != templateFileField || w.query.text() != "" {
				t.Fatal("missing empty file field", w.menu)
			}
			typeText(w, input)
			keyboard(w, tcell.KeyEnter)
			if rows := w.options(); len(rows) != 1 || rows[0].label != "Release" || w.input != nil || w.mods.builder.history.Revision() != 0 {
				t.Fatal("expected template selection before preview", w.menu, w.notice)
			}
			if w.draft.text() != "pending chat" || w.attachment != "private" || len(w.mods.entries) != 0 || w.mods.events != nil || len(w.history) != 0 || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 || string(mustRead(t, path)) != pack {
				t.Fatal("file selection changed local state or ran an action")
			}
		})
	}
}

func TestTemplateFileRetryAndCancel(t *testing.T) {
	w := fixture(t)
	w.draft.set("pending chat")
	if err := os.WriteFile(filepath.Join(w.dir, "bad.json"), []byte(`[{"private-field":true}]`), 0600); err != nil {
		t.Fatal(err)
	}
	w.chooseTemplateFile()
	for _, input := range []string{"", "private-missing.json", "bad.json", "bad\npath.json", "bad.json/"} {
		w.notice = ""
		w.query.set(input)
		keyboard(w, tcell.KeyEnter)
		if w.input == nil || w.menu != templateFileField || w.query.text() != input || w.notice == "" || strings.Contains(w.notice, "private") || w.draft.text() != "pending chat" {
			t.Fatalf("uneditable input or unsafe diagnostic for %q: %q", input, w.notice)
		}
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.input != nil || w.draft.text() != "pending chat" {
		t.Fatal("cancel lost chat")
	}
}

func TestTemplateFileGuardBeforeOpenAndRead(t *testing.T) {
	w := fixture(t)
	w.busy = "active"
	w.chooseTemplateFile()
	if w.input != nil || w.menu != "" || w.notice == "" {
		t.Fatal("interrupted work")
	}
	w.busy = ""
	w.chooseTemplateFile()
	w.chat.queue = []followUp{{}}
	typeText(w, "unread.json")
	keyboard(w, tcell.KeyEnter)
	if w.notice != "Finish pending requests first" || len(w.chat.queue) != 1 || w.mods.builder.history.Revision() != 0 {
		t.Fatal("ignored pending work", w.notice)
	}
}

func TestTemplateFileMissingHomeDoesNotUseProject(t *testing.T) {
	w := fixture(t)
	t.Setenv("HOME", "")
	dir := filepath.Join(w.dir, "~")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	const pack = `[{"title":"Other pack","view":[{"kind":"metric","binding":"run.build"}]}]`
	if err := os.WriteFile(filepath.Join(dir, "pack.json"), []byte(pack), 0600); err != nil {
		t.Fatal(err)
	}
	w.chooseTemplateFile()
	typeText(w, "~/pack.json")
	keyboard(w, tcell.KeyEnter)
	if w.menu != templateFileField || w.query.text() != "~/pack.json" || w.notice == "" {
		t.Fatal("home-relative path silently loaded the project copy", w.menu, w.notice)
	}
}
