package studio

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func selectPolicyRow(t *testing.T, w *workspace, label string) {
	t.Helper()
	for index, row := range w.options() {
		if row.label == label {
			w.choice = index
			keyboard(w, tcell.KeyEnter)
			return
		}
	}
	t.Fatalf("missing %q in %q", label, w.menu)
}

func selectPolicy(t *testing.T, w *workspace, mode string) {
	t.Helper()
	keyboard(w, tcell.KeyF5)
	selectPolicyRow(t, w, "Edit policy")
	selectPolicyRow(t, w, mode)
}

func checkStoredPolicy(t *testing.T, dir, mode string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var saved preferences
	if err := json.Unmarshal(b, &saved); err != nil || saved.Mode != mode {
		t.Fatalf("expected %q on disk, got %q (%v)", mode, saved.Mode, err)
	}
}

func TestEditPolicySessionAndRestart(t *testing.T) {
	for _, mode := range []string{"Review", "Read only"} {
		t.Run(mode, func(t *testing.T) {
			w := fixture(t)
			w.prefs.Agent = "offline"
			w.prefs.Mode = mode
			w.persist()
			selectPolicy(t, w, "Auto edit")
			if w.confirm == nil || !strings.Contains(w.question, "this session") || w.prefs.Mode != mode {
				t.Fatal("missing session confirmation")
			}
			typeText(w, "n")
			if w.prefs.Mode != mode {
				t.Fatal("cancellation changed edit policy")
			}
			selectPolicy(t, w, "Auto edit")
			typeText(w, "y")
			if w.prefs.Mode != "Auto edit" {
				t.Fatal("opt-in was ignored")
			}
			checkStoredPolicy(t, w.config, mode)
			keyboard(w, tcell.KeyF5)
			selectPolicyRow(t, w, "Theme")
			w.saveAs("Morning")
			checkStoredPolicy(t, w.config, mode)
			if w.prefs.Mode != "Auto edit" {
				t.Fatal("settings write ended this session")
			}
			reloaded, err := loadSettings(w.config)
			if err != nil {
				t.Fatal(err)
			}
			next := newWorkspace(w.dir, w.config, w.bin, reloaded, nil)
			if next.prefs.Mode != mode || next.prefs.Theme != w.prefs.Theme || next.prefs.Layouts["Morning"].Split == "" {
				t.Fatal("restart lost the saved policy or unrelated settings")
			}
		})
	}
}

func TestEditPolicySerialization(t *testing.T) {
	p := defaults()
	p.Mode = "Auto edit"
	b, err := json.Marshal(p)
	if err != nil || strings.Contains(string(b), "Auto edit") || p.Mode != "Auto edit" {
		t.Fatal("preferences serialization exposed or changed session approval")
	}
	dir := t.TempDir()
	if err := p.save(dir); err != nil {
		t.Fatal(err)
	}
	checkStoredPolicy(t, dir, "Review")
}

func TestEditPolicyMigration(t *testing.T) {
	cfg := t.TempDir()
	path := filepath.Join(cfg, "settings.json")
	if err := os.WriteFile(path, []byte(`{"Mode":"Auto edit","Start":"Project","Effort":"High","Agent":"offline"}`), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := loadSettings(cfg)
	if err != nil || p.Mode != "Review" {
		t.Fatal("legacy approval still active", err)
	}
	w := newWorkspace(t.TempDir(), cfg, "", p, nil)
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if view := screenText(s); !strings.Contains(view, "Auto edit") || !strings.Contains(view, "Review") {
		t.Fatal("migration was silent", view)
	}
	checkStoredPolicy(t, cfg, "Review")
	p, err = loadSettings(cfg)
	if err != nil || p.Start != "Project" || p.Agent != "offline" || p.Effort != "High" {
		t.Fatal("migration lost other settings", err)
	}
	if next := newWorkspace(w.dir, cfg, "", p, nil); strings.Contains(next.notice, "Auto edit") {
		t.Fatal("migration notice repeated on a later launch")
	}
}

func TestEditPolicyMigrationSaveError(t *testing.T) {
	cfg := t.TempDir()
	path := filepath.Join(cfg, "settings.json")
	if err := os.WriteFile(path, []byte(`{"Mode":"Auto edit","Agent":"offline"}`), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := loadSettings(cfg)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate a settings write failure even when running as root.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	w := newWorkspace(t.TempDir(), cfg, "", p, nil)
	if w.prefs.Mode != "Review" || !strings.Contains(w.notice, "Review") || !strings.Contains(w.notice, "save") {
		t.Fatalf("migration failure must keep Review and explain it, got %q", w.notice)
	}
	if leftovers, err := os.ReadDir(cfg); err != nil || len(leftovers) != 1 || !leftovers[0].IsDir() {
		t.Fatal("migration replaced an invalid target or leaked a temporary file")
	}
}

func TestEditPolicyKeepsPendingProposal(t *testing.T) {
	w, path := hunkFixture(t, "Review")
	pending := w.edits.pending
	keyboard(w, tcell.KeyF5)
	selectPolicyRow(t, w, "Edit policy")
	if w.edits.pending != pending || w.proposal.kind != "diff" || w.prefs.Mode != "Review" || !strings.Contains(w.notice, "F6") {
		t.Fatal("policy change dropped a pending edit without warning")
	}
	checkFile(t, path, initialText)
	keyboard(w, tcell.KeyF6)
	typeText(w, "d")
	w.answer(dashboardProposal)
	selectPolicy(t, w, "Read only")
	if w.prefs.Mode != "Read only" || w.proposal.kind != "ferro-ui" {
		t.Fatal("unrelated layout lost on edit policy change")
	}
	checkStoredPolicy(t, w.config, "Read only")
}

func TestEditPolicySessionCues(t *testing.T) {
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	s := composerScreen(t, 40, 14)
	selectPolicy(t, w, "Auto edit")
	w.paint(s)
	if text := screenText(s); !strings.Contains(text, "Allow this session") || strings.Contains(text, "Approve once") {
		t.Fatal("approval duration is unclear", text)
	}
	typeText(w, "y")
	keyboard(w, tcell.KeyEscape)
	for _, cols := range []int{40, 72, 120} {
		s.SetSize(cols, 14)
		w.paint(s)
		if !strings.Contains(screenText(s), "Auto edit") {
			t.Errorf("active Auto edit hidden at %d columns", cols)
		}
	}
	if !strings.Contains(shortcuts, "this session") {
		t.Error("shortcuts do not explain temporary approval")
	}
}

func TestEditPolicyCannotSaveUserChoice(t *testing.T) {
	w := fixture(t)
	selectPolicy(t, w, "Auto edit")
	typeText(w, "y")
	if err := os.Mkdir(filepath.Join(w.config, "settings.json"), 0700); err != nil {
		t.Fatal(err)
	}
	selectPolicy(t, w, "Read only")
	if w.prefs.Mode != "Read only" || !strings.Contains(w.notice, "Cannot save") || !strings.Contains(w.notice, "this session") {
		t.Fatalf("failed save must still revoke Auto edit and explain the session-only change, got %q", w.notice)
	}
}

func TestEditPolicyInvalidLegacySettingsStayUntouched(t *testing.T) {
	cfg := t.TempDir()
	path := filepath.Join(cfg, "settings.json")
	const bad = `{"Mode":"Auto edit","Start":"missing"}`
	if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
		t.Fatal(err)
	}
	if p, err := loadSettings(cfg); err == nil || p.Mode != "Review" {
		t.Fatal("invalid settings were accepted")
	}
	checkFile(t, path, bad)
}

func TestEditPolicyApprovalBoundaries(t *testing.T) {
	w := fixture(t)
	selectPolicy(t, w, "Auto edit")
	if !strings.Contains(w.question, "handoff") || !strings.Contains(w.question, "review") {
		t.Fatal("approval does not distinguish manual handoff review")
	}
	w.pasting = true
	typeText(w, "y")
	w.pasting = false
	if w.confirm == nil || w.prefs.Mode != "Review" {
		t.Fatal("pasted input enabled Auto edit")
	}
	typeText(w, "y")
	if _, err := os.Stat(filepath.Join(w.config, "settings.json")); !os.IsNotExist(err) {
		t.Fatal("enabling temporary approval wrote settings")
	}
	selectPolicy(t, w, "Review")
	checkStoredPolicy(t, w.config, "Review")
	if w.prefs.Mode != "Review" || w.options()[w.choice].label != "Edit policy" {
		t.Fatal("switching back should restore focus to the edit policy setting")
	}
}

func TestEditPolicyApprovalBelongsToOneWorkspace(t *testing.T) {
	w := fixture(t)
	w.prefs.Mode = "Read only"
	selectPolicy(t, w, "Auto edit")
	typeText(w, "y")
	other := newWorkspace(t.TempDir(), w.config, w.bin, w.prefs, nil)
	if other.prefs.Mode != "Read only" || w.prefs.Mode != "Auto edit" {
		t.Fatal("session approval followed preferences into another workspace")
	}
}

func TestEditPolicyPickerAtTerminalWidths(t *testing.T) {
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent, w.prefs.Mode = "codex", "Read only"
	selectPolicy(t, w, "Auto edit")
	typeText(w, "y")
	s := composerScreen(t, 40, 14)
	for _, cols := range []int{40, 72, 110, 122} {
		s.SetSize(cols, 14)
		keyboard(w, tcell.KeyF5)
		w.paint(s)
		if text := screenText(s); strings.Count(text, "Auto edit") != 1 || !strings.Contains(text, "Read only") {
			t.Fatalf("settings should show one active mode and the startup policy at %d columns\n%s", cols, text)
		}
		selectPolicyRow(t, w, "Edit policy")
		w.paint(s)
		if text := screenText(s); strings.Count(text, "Auto edit") != 1 || !strings.Contains(text, "Session only") {
			t.Fatalf("approval lifetime missing or duplicated at %d columns\n%s", cols, text)
		}
	}
}

func TestEditPolicyConfirmationScope(t *testing.T) {
	w := fixture(t)
	keyboard(w, tcell.KeyF5)
	selectPolicyRow(t, w, "Edit policy")
	w.ask("Replace pending proposal?", func() {})
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if text := screenText(s); strings.Contains(text, "Allow this session") || !strings.Contains(text, "Approve once") {
		t.Fatal("unrelated prompts must not request session approval")
	}
}
