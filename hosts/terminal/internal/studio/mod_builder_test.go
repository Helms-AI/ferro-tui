package studio

import (
	"context"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestConversationalBuilderEntry(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	p.screen.SetSize(40, 14)
	for _, text := range []string{"/mod build A checklist", "Build a Mod for release notes", "Build a Project Pulse panel beside Chat with file count and the last check."} {
		if !w.modChat(text) {
			t.Fatalf("%q was sent to normal Chat", text)
		}
		p.paint(p.screen)
		if !strings.Contains(screenText(p.screen), "Send to Codex?") {
			t.Fatal("missing separate design review", screenText(p.screen))
		}
		if !strings.Contains(screenText(p.screen), "No chat history or preview values") {
			t.Fatal("sharing notice clipped", screenText(p.screen))
		}
		keyboard(w, tcell.KeyEscape)
		keyboard(w, tcell.KeyEscape)
	}
}

func TestConversationalBuilderLoop(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	w.prefs.ModDirectory = filepath.Join(t.TempDir(), "mods")
	w.attachment = "never-send"
	w.history = []turn{{who: "You", body: "private transcript"}}
	requests := make(chan string, 3)
	w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
		requests <- r.Prompt
		if strings.Contains(r.Prompt, "Break it") {
			emit("{}")
		} else if strings.Contains(r.Prompt, "Rename it") {
			emit(strings.Replace(validDesign, "Checklist", "New list", 1))
		} else {
			emit(validDesign)
		}
		return nil
	}
	w.draft.set("Build a Mod for a checklist")
	w.submit()
	b := &w.mods.builder
	defer b.stop()
	send := func() {
		t.Helper()
		if b.replies != nil || b.stage != builderReview {
			t.Fatal("request without review")
		}
		keyboard(w, tcell.KeyEnter)
		select {
		case reply := <-b.replies:
			w.receiveBuilder(reply)
		case <-time.After(2 * time.Second):
			t.Fatal("design timed out")
		}
		if s := <-requests; strings.Contains(s, "never-send") || strings.Contains(s, "private transcript") || strings.Contains(s, "Ada") {
			t.Fatal("private context in prompt")
		}
	}
	send()
	keyboard(w, tcell.KeyTab)
	typeText(w, "Ada")
	keyboard(w, tcell.KeyTab)
	typeText(w, "Rename it")
	keyboard(w, tcell.KeyEnter)
	send()
	for _, tc := range []struct {
		key   tcell.Key
		title string
	}{{tcell.KeyCtrlZ, "Checklist"}, {tcell.KeyCtrlY, "New list"}} {
		keyboard(w, tc.key)
		p.paint(p.screen)
		if screen := screenText(p.screen); !strings.Contains(screen, tc.title) || !strings.Contains(screen, "Ada") {
			t.Fatal("lost draft state", screen)
		}
	}
	typeText(w, "Break it")
	keyboard(w, tcell.KeyEnter)
	send()
	if b.history.Revision() != 4 || w.notice == "" {
		t.Fatal("invalid edit replaced preview")
	}
	p.screen.SetSize(40, 14)
	keyboard(w, tcell.KeyTab)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "New list") {
		t.Fatal("compact preview missing")
	}
	keyboard(w, tcell.KeyCtrlS)
	path := filepath.Join(w.prefs.ModDirectory, "new-list", "mod.json")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("saved before review")
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != builderMenu || b.history.Revision() != 4 {
		t.Fatal("back lost draft")
	}
	keyboard(w, tcell.KeyCtrlS)
	keyboard(w, tcell.KeyEnter)
	defer w.mods.stop()
	raw, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(raw), "Ada") || !strings.Contains(string(raw), "New list") {
		t.Fatal(err, w.notice)
	}
	timeout := time.After(5 * time.Second)
	for w.mods.events != nil {
		select {
		case event := <-w.mods.events:
			w.receiveMods(event)
		case <-timeout:
			t.Fatal("catalog scan timed out")
		}
	}
	if w.active().Mod != "new-list" || w.modNamed("new-list") == nil || w.modNamed("new-list").ChatEnabled {
		t.Fatal("saved Mod did not reopen privately", w.notice)
	}
	if b.history.Revision() != 0 || w.attachment != "never-send" || len(w.history) != 1 {
		t.Fatal("builder state leaked")
	}
}

func TestBuilderLocalControls(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	w.modChat("/mod build")
	b := &w.mods.builder
	for _, title := range []string{"Before", "After"} {
		m, err := decodeModDesign(strings.Replace(validDesign, "Checklist", title, 1))
		if err != nil {
			t.Fatal(err)
		}
		if err := b.history.Push(m); err != nil {
			t.Fatal(err)
		}
		b.preview.update(m)
	}
	for _, s := range []string{"Undo that.", "Redo", "Keep it under Quality."} {
		typeText(w, s)
		keyboard(w, tcell.KeyEnter)
		if b.stage != builderChat {
			t.Fatalf("%q sent to provider review", s)
		}
	}
	if w.menu != wizardMenu || w.mods.wizard.menu != "Quality" || w.mods.wizard.name != "After" {
		t.Fatal("wrong destination", w.menu, w.mods.wizard.menu)
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyEscape)
	w.pasting = true
	typeText(w, "y")
	w.pasting = false
	if w.menu != builderMenu {
		t.Fatal("pasted discard")
	}
	typeText(w, "y")
	if w.menu != "" || b.history.Revision() != 0 {
		t.Fatal("draft not cleared")
	}
}

func TestBuilderCancelAndProviderChange(t *testing.T) {
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	w.parallel.stream = func(ctx context.Context, _ agent.Request, emit func(string)) error {
		<-ctx.Done()
		emit(validDesign)
		return ctx.Err()
	}
	w.modChat("Design a Mod for my release")
	b := &w.mods.builder
	defer b.stop()
	w.pasting = true
	keyboard(w, tcell.KeyEnter)
	w.pasting = false
	if b.replies != nil {
		t.Fatal("paste sent prompt")
	}
	keyboard(w, tcell.KeyEnter)
	pending := b.replies
	keyboard(w, tcell.KeyEscape)
	if b.replies != nil || b.stage != builderChat {
		t.Fatal("did not detach request")
	}
	select {
	case reply := <-pending:
		w.receiveBuilder(reply)
	case <-time.After(2 * time.Second):
		t.Fatal("cancellation stalled")
	}
	keyboard(w, tcell.KeyEnter)
	w.prefs.Agent = "offline"
	keyboard(w, tcell.KeyEnter)
	if b.replies != nil || b.history.Revision() != 0 || w.notice == "" {
		t.Fatal("stale provider or cancelled draft accepted")
	}
}

func TestBuilderKeepsExistingBuildModReachable(t *testing.T) {
	p, e := fixtureMod(t)
	e.ID = "build"
	p.mods.entries = []mod.Entry{e}
	p.modChat("/mod build")
	if p.active().Mod != "build" {
		t.Fatal("installed Mod lost its command")
	}
}
