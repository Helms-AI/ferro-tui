package studio

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func revisionFixture(t *testing.T, m mod.Manifest) (*workspace, mod.Entry) {
	t.Helper()
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	return w, e
}

func revisionReply(t *testing.T, w *workspace, source string) {
	t.Helper()
	w.parallel.stream = func(_ context.Context, _ agent.Request, emit func(string)) error { emit(source); return nil }
	typeText(w, "Change the title")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if b.stage != builderReview || b.replies != nil || strings.Contains(b.request.Prompt, "private") {
		t.Fatalf("unexpected review %s", b.request.Prompt)
	}
	keyboard(w, tcell.KeyEnter)
	select {
	case reply := <-b.replies:
		w.receiveBuilder(reply)
	case <-time.After(3 * time.Second):
		t.Fatal("no reply", w.notice)
	}
	if b.history.Revision() != 2 {
		t.Fatal("revision unavailable", w.notice)
	}
}

func finishRevisionScan(t *testing.T, w *workspace) {
	t.Helper()
	timeout := time.After(4 * time.Second)
	for w.mods.events != nil {
		select {
		case ev := <-w.mods.events:
			w.receiveMods(ev)
		case <-timeout:
			t.Fatal("scan timed out")
		}
	}
}

func TestModRevisionForm(t *testing.T) {
	m := modWizard{name: "Morning Brief", menu: "Utilities", placement: 2, neighbor: "Other"}.manifest()
	m.Fields[0].Default = "private-default"
	w, e := revisionFixture(t, m)
	if err := w.modCatalog().SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	w.mods.forms[e.ID].fields["name"].set("private-value")
	if !w.modChat("/mod edit Morning Brief") || w.menu != builderMenu {
		t.Fatal("cannot edit installed form", w.menu, w.notice)
	}
	revisionReply(t, w, `{"title":"New Morning","fields":[{"id":"name","label":"Your name","kind":"text"}],"template":"Welcome {name}","button":"Show"}`)
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil || !strings.Contains(w.question, `-   "title": "Morning Brief"`) || !strings.Contains(w.question, `+   "title": "New Morning"`) || !strings.Contains(w.question, "Chat") {
		t.Fatal("missing diff", w.question)
	}
	typeText(w, "n")
	if w.menu != builderMenu || string(mustRead(t, e.Path)) != e.Source {
		t.Fatal("cancel lost draft or wrote file")
	}
	typeText(w, "save")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	finishRevisionScan(t, w)
	next := w.modNamed(e.ID)
	if next == nil || next.Title != "New Morning" || next.After != m.After || next.Menu != m.Menu || next.Name != m.Name || next.Commands[0].ID != "greet" || next.Fields[0].Default != "private-default" || next.ChatEnabled || !next.CanRestore || w.active().Mod != e.ID {
		t.Fatal("bad revision", next, w.notice)
	}
	w.mods.path = e.Path
	for _, a := range w.modActions() {
		if a.label == "Restore previous version" {
			a.choose()
			typeText(w, "y")
			finishRevisionScan(t, w)
		}
	}
	if restored := w.modNamed(e.ID); restored == nil || restored.Source != e.Source || restored.ChatEnabled {
		t.Fatal("bad rollback", restored)
	}
}

func TestModRevisionDashboard(t *testing.T) {
	m, err := mod.Dashboard("Old", []mod.Component{{Kind: "text", Value: "Ready"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name, m.Menu = "pulse", "Pulse", "Project"
	w, e := revisionFixture(t, m)
	w.mods.path = e.Path
	w.menuAt(modDetailMenu)
	w.draft.set("private-chat")
	for _, a := range w.modActions() {
		if a.label == "Edit with Chat" {
			a.choose()
			break
		}
	}
	if w.menu != builderMenu || w.draft.text() != "private-chat" {
		t.Fatal("F9 revision unavailable", w.menu, w.notice)
	}
	revisionReply(t, w, roundTripDashboard)
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil || !strings.Contains(w.question, "Run tests") {
		t.Fatal("missing changed command", w.question)
	}
	typeText(w, "y")
	finishRevisionScan(t, w)
	next := w.modNamed(e.ID)
	if next == nil || next.Title != "Project Pulse" || next.Name != e.Name || next.Menu != e.Menu || next.Commands[0].Action != "test" || w.busy != "" {
		t.Fatal("dashboard unavailable", next, w.notice)
	}
}

func TestModRevisionStale(t *testing.T) {
	for _, phase := range []string{"send", "save"} {
		t.Run(phase, func(t *testing.T) {
			w, e := revisionFixture(t, modWizard{name: "Greeting", menu: "Mods"}.manifest())
			if !w.modChat("/mod edit greeting") || w.menu != builderMenu {
				t.Fatal(w.menu, w.notice)
			}
			if phase == "send" {
				typeText(w, "Change the title")
				keyboard(w, tcell.KeyEnter)
				w.parallel.stream = func(context.Context, agent.Request, func(string)) error { return nil }
			} else {
				revisionReply(t, w, validDesign)
				keyboard(w, tcell.KeyCtrlS)
				if w.confirm == nil {
					t.Fatal("missing diff")
				}
			}
			external := e.Source + " "
			if err := os.WriteFile(e.Path, []byte(external), 0600); err != nil {
				t.Fatal(err)
			}
			if phase == "send" {
				keyboard(w, tcell.KeyEnter)
			} else {
				typeText(w, "y")
			}
			if w.menu != builderMenu || w.mods.builder.replies != nil || !strings.Contains(w.notice, "changed") || string(mustRead(t, e.Path)) != external {
				t.Fatal("stale edit", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEscape)
			typeText(w, "y")
			if w.menu != "" || string(mustRead(t, e.Path)) != external {
				t.Fatal("discard failed")
			}
		})
	}
}

func TestModRevisionRejectsExecutableForms(t *testing.T) {
	w, e := revisionFixture(t, modWizard{name: "Checks", menu: "Mods", kind: 1}.manifest())
	if !w.modChat("/mod edit checks") || w.menu == builderMenu || w.notice == "" {
		t.Fatal("non-render form accepted")
	}
	w.mods.path = e.Path
	for _, a := range w.modActions() {
		if a.label == "Edit with Chat" {
			t.Fatal("non-render form offered")
		}
	}
}

func TestModRevisionAmbiguousName(t *testing.T) {
	w, e := revisionFixture(t, modWizard{name: "Morning", menu: "Mods"}.manifest())
	other := e
	other.Path = e.Path + ".other"
	other.ID = "another"
	w.mods.entries = append(w.mods.entries, other)
	w.modChat("/mod edit Morning")
	if w.menu == builderMenu || !strings.Contains(w.notice, "Multiple") {
		t.Fatal("ambiguous name selected a target", w.notice)
	}
	w.modChat("/mod edit morning")
	if w.menu != builderMenu {
		t.Fatal("exact ID unavailable", w.notice)
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm != nil || !strings.Contains(w.notice, "No changes") {
		t.Fatal("offered no-op save", w.notice)
	}
}

func TestModRevisionStaleResponse(t *testing.T) {
	w, e := revisionFixture(t, modWizard{name: "Greeting", menu: "Mods"}.manifest())
	w.modChat("/mod edit Greeting")
	w.parallel.stream = func(_ context.Context, _ agent.Request, emit func(string)) error { emit(validDesign); return nil }
	typeText(w, "Revise")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if b.replies == nil {
		t.Fatal("missing request", w.notice)
	}
	if err := w.modCatalog().SetEnabled(e.Path, false); err != nil {
		t.Fatal(err)
	}
	select {
	case reply := <-b.replies:
		w.receiveBuilder(reply)
	case <-time.After(3 * time.Second):
		t.Fatal("missing reply")
	}
	if b.history.Revision() != 1 || b.preview.entry.Title != "Greeting" || !strings.Contains(w.notice, "changed") {
		t.Fatal("disabled Mod accepted an update", w.notice)
	}
}

func TestModRevisionPreservesExistingOpenCommand(t *testing.T) {
	w, e := revisionFixture(t, modWizard{name: "Edit Greeting", menu: "Mods"}.manifest())
	keyboard(w, tcell.KeyF2)
	if !w.modChat("/mod edit Greeting") || w.active().Mod != e.ID || w.menu == builderMenu {
		t.Fatal("existing name no longer opens", w.notice)
	}
}

func TestModRevisionKeepsPlacementRequestLocal(t *testing.T) {
	w, _ := revisionFixture(t, modWizard{name: "Greeting", menu: "Mods"}.manifest())
	w.modChat("/mod edit Greeting")
	typeText(w, "Add a field. Put it under private menu.")
	keyboard(w, tcell.KeyEnter)
	if w.mods.builder.stage != builderChat || w.mods.builder.request.Prompt != "" || !strings.Contains(w.notice, "F9") {
		t.Fatal("placement was included in a request")
	}
}
