package studio

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

const validDesign = `{"title":"Checklist","fields":[{"id":"owner","label":"Owner","kind":"text"}],"template":"## Owner\n\n{owner}","button":"Show checklist"}`

func TestModDesignOffline(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	for _, text := range []string{"Create a mod called Project Checks. Put it in a new Quality menu", "Create a mod called Project Checks in a new Quality menu."} {
		if !w.modChat(text) || w.query.text() != "Project Checks" || w.mods.wizard.menu != "Quality" || w.mods.wizard.kind != 1 {
			t.Fatal(w.query.text(), w.mods.wizard.menu)
		}
	}
	keyboard(w, tcell.KeyEnter)
	for range 3 {
		keyboard(w, tcell.KeyDown)
	}
	p.paint(p.screen)
	if w.mods.wizard.kind != 1 || strings.Contains(screenText(p.screen), "Design with") {
		t.Fatal("offline templates changed")
	}
}

func TestModDesignRejectsCapabilities(t *testing.T) {
	for _, src := range []string{
		strings.Replace(validDesign, `"title"`, `"program":"sh","title"`, 1),
		strings.Replace(validDesign, `"title"`, `"Title":"other","title"`, 1),
		strings.Replace(validDesign, `"owner"`, `"owner","path":"/secret"`, 1),
		strings.Replace(validDesign, `"button"`, `"action":"check","button"`, 1),
		strings.Replace(validDesign, `{owner}`, `{unknown}`, 1),
		validDesign + validDesign,
		strings.Repeat(" ", 16384) + validDesign,
	} {
		if _, err := decodeModDesign(src); err == nil {
			t.Fatalf("accepted unsafe or ambiguous proposal %.80s", src)
		}
	}
}

func designPreview(t *testing.T, stream agentStream) *pointerTest {
	t.Helper()
	p := newPointerTest(t, "Chat")
	w := p.workspace
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	w.prefs.ModDirectory = filepath.Join(t.TempDir(), "my-private-mods")
	w.attachment = "DO NOT SEND"
	w.history = []turn{{who: "You", body: "sensitive notes"}}
	w.parallel.stream = stream
	w.modChat("Create a Mod called Example in a new Quality menu")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyUp)
	p.screen.SetSize(40, 14)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Design with Codex") {
		t.Fatal(screenText(p.screen))
	}
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "A checklist with one owner")
	keyboard(w, tcell.KeyEnter)
	p.paint(p.screen)
	if !strings.Contains(w.designFooter(), "Send") || !strings.Contains(screenText(p.screen), "Codex") || w.mods.wizard.design.replies != nil {
		t.Fatal("explicit send preview missing", screenText(p.screen))
	}
	t.Cleanup(w.mods.wizard.design.stop)
	return p
}

func TestModDesignReview(t *testing.T) {
	sent := make(chan agent.Request, 1)
	p := designPreview(t, func(_ context.Context, r agent.Request, emit func(string)) error {
		sent <- r
		emit(validDesign[:14])
		emit(validDesign[14:])
		return nil
	})
	w := p.workspace
	if len(sent) != 0 {
		t.Fatal("sent before confirmation")
	}
	keyboard(w, tcell.KeyEnter)
	select {
	case reply := <-w.mods.wizard.design.replies:
		w.receiveModDesign(reply)
	case <-time.After(3 * time.Second):
		t.Fatal("design timed out")
	}
	r := <-sent
	if r.Provider.ID != "codex" || r.Dir == w.dir || !strings.Contains(r.Prompt, "A checklist with one owner") || strings.Contains(r.Prompt, "DO NOT SEND") || strings.Contains(r.Prompt, "sensitive notes") || strings.Contains(r.Prompt, "my-private-mods") || strings.Contains(r.Prompt, "Quality") {
		t.Fatal("wrong payload", r)
	}
	if w.mods.wizard.step != 2 || w.query.text() != w.prefs.ModDirectory {
		t.Fatal(w.menu, w.notice, w.query.text())
	}
	folder := filepath.Join(t.TempDir(), "alternate")
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, folder)
	for range 3 {
		keyboard(w, tcell.KeyEnter)
	}
	m := w.mods.wizard.manifest()
	if w.mods.wizard.step != 5 || m.Title != "Checklist" || m.Menu != "Quality" || len(m.Commands) != 1 || m.Commands[0].Action != "render" || m.Commands[0].Label != "Show checklist" || w.mods.wizard.folder != folder {
		t.Fatal("wrong review", m, w.notice)
	}
	path := filepath.Join(folder, "example", "mod.json")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("created before consent")
	}
	for range 10 {
		keyboard(w, tcell.KeyPgDn)
		p.paint(p.screen)
	}
	if !strings.Contains(screenText(p.screen), `"action": "render"`) {
		t.Fatal("missing exact review", screenText(p.screen))
	}
	keyboard(w, tcell.KeyEnter)
	defer w.mods.stop()
	src, _ := json.MarshalIndent(m, "", "  ")
	if string(mustRead(t, path)) != string(src)+"\n" {
		t.Fatal("created different manifest")
	}
}
func TestModDesignCancel(t *testing.T) {
	stopped := make(chan struct{})
	p := designPreview(t, func(ctx context.Context, _ agent.Request, emit func(string)) error {
		<-ctx.Done()
		close(stopped)
		return ctx.Err()
	})
	w := p.workspace
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEscape)
	select {
	case <-stopped:
	case <-time.After(3 * time.Second):
		t.Fatal("did not cancel")
	}
	if w.menu != wizardMenu || w.mods.wizard.step != 1 || w.query.text() != "A checklist with one owner" || w.mods.wizard.design.replies != nil {
		t.Fatal("lost description on cancel")
	}
}

func TestModDesignRetry(t *testing.T) {
	p := designPreview(t, func(_ context.Context, _ agent.Request, emit func(string)) error {
		emit(`{"title":"Unsafe","program":"make"}`)
		return nil
	})
	w := p.workspace
	keyboard(w, tcell.KeyEnter)
	select {
	case reply := <-w.mods.wizard.design.replies:
		w.receiveModDesign(reply)
	case <-time.After(3 * time.Second):
		t.Fatal("no reply")
	}
	if w.notice == "" || w.menu != wizardMenu || w.mods.wizard.step != 1 || w.query.text() != "A checklist with one owner" || len(w.mods.wizard.design.proposal.Commands) > 0 {
		t.Fatal("invalid design escaped review", w.notice)
	}
	if hint := w.footer(40); width(hint) > 38 || !strings.Contains(hint, "Preview") {
		t.Fatal("clipped prompt", hint)
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	if w.mods.wizard.step != 2 || w.mods.wizard.kind != 0 {
		t.Fatal("could not go back to local template")
	}
}
