package studio

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

const roundTripDashboard = `{"title":"Project Pulse","view":[{"kind":"metric","binding":"run.build"},{"kind":"metric","binding":"run.test"},{"kind":"button","action":"test"}]}`

func TestDashboardBuilderRoundTrip(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	w.prefs.ModDirectory = filepath.Join(w.config, "mods")
	w.parallel.stream = func(_ context.Context, _ agent.Request, emit func(string)) error {
		emit(roundTripDashboard)
		return nil
	}
	w.runs.facts = map[string]runObservation{"build": {outcome: "build-proof", at: time.Now()}}
	w.draft.set("Build a Mod for a project dashboard")
	w.submit()
	b := &w.mods.builder
	defer b.stop()
	if b.stage != builderReview || strings.Contains(b.request.Prompt, "build-proof") {
		t.Fatal("wrong review")
	}
	keyboard(w, tcell.KeyEnter)
	select {
	case reply := <-b.replies:
		w.receiveBuilder(reply)
	case <-time.After(4 * time.Second):
		t.Fatal("timeout")
	}
	if b.history.Revision() != 1 {
		t.Fatal("dashboard rejected", w.notice)
	}
	keyboard(w, tcell.KeyTab)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "build-proof") {
		t.Fatal("missing preview", screenText(p.screen))
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil || w.busy != "" || w.menu != builderMenu {
		t.Fatal("preview launched action")
	}
	keyboard(w, tcell.KeyTab)
	typeText(w, "Keep it under Development")
	keyboard(w, tcell.KeyEnter)
	m := w.mods.wizard.manifest()
	if m.SchemaVersion != 2 || m.Menu != "Development" || m.ID != "project-pulse" {
		t.Fatal(m)
	}
	keyboard(w, tcell.KeyEnter)
	defer w.mods.stop()
	timeout := time.After(5 * time.Second)
	for w.mods.events != nil {
		select {
		case event := <-w.mods.events:
			w.receiveMods(event)
		case <-timeout:
			t.Fatal("scan timed out")
		}
	}
	if w.active().Mod != "project-pulse" {
		t.Fatal("save failed", w.notice)
	}
	w.runs.facts["build"] = runObservation{outcome: "updated-proof", at: time.Now()}
	w.bin = t.TempDir()
	if err := os.WriteFile(filepath.Join(w.bin, "ferro"), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	w.ready["test"] = true
	w.zoom = true
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "updated-proof") || !w.hasDashboard() {
		t.Fatal("no live dashboard", screenText(p.screen))
	}

	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.busy != "" {
		t.Fatal("expected single-run confirmation", w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.confirm != nil || w.busy != "" {
		t.Fatal("cancel started a run")
	}
}

func TestDashboardChatDestination(t *testing.T) {
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	if !w.modChat("Build me a project dashboard with build status. Put it under Development.") || w.mods.builder.stage != builderReview {
		t.Fatal("did not enter builder")
	}
	b := &w.mods.builder
	if strings.Contains(b.request.Prompt, "Development") || !strings.Contains(b.request.Prompt, "dashboard with build status") {
		t.Fatal("incorrect design context")
	}
	m, err := decodeDashboardDesign(roundTripDashboard)
	if err != nil {
		t.Fatal(err)
	}
	b.stage = builderWaiting
	w.previewDashboard(m)
	if b.partial == nil || b.history.Revision() != 0 {
		t.Fatal("partial should not commit")
	}
	keyboard(w, tcell.KeyEscape)
	if b.partial != nil || b.history.Revision() != 0 {
		t.Fatal("cancel left partial")
	}
	if err := b.history.Push(m); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.mods.wizard.menu != "Development" {
		t.Fatal("destination lost")
	}
}

func TestDashboardReplacementNeedsSelection(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	m, err := decodeDashboardDesign(roundTripDashboard)
	if err != nil {
		t.Fatal(err)
	}
	e := mod.Entry{Manifest: m, Path: "one", Digest: "first"}
	w.mods.entries = []mod.Entry{e}
	w.reconcileForm(e)
	w.layout = node{Pane: "mod", Mod: e.ID}
	w.ready["test"] = true
	w.runs.facts = map[string]runObservation{"build": {outcome: "known-good", at: time.Now()}}
	p.paint(p.screen)
	w.mods.entries[0].Problem = "bad edit"
	p.paint(p.screen)
	if s := screenText(p.screen); !strings.Contains(s, "known-good") || !strings.Contains(s, "Paused") {
		t.Fatal("lost last good dashboard")
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil || w.busy != "" {
		t.Fatal("paused dashboard accepted action")
	}
	w.mods.entries[0].Problem = ""
	w.mods.entries[0].Digest = "second"
	w.reconcileForm(w.mods.entries[0])
	p.paint(p.screen)
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil || w.busy != "" || !strings.Contains(w.notice, "Choose") {
		t.Fatal("stale enter", w.notice)
	}
}

func TestDashboardDestinationInsideBuilder(t *testing.T) {
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	w.modChat("/mod build")
	typeText(w, "A project dashboard. Put it under Development.")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if b.destination != "Development" || strings.Contains(b.request.Prompt, "Development") {
		t.Fatal("menu leaked to design prompt")
	}
}
