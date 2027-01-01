package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestPaneGuardComposer(t *testing.T) {
	for _, kind := range []string{"chat", "agent"} {
		t.Run(kind, func(t *testing.T) {
			w := settingsChat(t)
			n := &node{Pane: kind}
			if kind == "agent" {
				n.Agent = "codex"
			}
			w.layout = node{Split: "row", Ratio: 50, A: n, B: &node{Pane: "files"}}
			w.focus = 0
			draft := w.activeComposer()
			draft.set("@main")
			w.files = []string{"main.ferro"}
			state := w.completionTarget().state
			*state = completionState{query: "@main", selected: 1}
			w.prefs.Panes = map[string]paneBinding{kind: {Disabled: true}}
			w.pasting = true
			typeText(w, "x")
			keyboard(w, tcell.KeyEnter)
			keyboard(w, tcell.KeyTab)
			w.pasting = false
			if draft.text() != "@main" || w.focus != 0 || w.activeComposer() != nil {
				t.Fatal("paste reached a hidden composer")
			}
			keyboard(w, tcell.KeyTab)
			if w.focus != 1 || draft.text() != "@main" || state.query != "@main" || state.selected != 1 {
				t.Fatalf("Tab reached completion or did not navigate: %d %s %+v", w.focus, draft.text(), state)
			}
			keyboard(w, tcell.KeyBacktab)
			keyboard(w, tcell.KeyF5)
			if w.menu != "Settings" || w.focus != 0 || state.query != "@main" {
				t.Fatal("settings disturbed hidden autocomplete")
			}
		})
	}
}

func TestPaneGuardCommands(t *testing.T) {
	for _, kind := range []string{"chat", "source", "agent"} {
		t.Run(kind, func(t *testing.T) {
			w := settingsChat(t)
			w.layout = node{Pane: kind}
			if kind == "agent" {
				w.layout.Agent = "codex"
			}
			w.history = []turn{{who: "Codex", body: "private reply"}}
			w.parallel.session("codex").history = w.history
			w.active().local().scroll = 3
			w.draft.set("hidden draft")
			w.prefs.Panes = map[string]paneBinding{kind: {Dashboard: "missing", Path: "missing"}}
			keyboard(w, tcell.KeyCtrlP)
			if w.menu != "Commands" {
				t.Fatal("no command palette")
			}
			settingRow(t, w, "Settings")
			settingRow(t, w, "Change pane")
			for _, row := range w.options() {
				switch row.label {
				case "Find in transcript", "Next exchange", "Previous exchange", "Jump to latest", "Attach agent answer to Chat", "Copy last reply", "Copy code block", "Open cited location", "Find in source", "Pin or unpin source", "Ask selected agents", "Attach selected source", "Attach last result":
					t.Errorf("offered hidden action %q", row.label)
				case "Generate a layout", "Search prompt history", "Start a new conversation", "Resume saved Chat", "Save Chat locally":
					if kind == "chat" {
						t.Errorf("offered hidden chat action %q", row.label)
					}
				}
			}
			keyboard(w, tcell.KeyCtrlK)
			if w.menu == "Ask agents" || w.query.text() == "hidden draft" {
				t.Fatal("hidden context reached comparison through command palette")
			}
		})
	}
}

func TestPaneGuardDashboardReappears(t *testing.T) {
	p := newPointerTest(t, "Tools")
	w := p.workspace
	m, err := decodeDashboardDesign(roundTripDashboard)
	if err != nil {
		t.Fatal(err)
	}
	e := mod.Entry{Manifest: m, Path: "one", Digest: "first"}
	w.mods.entries = []mod.Entry{e}
	w.reconcileForm(e)
	w.prefs.Panes = map[string]paneBinding{"tools": {Dashboard: e.ID, Path: e.Path}}
	w.ready["test"] = true
	p.paint(p.screen)
	w.mods.entries[0].Problem = "bad edit"
	p.paint(p.screen)
	if w.boundDashboard(w.active()) != nil {
		t.Fatal("invalid dashboard available")
	}
	w.mods.entries[0].Problem = ""
	w.mods.entries[0].Digest = "second"
	w.reconcileForm(w.mods.entries[0])
	p.paint(p.screen)
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil || w.busy != "" || !strings.Contains(w.notice, "Choose") {
		t.Fatal("replacement bypassed reselection", w.notice)
	}
}

func TestPaneGuardHiddenDestination(t *testing.T) {
	w := settingsChat(t)
	w.layout = node{Pane: "files"}
	w.prefs.Panes = map[string]paneBinding{"chat": {Disabled: true}, "agent": {Disabled: true}}
	keyboard(w, tcell.KeyCtrlK)
	if w.menu == "Ask agents" {
		t.Error("opened a request for disabled agent panes")
	}
	keyboard(w, tcell.KeyCtrlP)
	for _, row := range w.options() {
		switch row.label {
		case "Generate a layout", "Search prompt history", "Attach selected source", "Attach last result", "Ask selected agents":
			t.Errorf("action targets hidden pane %q", row.label)
		}
	}
	keyboard(w, tcell.KeyEscape)
	delete(w.prefs.Panes, "chat")
	keyboard(w, tcell.KeyCtrlP)
	settingRow(t, w, "Search prompt history")
}

func TestPaneGuardHiddenAttachmentEndpoints(t *testing.T) {
	p := errorsPane(t)
	w := p.workspace
	w.prefs.Panes = map[string]paneBinding{"chat": {Disabled: true}}
	keyboard(w, tcell.KeyCtrlG)
	if w.attachment != "" || w.active().Pane != "output" {
		t.Fatal("diagnostic attached to unavailable Chat")
	}
	w.show("files")
	w.prefs.Panes = map[string]paneBinding{"source": {Disabled: true}}
	keyboard(w, tcell.KeyCtrlG)
	if w.attachment != "" || w.active().Pane != "files" {
		t.Fatal("hidden source used by fallback attachment")
	}
}
