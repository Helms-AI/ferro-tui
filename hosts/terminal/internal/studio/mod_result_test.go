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

func TestModLiveTemplateFollowsEditsAndPaste(t *testing.T) {
	m := modWizard{name: "Greeting", menu: "Tools"}.manifest()
	w, _ := withMod(t, m, nil)
	w.agents = []agent.Provider{{ID: "claude", Name: "Claude Code"}}
	typeText(w, "Alex")
	keyboard(w, tcell.KeyEnter)
	if !strings.Contains(w.modContext(m.ID).body, "Hello, Alex!") {
		t.Fatal("expected initial render")
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "Jo")
	w.pasting = true
	typeText(w, "rdan")
	w.pasting = false
	screen := composerScreen(t, 114, 28)
	w.paint(screen)
	if text := screenText(screen); !strings.Contains(text, "Hello, Jordan") || strings.Contains(text, "Alex") {
		t.Error("template displayed obsolete input", text)
	}
	keyboard(w, tcell.KeyCtrlK)
	if !strings.Contains(w.parallel.form.context.body, "Hello, Jordan!") {
		t.Fatal("comparison used an old template", w.parallel.form.context, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyCtrlG)
	if !strings.Contains(w.attachment, "Hello, Jordan!") || w.busy != "" {
		t.Fatal("Chat used an old template", w.attachment, w.notice)
	}
	w.openMod(m.ID)
	typeText(w, "a")
	w.show("chat")
	keyboard(w, tcell.KeyCtrlK)
	if w.menu == "Ask agents" || !strings.Contains(w.notice, "Stale") {
		t.Fatal("staged obsolete template sent", w.notice)
	}
}

func TestModExecOutputRequiresOriginalInputs(t *testing.T) {
	script := []byte("#!/bin/sh\nprintf 'result %s' \"$1\"\n")
	m := modWizard{name: "Echo", menu: "Tools"}.manifest()
	m.Commands = []mod.Command{{ID: "cli", Label: "Run CLI", Action: "exec", Program: "show", SHA256: fmt.Sprintf("%x", sha256.Sum256(script)), Args: []string{"{name}"}}}
	w, _ := withMod(t, m, script)
	w.agents = []agent.Provider{{ID: "claude", Name: "Claude Code"}}
	typeText(w, "Alex")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	finishChat(t, w, false)
	w.openMod(m.ID)
	if !strings.Contains(w.modContext(m.ID).body, "result Alex") {
		t.Fatal("missing executable result")
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "Jordan")
	keyboard(w, tcell.KeyCtrlF)
	screen := composerScreen(t, 114, 28)
	w.paint(screen)
	if text := screenText(screen); !strings.Contains(text, "Stale") || strings.Contains(text, "result Alex") {
		t.Error("missing stale cue in Mod pane", text)
	}
	keyboard(w, tcell.KeyCtrlG)
	if w.attachment != "" || !strings.Contains(w.notice, "Stale") {
		t.Error("attached obsolete executable result", w.attachment, w.notice)
	}
	keyboard(w, tcell.KeyCtrlK)
	if w.menu == "Ask agents" || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 1 {
		t.Fatal("unexpected request or re-execution", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyCtrlF)
	w.paint(screen)
	if text := screenText(screen); !strings.Contains(text, "Stale · Run CLI") || !strings.Contains(text, "result Alex") {
		t.Error("missing historical output or cue", text)
	}
	keyboard(w, tcell.KeyF7)
	if !strings.Contains(w.options()[0].detail, "Stale") {
		t.Error("old executable output appeared current")
	}
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlG)
	if w.attachment != "" || !strings.Contains(w.notice, "Stale") {
		t.Fatal("attached obsolete executable output from F7", w.attachment, w.notice)
	}
}

func TestModCheckFollowsRecheckAndPreservesFullHistory(t *testing.T) {
	m := modWizard{name: "Project checks", menu: "Quality", kind: 1}.manifest()
	w, _ := withMod(t, m, nil)
	w.agents = []agent.Provider{{ID: "claude", Name: "Claude Code"}}
	w.bin = t.TempDir()
	path := filepath.Join(w.dir, "main.ferro")
	if err := os.WriteFile(path, []byte(initialText), 0600); err != nil {
		t.Fatal(err)
	}
	compiler := filepath.Join(w.bin, "ferro")
	fail := `#!/bin/sh
echo '{"ok":false,"diagnostics":[{"file":"main.ferro","line":1,"col":1,"message":"unrelated"},{"file":"main.ferro","line":3,"col":1,"message":"unknown shipping_fee"}]}'
exit 1
`
	if err := os.WriteFile(compiler, []byte(fail), 0700); err != nil {
		t.Fatal(err)
	}
	typeText(w, "shipping")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	w.openMod(m.ID)
	if body := w.modContext(m.ID).body; !strings.Contains(body, "shipping_fee") || strings.Contains(body, "unrelated") {
		t.Fatal("missing filtered failure", body)
	}
	editExternally(t, path)
	keyboard(w, tcell.KeyCtrlG)
	if w.attachment != "" || !strings.Contains(w.notice, "Ctrl+T") {
		t.Error("staged outdated check", w.attachment, w.notice)
	}
	if err := os.WriteFile(compiler, []byte("#!/bin/sh\necho '{\"ok\":true,\"diagnostics\":[]}'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyCtrlT)
	finishChat(t, w, false)
	w.openMod(m.ID)
	keyboard(w, tcell.KeyCtrlK)
	if body := w.parallel.form.context.body; !strings.Contains(body, "Checks passed") || strings.Contains(body, "shipping_fee") {
		t.Error("old failure remained in comparison", body, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyCtrlG)
	if !strings.Contains(w.attachment, "Checks passed") {
		t.Error("old failure remained in Chat", w.attachment, w.notice)
	}
	keyboard(w, tcell.KeyF7)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	if !strings.Contains(w.resultName, "Stale") || len(w.diagnostics.items) != 2 {
		t.Error("filtered out original report")
	}
}
