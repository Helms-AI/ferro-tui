package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuiltinSettingsStyles(t *testing.T) {
	w := settingsChat(t)
	w.menuAt("Settings")
	w.prefs.Mode, w.prefs.priorMode = "Auto edit", "Read only"
	for _, label := range []string{"Settings style", "Diagnostics style"} {
		row := settingRow(t, w, label)
		if row.detail != "Standard" {
			t.Fatal(label, row.detail)
		}
		row.choose()
		if settingRow(t, w, label).detail != "Compact" {
			t.Fatal(label)
		}
	}
	if settingRow(t, w, "Pane bindings").detail != "" || settingRow(t, w, "Edit policy").detail != "Auto edit" || settingRow(t, w, "Model").detail != "CLI default" {
		t.Fatal("compact settings lost policy or provider values")
	}
	saved, err := loadSettings(w.config)
	if err != nil || saved.Mode != "Read only" {
		t.Fatal("session approval persisted", err, saved.Mode)
	}
	w.prefs = saved
	for _, label := range []string{"Settings style", "Diagnostics style"} {
		row := settingRow(t, w, label)
		if row.detail != "Compact" {
			t.Fatal("style did not persist", label)
		}
		row.choose()
		if settingRow(t, w, label).detail != "Standard" {
			t.Fatal("style did not reset", label)
		}
	}
	if settingRow(t, w, "Pane bindings").detail == "" {
		t.Fatal("missing binding details")
	}
}

func TestBuiltinSettingsStyleSaveFailure(t *testing.T) {
	w := settingsChat(t)
	w.menuAt("Settings")
	if err := os.Mkdir(filepath.Join(w.config, "settings.json"), 0700); err != nil {
		t.Fatal(err)
	}
	settingRow(t, w, "Settings style").choose()
	if settingRow(t, w, "Settings style").detail != "Standard" || !strings.Contains(w.notice, "save") {
		t.Fatal("failed preference applied", w.notice)
	}
}

func TestBuiltinSettingsCompactDiagnostics(t *testing.T) {
	p := errorsPane(t)
	w := p.workspace
	w.menuAt("Settings")
	settingRow(t, w, "Diagnostics style").choose()
	w.menuAt("")
	screen := composerScreen(t, 60, 8)
	ink := painter{screen, defaults().palette(), 60, 8}
	w.paintOutput(ink, rect{1, 1, 50, 5}, w.active(), true)
	screen.Show()
	text := screenText(screen)
	if w.diagnostics.page != 4 || !strings.Contains(text, "main.ferro:3:4  Unknown function") || !strings.Contains(text, "1 / 2   r Full output") {
		t.Fatal(text, w.diagnostics.page)
	}
	typeText(w, "r")
	if !w.diagnostics.raw {
		t.Fatal("raw output unavailable")
	}
	typeText(w, "r")
	w.clickDiagnostic(tile{rect: rect{1, 1, 50, 7}}, 1)
	if w.active().Pane != "source" || w.active().local().line != 3 {
		t.Fatal("click targeted wrong compact row")
	}
}

func TestBuiltinSettingsRunHistorySnapshot(t *testing.T) {
	w := settingsChat(t)
	w.runs.active = true
	w.busy = "Build"
	w.runs.latest = []runEntry{{id: "check", label: "Check"}}
	w.runs.revision = 1
	w.menuAt("Runs")
	s := w.runHistorySnapshot()
	w.busy = ""
	w.runs.active = false
	w.runs.latest[0].label = "Different"
	rows := s.rows(60)
	if len(rows) != 2 || rows[0].label != "Build" || rows[0].detail != "Live" || rows[1].label != "Check" || !strings.Contains(rows[1].detail, "Stale") || rows[1].choose != nil {
		t.Fatal(rows)
	}
	if narrow := s.rows(40); narrow[1].detail == rows[1].detail {
		t.Fatal("narrow runs retained timestamp")
	}
}

func TestBuiltinSettingsProviderSnapshot(t *testing.T) {
	w := settingsChat(t)
	w.agents[0].Path = "/private/agent"
	s := w.settingsSnapshot()
	entries := w.providerMenu()
	w.prefs.Agent = "claude"
	w.agents[0].Name = "changed"
	if s.providerID != "codex" || s.providerName != "Codex" || s.effort != "Default" || len(entries) != 4 || entries[0] != (providerMenuEntry{"codex", "Codex", "Current"}) || entries[3].id != "offline" {
		t.Fatal(s, entries)
	}
	w.menuAt("Agent")
	w.busy = "Running"
	settingRow(t, w, "Offline").choose()
	if w.prefs.Agent != "claude" || w.notice != "Finish the task first" {
		t.Fatal("busy provider guard lost")
	}
}

func TestProviderPresentationSwitch(t *testing.T) {
	w := settingsChat(t)
	w.menuAt("Settings")
	original := w.providerMenu()
	w.prefs.Models = map[string]string{"codex": "model-a"}
	settingRow(t, w, "Agent list").choose()
	saved, err := loadSettings(w.config)
	if err != nil {
		t.Fatal(err)
	}
	w.prefs = saved
	shown := w.providerMenu()
	if len(shown) != len(original) || shown[0].id != "codex" || shown[0].detail != "Current · model-a" || shown[len(shown)-1] != original[len(original)-1] {
		t.Fatal("provider identity or model display changed", shown)
	}
	settingRow(t, w, "Agent list").choose()
	if w.providerMenu()[0] != original[0] || w.prefs.Agent != "codex" {
		t.Fatal("provider switch or view failed to restore")
	}
}
