package studio

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func askMod(t *testing.T, w *workspace) {
	t.Helper()
	typeText(w, "Use my Mod")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	keyboard(w, tcell.KeyF6)
	if !w.reviewingMod() {
		t.Fatal("no pending review", w.notice)
	}
}

func TestChatModReceiptIsLocal(t *testing.T) {
	w, _ := chatModFixture(t, modWizard{name: "Greeting", menu: "Tools"}.manifest(), nil, greetingCall)
	askMod(t, w)
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "Grace")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "n")
	keyboard(w, tcell.KeyEscape)
	screen := composerScreen(t, 128, 34)
	w.paint(screen)
	if strings.Contains(screenText(screen), "Hello, Grace!") {
		t.Fatal("canceled action showed a result")
	}
	keyboard(w, tcell.KeyF6)
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	keyboard(w, tcell.KeyF2)
	w.paint(screen)
	text := screenText(screen)
	for _, want := range []string{"Ferro · Local", "Greeting → Greet", "Rendered", "Hello, Grace!"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing local receipt %q in %s", want, text)
			break
		}
	}
	if len(w.history) != 2 || w.attachment != "" || strings.Contains(w.prompt("follow-up"), "Grace") {
		t.Fatal("local receipt exposed to provider")
	}
	scriptedChat(t, w, "Done.", false)
	typeText(w, "Another question")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	w.paint(screen)
	text = screenText(screen)
	if strings.Index(text, "Hello, Grace!") < 0 || strings.Index(text, "Hello, Grace!") >= strings.Index(text, "Another question") {
		t.Fatal("receipt moved after next turn", text)
	}
	w.clear()
	w.paint(screen)
	if strings.Contains(screenText(screen), "Grace") {
		t.Fatal("receipt survived /new")
	}
}

func TestChatModFilteredOutcome(t *testing.T) {
	const script = `#!/bin/sh
echo '{"ok":false,"diagnostics":[{"file":"main.ferro","line":1,"col":1,"message":"hidden error"},{"file":"main.ferro","line":2,"col":1,"message":"unknown price"}]}'
exit 1
`
	for _, query := range []string{"shipping", "price"} {
		t.Run(query, func(t *testing.T) {
			w := chatModCheckFixture(t, script)
			askMod(t, w)
			keyboard(w, tcell.KeyCtrlU)
			typeText(w, query)
			keyboard(w, tcell.KeyEnter)
			typeText(w, "y")
			if w.busy == "" {
				t.Fatal("no check", w.notice)
			}
			finishChat(t, w, false)
			if len(w.runs.latest) != 1 || len(w.runs.latest[0].result.Diagnostics) != 2 {
				t.Fatal("F7 lost complete report")
			}
			want := "0 of 2"
			if query == "price" {
				want = "1 of 2"
			}
			assertOutcome := func(source, body string) {
				t.Helper()
				if !strings.Contains(body, "Failed") || !strings.Contains(body, want) || strings.Contains(body, "hidden error") {
					t.Errorf("%s omitted outcome or leaked unfiltered diagnostics: %q", source, body)
				}
			}
			if query == "shipping" {
				assertOutcome("Output", w.output)
				keyboard(w, tcell.KeyCtrlK)
				assertOutcome("Output comparison", w.parallel.form.context.body)
				keyboard(w, tcell.KeyEscape)
			}
			keyboard(w, tcell.KeyF2)
			screen := composerScreen(t, 128, 34)
			w.paint(screen)
			assertOutcome("Chat", screenText(screen))
			if strings.Contains(w.prompt("next"), "of 2") || w.attachment != "" {
				t.Fatal("filter results shared automatically")
			}
			w.openMod("project-checks")
			keyboard(w, tcell.KeyCtrlK)
			assertOutcome("Mod comparison", w.parallel.form.context.body)
			keyboard(w, tcell.KeyEscape)
			keyboard(w, tcell.KeyCtrlG)
			assertOutcome("Mod attachment", w.attachment)
		})
	}
}

func TestChatModExecutableReceiptIsStatusOnly(t *testing.T) {
	code := []byte("#!/bin/sh\nprintf 'sensitive output'\n")
	m := modWizard{name: "Greeting", menu: "Tools"}.manifest()
	m.Commands = []mod.Command{{ID: "greet", Label: "Local report", Action: "exec", Program: "show", Args: []string{"privateArg"}, SHA256: fmt.Sprintf("%x", sha256.Sum256(code))}}
	w, e := chatModFixture(t, m, code, greetingCall)
	askMod(t, w)
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	keyboard(w, tcell.KeyF2)
	screen := composerScreen(t, 124, 32)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "Running") {
		t.Error("missing in-progress receipt", screenText(screen))
	}
	finishChat(t, w, false)
	w.paint(screen)
	text := screenText(screen)
	if !strings.Contains(text, "Completed") || !strings.Contains(text, "Greeting → Local report") || !strings.Contains(text, "Ferro · Local") {
		t.Error("missing completed receipt", text)
	}
	for _, secret := range []string{"sensitive output", "privateArg", e.Path} {
		if strings.Contains(text, secret) || strings.Contains(w.prompt("next"), secret) {
			t.Fatal("leaked private details", text)
		}
	}
}
