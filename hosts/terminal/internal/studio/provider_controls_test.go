package studio

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func settingsChat(t *testing.T) *workspace {
	t.Helper()
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}, {ID: "ollama", Name: "Ollama"}}
	w.prefs.Agent = "codex"
	return w
}

func setViaChat(w *workspace, command string) {
	typeText(w, command)
	keyboard(w, tcell.KeyEnter)
}

func settingRow(t *testing.T, w *workspace, label string) option {
	t.Helper()
	for i, row := range w.options() {
		if row.label == label {
			w.choice = i
			return row
		}
	}
	t.Fatalf("missing %q in %q", label, w.menu)
	return option{}
}

func TestProviderCommandsValidateAndPersist(t *testing.T) {
	w := settingsChat(t)
	for _, command := range []string{"/model --bogus", "/model two names", "/effort impossible", "/effort max"} {
		setViaChat(w, command)
		if w.draft.text() != command || w.prefs.Models["codex"] != "" || !strings.Contains(w.notice, "Invalid") {
			t.Fatalf("invalid setting must stay editable: %q %q", w.draft.text(), w.notice)
		}
		keyboard(w, tcell.KeyCtrlU)
	}
	setViaChat(w, "/model CODEX-Model:1")
	setViaChat(w, "/effort high")
	if w.prefs.Models["codex"] != "CODEX-Model:1" || w.draft.text() != "" || w.busy != "" {
		t.Fatal("valid setting failed", w.prefs.Models, w.notice)
	}
	keyboard(w, tcell.KeyF5)
	if settingRow(t, w, "Reasoning effort").detail != "High" || settingRow(t, w, "Model").detail != "CODEX-Model:1" {
		t.Fatal("F5 settings out of sync")
	}
	keyboard(w, tcell.KeyEscape)
	w.pick("claude")
	setViaChat(w, "/effort Low")
	setViaChat(w, "/model claude-name")
	saved, err := loadSettings(w.config)
	if err != nil {
		t.Fatal(err)
	}
	w.prefs = saved
	keyboard(w, tcell.KeyF5)
	if settingRow(t, w, "Reasoning effort").detail != "Low" {
		t.Fatal("Claude preference not saved")
	}
	keyboard(w, tcell.KeyEscape)
	w.pick("codex")
	keyboard(w, tcell.KeyF5)
	if settingRow(t, w, "Reasoning effort").detail != "High" || settingRow(t, w, "Model").detail != "CODEX-Model:1" {
		t.Fatal("Claude changed Codex settings")
	}
	keyboard(w, tcell.KeyEscape)
	setViaChat(w, "/model default")
	setViaChat(w, "/effort default")
	keyboard(w, tcell.KeyF5)
	if w.prefs.Models["codex"] != "" || settingRow(t, w, "Reasoning effort").detail != "Default" {
		t.Fatal("could not restore provider defaults")
	}
}

func TestProviderPickerAndLegacyEffort(t *testing.T) {
	w := settingsChat(t)
	if err := os.WriteFile(filepath.Join(w.config, "settings.json"), []byte(`{"Agent":"codex","Effort":"Medium","Models":{"codex":"custom"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	var err error
	if w.prefs, err = loadSettings(w.config); err != nil {
		t.Fatal(err)
	}
	setViaChat(w, "/effort")
	if !strings.Contains(w.menu, "Codex") {
		t.Fatal("picker has no provider", w.menu)
	}
	settingRow(t, w, "High")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "" {
		t.Fatal("picker did not return to Chat")
	}
	setViaChat(w, "/model")
	if !strings.Contains(w.menu, "Codex") {
		t.Fatal("missing model picker", w.menu)
	}
	settingRow(t, w, "Enter model name")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlU)
	setViaChat(w, "bad name")
	if w.input == nil || w.query.text() != "bad name" || !strings.Contains(w.notice, "Invalid") || w.prefs.Models["codex"] != "custom" {
		t.Fatal("lost invalid model edit", w.notice, w.query.text())
	}
	keyboard(w, tcell.KeyCtrlU)
	setViaChat(w, "valid")
	if w.prefs.Models["codex"] != "valid" {
		t.Fatal("corrected input lost")
	}
	w.pick("claude")
	keyboard(w, tcell.KeyF5)
	if settingRow(t, w, "Reasoning effort").detail != "Medium" {
		t.Fatal("legacy setting lost")
	}
	settingRow(t, w, "Reasoning effort")
	keyboard(w, tcell.KeyEnter)
	settingRow(t, w, "Default")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Settings" || settingRow(t, w, "Reasoning effort").detail != "Default" {
		t.Fatal("F5 picker did not restore the correct row")
	}
}

func TestProviderControlsOfflineAndOllama(t *testing.T) {
	w := settingsChat(t)
	w.pick("offline")
	setViaChat(w, "/model custom")
	if w.draft.text() == "" || !strings.Contains(w.notice, "agent") {
		t.Fatal("offline model applied", w.notice)
	}
	keyboard(w, tcell.KeyCtrlU)
	w.pick("ollama")
	setViaChat(w, "/model remote:cloud")
	if w.prefs.Models["ollama"] != "" || w.draft.text() == "" || !strings.Contains(w.notice, "Invalid") {
		t.Fatal("cloud model setting accepted", w.notice)
	}
	keyboard(w, tcell.KeyCtrlU)
	setViaChat(w, "/effort high")
	if w.draft.text() == "" || !strings.Contains(w.notice, "Ollama") {
		t.Fatal("effort accepted for Ollama", w.notice)
	}
	keyboard(w, tcell.KeyCtrlU)
	setViaChat(w, "/model library/local:9b")
	if w.prefs.Models["ollama"] != "library/local:9b" {
		t.Fatal("local model setting rejected", w.notice)
	}
}

func TestSideSlashCommandsStayLocal(t *testing.T) {
	p := comparison(t)
	w := p.workspace
	defer w.parallel.stop()
	w.prefs.Agent = "codex"
	w.parallel.stream = func(context.Context, agent.Request, func(string)) error { return nil }
	keyboard(w, tcell.KeyTab)
	s := w.parallel.session("claude")
	for _, cmd := range []string{"/unknown action", "/new not-an-argument", "/check", "/effort bogus"} {
		setViaChat(w, cmd)
		if s.cancel != nil || s.draft.text() != cmd || w.notice == "" {
			t.Fatal("side command sent or discarded", cmd, w.notice)
		}
		keyboard(w, tcell.KeyCtrlU)
	}
	setViaChat(w, "/details")
	if w.menu != detailsMenu || w.inspector.id != "claude" || s.draft.text() != "" || w.provider().ID != "codex" {
		t.Fatal("wrong inspector or recipient", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	setViaChat(w, "/help")
	if w.menu != "Shortcuts" {
		t.Fatal("side help sent")
	}
	keyboard(w, tcell.KeyEscape)
	s.history = []turn{{who: "You", body: "earlier"}}
	setViaChat(w, "/new")
	if len(s.history) != 0 || s.cancel != nil {
		t.Fatal("side reset did not stay local")
	}
}

func TestSideUsesOwnModelAndEffort(t *testing.T) {
	p := comparison(t)
	w := p.workspace
	defer w.parallel.stop()
	w.prefs.Agent = "codex"
	requests := make(chan agent.Request, 3)
	w.parallel.stream = func(_ context.Context, req agent.Request, emit func(string)) error {
		requests <- req
		emit("OK")
		return nil
	}
	keyboard(w, tcell.KeyTab)
	setViaChat(w, "/model claude-custom")
	setViaChat(w, "/effort max")
	setViaChat(w, "hello")
	select {
	case req := <-requests:
		if req.Model != "claude-custom" || req.Effort != "max" || strings.Contains(req.Prompt, "/model") || !strings.Contains(req.Prompt, "hello") || w.prefs.Models["codex"] != "" {
			t.Fatal("incorrect provider options or local commands forwarded", req.Model, req.Effort)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("pending request")
	}
}

func TestProviderChangePausesQueuedTurn(t *testing.T) {
	for _, cmd := range []string{"/model another", "/effort high"} {
		t.Run(cmd, func(t *testing.T) {
			w := queueTwo(t)
			setViaChat(w, cmd)
			if w.draft.text() != "" {
				t.Error("setting not handled", w.notice)
				w.draft.set("")
			}
			finishChat(t, w, false)
			if len(w.history) != 2 || !w.chat.held || len(w.chat.queue) != 2 {
				t.Fatal("pending prompts sent to changed provider settings")
			}
		})
	}
}

func TestSettingsChatSuggestions(t *testing.T) {
	w := settingsChat(t)
	for _, cmd := range []string{"/model", "/effort", "/copy"} {
		w.draft.set(cmd)
		rows, _ := w.completions()
		if len(rows) == 0 || rows[0].label != cmd {
			t.Errorf("%s not suggested", cmd)
		}
	}
	w.draft.set("")
	w.pick("ollama")
	w.draft.set("/effort")
	if rows, _ := w.completions(); len(rows) != 0 {
		t.Fatal("unsupported effort suggested")
	}
}

func TestModelPickerOffersReportedModelOnlyForRequestedProvider(t *testing.T) {
	w := settingsChat(t)
	w.details = agent.Details{ProviderID: "codex", Model: "codex-reported"}
	w.parallel.session("claude").details = agent.Details{ProviderID: "claude", Model: "claude-reported"}
	setViaChat(w, "/model")
	settingRow(t, w, "codex-reported")
	for _, row := range w.options() {
		if row.label == "claude-reported" {
			t.Fatal("cross-provider model")
		}
	}
	keyboard(w, tcell.KeyEnter)
	if w.prefs.Models["codex"] != "codex-reported" {
		t.Fatal("failed to select reported model")
	}
}

func TestModelPickerStableDuringProviderUpdates(t *testing.T) {
	w := settingsChat(t)
	setViaChat(w, "/model")
	settingRow(t, w, "Enter model name")
	w.details = agent.Details{ProviderID: "codex", Model: "late-report"}
	keyboard(w, tcell.KeyEnter)
	if w.input == nil || w.prefs.Models["codex"] != "" {
		t.Fatal("incoming report changed the action under the cursor")
	}
	keyboard(w, tcell.KeyEscape)
	setViaChat(w, "/model")
	settingRow(t, w, "late-report")
}

func TestProviderEffortLegacyAndExtendedCodes(t *testing.T) {
	w := settingsChat(t)
	w.prefs.Effort = "High"
	setViaChat(w, "/effort xhigh")
	keyboard(w, tcell.KeyF5)
	if settingRow(t, w, "Reasoning effort").detail != "Extra high" {
		t.Fatal("unreadable extra effort option")
	}
	keyboard(w, tcell.KeyEscape)
	w.pick("claude")
	setViaChat(w, "/effort default")
	saved, err := loadSettings(w.config)
	if err != nil || saved.requestEffort("codex") != "xhigh" || saved.requestEffort("claude") != "" || saved.requestEffort("ollama") != "" {
		t.Fatal("provider effort fallback or wire code wrong", err)
	}
}

func TestProviderControlMainRequestUsesSelectedSettings(t *testing.T) {
	w := settingsChat(t)
	scriptedChat(t, w, "done", false)
	program := w.agents[0].Path
	initial, err := os.ReadFile(program)
	if err != nil {
		t.Fatal(err)
	}
	script := strings.Replace(string(initial), "#!/bin/sh\n", "#!/bin/sh\nprintf '%s\\n' \"$@\" >options\n", 1)
	if err := os.WriteFile(program, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	setViaChat(w, "/model case-Preserved")
	setViaChat(w, "/effort xhigh")
	setViaChat(w, "say hello")
	finishChat(t, w, false)
	args := string(mustRead(t, filepath.Join(w.dir, "options")))
	if !strings.Contains(args, "--model\ncase-Preserved\n") || !strings.Contains(args, "--effort\nxhigh\n") || len(w.history) != 2 {
		t.Fatal("missing model or effort, or local commands leaked")
	}
}
