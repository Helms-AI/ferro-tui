package studio

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

const greetingCall = `{"mod":"greeting","command":"greet","fields":{"name":"Ada"}}`

func modFence(body string) string { return "\x60\x60\x60ferro-mod\n" + body + "\n\x60\x60\x60" }
func chatModFixture(t *testing.T, m mod.Manifest, code []byte, answer string) (*workspace, mod.Entry) {
	t.Helper()
	w, e := withMod(t, m, code)
	scriptedChat(t, w, modFence(answer), false)
	w.prefs.Mode = "Auto edit"
	if strings.Contains(w.prompt("hello"), "ferro-mod") {
		t.Fatal("advertised before permission")
	}
	if err := w.modCatalog().SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex", "claude", "ollama"}, nil)
	if err != nil || len(entries) != 1 || !entries[0].ChatEnabled {
		t.Fatal(entries, err)
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: w.agents})
	keyboard(w, tcell.KeyF2)
	return w, entries[0]
}

func TestChatModApproval(t *testing.T) {
	m := modWizard{name: "Greeting", menu: "Utilities"}.manifest()
	m.Fields[0].Default = "privateDefault"
	w, e := chatModFixture(t, m, nil, greetingCall)
	f := w.mods.forms[e.ID]
	f.fields["name"].set("privateValue")
	prompt := w.prompt("run Greeting")
	if !strings.Contains(prompt, "ferro-mod") || !strings.Contains(prompt, "Your name") || strings.Contains(prompt, "private") || strings.Contains(prompt, e.Path) {
		t.Fatal(prompt)
	}
	typeText(w, "Run Greeting for Ada")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	if w.proposal.kind != "ferro-mod" || w.confirm != nil || f.result != "" || f.fields["name"].text() != "privateValue" {
		t.Fatal("expected independent review", w.notice)
	}
	keyboard(w, tcell.KeyF6)
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "Grace")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "Grace") || !strings.Contains(w.question, "Greet") || !strings.Contains(w.question, "Codex") {
		t.Fatal(w.question)
	}
	typeText(w, "n")
	if f.result != "" || f.fields["name"].text() != "privateValue" {
		t.Fatal("cancel ran proposal")
	}
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	if !strings.Contains(f.result, "Hello, Grace!") || w.proposal.kind != "" || w.active().Mod != e.ID || w.attachment != "" || strings.Contains(w.prompt("next"), "Grace") {
		t.Fatal("expected local single use", w.notice, f.result)
	}
	keyboard(w, tcell.KeyF6)
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil {
		t.Fatal("consumed action still available")
	}
}
func TestChatModValidation(t *testing.T) {
	w, e := chatModFixture(t, modWizard{name: "Greeting", menu: "Tools"}.manifest(), nil, greetingCall)
	w.prompt("go")
	for _, bad := range []string{`{}`, `{"mod":"greeting","command":"greet","fields":null}`,
		strings.Replace(greetingCall, "greeting", "other", 1),
		strings.Replace(greetingCall, `"greet"`, `"other"`, 1),
		strings.Replace(greetingCall, "name", "program", 1),
		strings.Replace(greetingCall, `"Ada"`, `null`, 1),
		strings.Replace(greetingCall, `"Ada"`, `"A","name":"B"`, 1),
		strings.Replace(greetingCall, `"Ada"`, `123`, 1),
		strings.Replace(greetingCall, `"command"`, `"Command"`, 1),
		strings.Replace(greetingCall, `"fields"`, `"program":"/tmp/custom","fields"`, 1),
		greetingCall + "{}"} {
		w.answer(modFence(bad))
		if w.proposal.kind != "" || w.confirm != nil {
			t.Fatal("accepted", bad)
		}
	}
	w.answer(modFence(greetingCall) + "\n" + publicAction)
	if w.proposal.kind != "" {
		t.Fatal("accepted two operations")
	}
	for _, id := range []string{"codex", "claude", "ollama"} {
		w.agents = []agent.Provider{{ID: id, Name: id}}
		w.prefs.Agent = id
		w.prompt("ask")
		w.answer(modFence(greetingCall))
		if w.proposal.kind != "ferro-mod" {
			t.Fatal("missing proposal", id, w.notice)
		}
		keyboard(w, tcell.KeyF6)
		keyboard(w, tcell.KeyCtrlD)
		if w.proposal.kind != "" || w.mods.forms[e.ID].result != "" {
			t.Fatal("discard failed")
		}
	}
}
func TestChatModExec(t *testing.T) {
	for _, change := range []string{"none", "binary", "binding", "source", "revoke", "provider", "form"} {
		t.Run(change, func(t *testing.T) {
			code := []byte("#!/bin/sh\nprintf 'Greetings %s' \"$1\"\n")
			m := modWizard{name: "Greeting", menu: "Tools"}.manifest()
			m.Commands = []mod.Command{{ID: "greet", Label: "Greet", Action: "exec", Program: "show", Args: []string{"{name}", "secretArg"}, SHA256: fmt.Sprintf("%x", sha256.Sum256(code))}}
			w, e := chatModFixture(t, m, code, greetingCall)
			if prompt := w.prompt("go"); strings.Contains(prompt, "secretArg") || strings.Contains(prompt, m.Commands[0].SHA256) {
				t.Fatal(prompt)
			}
			w.answer(modFence(greetingCall))
			keyboard(w, tcell.KeyF6)
			keyboard(w, tcell.KeyEnter)
			if w.busy != "" || w.confirm == nil || !strings.Contains(w.question, "secretArg") || !strings.Contains(w.question, "Ada") {
				t.Fatal(w.notice, w.question)
			}
			var err error
			switch change {
			case "binary":
				err = os.WriteFile(filepath.Join(filepath.Dir(e.Path), "show"), []byte("#!/bin/sh\nexit 1"), 0700)
			case "binding":
				for _, b := range e.Bindings {
					if b.Provider == "codex" {
						err = os.WriteFile(b.Path, []byte("{}"), 0600)
					}
				}
			case "source":
				err = os.WriteFile(e.Path, []byte(e.Source+" "), 0600)
			case "revoke":
				err = w.modCatalog().SetChatEnabled(e.Path, e.Digest, false)
			case "provider":
				w.prefs.Agent = "claude"
			case "form":
				w.mods.forms[e.ID].fields["name"].set("Changed")
			}
			if err != nil {
				t.Fatal(err)
			}
			typeText(w, "y")
			if change != "none" {
				if w.busy != "" || w.proposal.kind != "" || w.notice == "" {
					t.Fatal("accepted stale approval", w.notice)
				}
				return
			}
			finishChat(t, w, false)
			if !strings.Contains(w.output, "Greetings Ada") || w.attachment != "" || w.proposal.kind != "" {
				t.Fatal(w.output, w.notice)
			}
		})
	}
}

func TestChatPublicToolChangedWhileConfirming(t *testing.T) {
	m := modWizard{name: "Project Checks", menu: "Tools", kind: 1}.manifest()
	call := `{"mod":"project-checks","command":"check","fields":{"filter":"shipping","failures":"true"}}`
	w, e := chatModFixture(t, m, nil, call)
	w.bin = t.TempDir()
	path := filepath.Join(w.bin, "ferro")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	w.prompt("run checks")
	w.answer(modFence(call))
	keyboard(w, tcell.KeyF6)
	p := newPointerTest(t, "Chat")
	p.screen.SetSize(40, 14)
	w.paint(p.screen)
	for _, want := range []string{"Project Checks", "Check project", "shipping", "Failures only", "Ctrl+D"} {
		if !strings.Contains(screenText(p.screen), want) {
			t.Fatal(want, screenText(p.screen))
		}
	}
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyLeft)
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "false") {
		t.Fatal("missing toggle or confirmation", w.notice, w.question)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	typeText(w, "y")
	if w.busy != "" || w.proposal.kind != "" || w.notice == "" || w.mods.forms[e.ID].fields["filter"].text() != "" {
		t.Fatal("public tool replaced during approval", w.notice)
	}
}

func TestChatModRevokedBeforePrompt(t *testing.T) {
	w, e := chatModFixture(t, modWizard{name: "Greeting", menu: "Tools"}.manifest(), nil, greetingCall)
	if err := w.modCatalog().SetChatEnabled(e.Path, e.Digest, false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(w.prompt("ask"), "Your name") {
		t.Fatal("revoked Mod in prompt")
	}
	w.answer(modFence(greetingCall))
	if w.proposal.kind != "" {
		t.Fatal("accepted unadvertised action")
	}
}
