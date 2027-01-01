package studio

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func manageOption(t *testing.T, w *workspace, label string) {
	t.Helper()
	highlightOption(t, w, label)
	keyboard(w, tcell.KeyEnter)
}

func highlightOption(t *testing.T, w *workspace, label string) {
	t.Helper()
	for i, row := range w.options() {
		if row.label == label {
			for j := w.choice; j < i; j++ {
				keyboard(w, tcell.KeyDown)
			}
			for j := w.choice; j > i; j-- {
				keyboard(w, tcell.KeyUp)
			}
			if w.choice != i {
				t.Fatalf("failed to select %s in %s", label, w.menu)
			}
			return
		}
	}
	t.Fatalf("missing %s in %s", label, w.menu)
}
func finishModScan(t *testing.T, w *workspace) {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for w.mods.events != nil {
		select {
		case ev := <-w.mods.events:
			w.receiveMods(ev)
		case <-timeout:
			t.Fatal("Mod scan timed out")
		}
	}
}
func TestF9ModChatConsentAndRevocation(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	p := newPointerTest(t, "Chat")
	w := p.workspace
	defer w.mods.stop()
	m := modWizard{name: "Greeting", menu: "Utilities"}.manifest()
	m.Fields = []mod.Field{{ID: "name", Label: "Which name", Kind: "select", Options: []string{"Ava", "Riley"}, Default: "Riley"}, {ID: "text", Label: "Text", Kind: "text", Default: "private default"}}
	if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
		t.Fatal(err)
	}
	w.beginModScan("", true)
	finishModScan(t, w)
	keyboard(w, tcell.KeyEscape)
	enable := func() {
		keyboard(w, tcell.KeyF9)
		manageOption(t, w, "Manage Greeting")
		manageOption(t, w, "Enable in Chat")
	}
	enable()
	if w.confirm == nil || w.modNamed(m.ID).ChatEnabled || strings.Contains(w.question, "private default") {
		t.Fatal(w.question)
	}
	p.paint(p.screen)
	for _, label := range []string{"Greeting", "greeting", "Which name", "Ava", "Riley", "greet", "y Enable in Chat"} {
		if !strings.Contains(screenText(p.screen), label) {
			t.Fatalf("missing %s in %s", label, screenText(p.screen))
		}
	}
	p.screen.SetSize(40, 14)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "PgDn More") {
		t.Fatalf("missing compact review footer %s", screenText(p.screen))
	}
	p.screen.SetSize(140, 40)
	typeText(w, "n")
	if w.confirm != nil || w.modNamed(m.ID).ChatEnabled {
		t.Fatal("enabled after cancel")
	}
	keyboard(w, tcell.KeyEscape)
	enable()
	typeText(w, "y")
	finishModScan(t, w)
	if !w.modNamed(m.ID).ChatEnabled {
		t.Fatal("chat disabled", w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyF9)
	manageOption(t, w, "Manage Greeting")
	manageOption(t, w, "Disable in Chat")
	finishModScan(t, w)
	if w.modNamed(m.ID).ChatEnabled {
		t.Fatal("failed to revoke", w.notice)
	}
}

func TestF9NamesAndRepairsOnlyDamagedProvider(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	p := newPointerTest(t, "Chat")
	w := p.workspace
	defer w.mods.stop()
	m := modWizard{name: "Greeting", menu: "Utilities"}.manifest()
	if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
		t.Fatal(err)
	}
	scan := func() {
		entries, err := w.modCatalog().Scan(t.Context(), []string{"codex", "claude"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		w.receiveMods(modEvent{entries: entries, done: true})
	}
	scan()
	e := w.modNamed(m.ID)
	claude := e.Bindings[1].Path
	if err := os.WriteFile(claude, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	scan()
	if w.modNamed(m.ID).Supports("claude") {
		t.Fatal("missed binding-only reload")
	}
	keyboard(w, tcell.KeyF9)
	manageOption(t, w, "Mod activity")
	p.paint(p.screen)
	for _, want := range []string{"Claude Code", "modified", "Codex · Available"} {
		if !strings.Contains(screenText(p.screen), want) {
			t.Fatal("missing", want, screenText(p.screen))
		}
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyF9)
	manageOption(t, w, "Manage Greeting")
	manageOption(t, w, "Repair Claude Code")
	if w.confirm == nil || !strings.Contains(w.question, "Claude Code") || !strings.Contains(w.question, claude) {
		t.Fatal("missing explicit replacement review", w.question)
	}
	typeText(w, "n")
	if string(mustRead(t, claude)) != "{}" {
		t.Fatal("repaired after cancel")
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyF9)
	manageOption(t, w, "Manage Greeting")
	manageOption(t, w, "Repair Claude Code")
	typeText(w, "y")
	finishModScan(t, w)
	scan()
	if !w.modNamed(m.ID).Supports("claude") {
		t.Fatal("repair did not reactivate provider", w.notice)
	}
}

func TestModManagerKeepsNamesMatchingBuiltInScreens(t *testing.T) {
	for _, name := range []string{"Welcome", "Runs"} {
		t.Run(name, func(t *testing.T) {
			p, e := fixtureMod(t)
			p.mods.entries[0].Name = name
			keyboard(p.workspace, tcell.KeyF9)
			manageOption(t, p.workspace, "Manage "+name)
			p.paint(p.screen)
			content := screenText(p.screen)
			if p.mods.path != e.Path || !strings.Contains(content, name) || strings.Contains(content, "Recent runs") || strings.Contains(content, "Choose your assistant") {
				t.Fatal("lost Mod identity in F9", screenText(p.screen))
			}
		})
	}
}

func TestCompactMenuInstructionsFit(t *testing.T) {
	p, e := fixtureMod(t)
	p.screen.SetSize(40, 14)
	p.mods.path = e.Path
	for _, menu := range []string{"Mods", modDetailMenu, "Layout", "Agents", "Welcome", "Agent"} {
		p.menuAt(menu)
		p.paint(p.screen)
		rows := strings.Split(screenText(p.screen), "\n")
		if len(rows) < 3 {
			t.Fatal("missing menu instructions")
		}
		if strings.Contains(rows[2], "…") {
			t.Errorf("clipped %s instructions %q", menu, rows[2])
		}
	}
}
