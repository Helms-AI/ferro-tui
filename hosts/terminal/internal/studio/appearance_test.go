package studio

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func writeAppearance(t *testing.T, dir, contents string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	tmp := filepath.Join(dir, ".next")
	if err := os.WriteFile(tmp, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, filepath.Join(dir, "appearance.json")); err != nil {
		t.Fatal(err)
	}
}

func appearanceJSON(id, mode string, revision int) string {
	return fmt.Sprintf(`{"schema_version":1,"theme":%q,"mode":%q,"density":"comfortable","motion":"system","revision":%d}`, id, mode, revision)
}

func appearanceWorkspace(t *testing.T, config string) *workspace {
	t.Helper()
	p, err := loadSettings(config)
	if err != nil {
		t.Fatal(err)
	}
	return newWorkspace(t.TempDir(), config, "", p, nil)
}

func TestSharedAppearanceStartupAndRefresh(t *testing.T) {
	home, config := t.TempDir(), t.TempDir()
	t.Setenv("FERRO_THEME_HOME", home)
	writeAppearance(t, home, appearanceJSON("paper", "light", 1))
	w := appearanceWorkspace(t, config)
	if got := w.displayPalette(); got.ID != "paper" || w.settingsSnapshot().theme != got.Name {
		t.Fatalf("expected Paper on startup, got %s", got.ID)
	}
	w.prefs.Agent = "offline"
	w.persist()
	writeAppearance(t, home, appearanceJSON("obsidian", "system", 2))
	w.refresh()
	if got := w.displayPalette().ID; got != "obsidian" {
		t.Fatalf("refresh kept %s", got)
	}
	restarted := appearanceWorkspace(t, config)
	if restarted.displayPalette().ID != "obsidian" || restarted.prefs.Agent != "offline" {
		t.Fatal("unrelated save pinned the inherited theme or lost the provider")
	}
	restarted.previewTheme("", "")
	if restarted.menu != themeMenu || restarted.displayPalette().ID != "obsidian" || restarted.options()[restarted.choice].detail != "Current" {
		t.Fatal("preview did not select inherited theme")
	}
	writeAppearance(t, home, appearanceJSON("high-contrast", "high-contrast", 3))
	restarted.refresh()
	if restarted.displayPalette().ID != "obsidian" {
		t.Fatal("refresh interrupted preview")
	}
	keyboard(restarted, tcell.KeyEsc)
	if restarted.displayPalette().ID != "high-contrast" {
		t.Fatal("cancel did not restore latest shared palette")
	}
}

func TestSharedAppearanceDefaultPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("FERRO_THEME_HOME", "")
	writeAppearance(t, filepath.Join(home, ".config", "ferro", "ui", "theme"), appearanceJSON("cobalt-light", "system", 1))
	if got := appearanceWorkspace(t, t.TempDir()).displayPalette().ID; got != "cobalt-light" {
		t.Fatalf("default theme home ignored, got %s", got)
	}
}

func TestSharedAppearanceUnknownLocalThemePreservesSettings(t *testing.T) {
	t.Setenv("FERRO_THEME_HOME", t.TempDir())
	config := t.TempDir()
	const saved = `{"Theme":"ada.midnight","Agent":"offline","Start":"Tools","Mode":"Read only","Models":{"codex":"custom"},"compact_settings":true}`
	if err := os.WriteFile(filepath.Join(config, "settings.json"), []byte(saved), 0600); err != nil {
		t.Fatal(err)
	}
	w := appearanceWorkspace(t, config)
	if w.prefs.Agent != "offline" || w.name != "Tools" || w.prefs.Mode != "Read only" || w.prefs.Models["codex"] != "custom" || !w.prefs.CompactSettings || w.displayPalette() != spec.Themes[0] {
		t.Fatal("unknown local theme lost unrelated preferences or fallback")
	}
	w.persist()
	p, err := loadSettings(config)
	if err != nil || p.Theme != "ada.midnight" {
		t.Fatal("unavailable choice lost on save", err)
	}
}

func TestHunkReviewRefreshesColorsForSameThemeID(t *testing.T) {
	w, _ := hunkFixture(t, "Review")
	keyboard(w, tcell.KeyF6)
	h := w.edits.pending
	p := painter{palette: spec.Themes[0]}
	h.rows(p, 70)
	p.Good = p.Accent
	for _, row := range h.rows(p, 70) {
		if row.s == "+// extra" {
			if row.color != p.Good {
				t.Fatalf("stale diff color %s, want %s", row.color, p.Good)
			}
			return
		}
	}
	t.Fatal("missing addition in diff")
}

func TestSharedAppearanceLocalOverrideAndResume(t *testing.T) {
	home, config := t.TempDir(), t.TempDir()
	t.Setenv("FERRO_THEME_HOME", home)
	shared := appearanceJSON("paper", "light", 1)
	writeAppearance(t, home, shared)
	w := appearanceWorkspace(t, config)
	w.previewTheme("ferro", "")
	keyboard(w, tcell.KeyEnter)
	w = appearanceWorkspace(t, config)
	if w.displayPalette().ID != "ferro" {
		t.Fatal("explicit default theme lost after restart")
	}
	w.menuAt("Settings")
	settingRow(t, w, "Theme").choose()
	writeAppearance(t, home, appearanceJSON("cobalt", "dark", 2))
	w.refresh()
	if got := w.displayPalette().ID; got != "ferro-light" {
		t.Fatalf("F5 choice replaced by shared update, got %s", got)
	}
	for range len(spec.Themes) - 1 {
		settingRow(t, w, "Theme").choose()
	}
	if got := appearanceWorkspace(t, config).displayPalette().ID; got != "cobalt" {
		t.Fatalf("cycling past final palette did not resume following, got %s", got)
	}
	checkFile(t, filepath.Join(home, "appearance.json"), appearanceJSON("cobalt", "dark", 2))
}

func TestSharedAppearanceBadUpdatesKeepLastPalette(t *testing.T) {
	home := t.TempDir()
	t.Setenv("FERRO_THEME_HOME", home)
	writeAppearance(t, home, appearanceJSON("paper", "light", 1))
	w := appearanceWorkspace(t, t.TempDir())
	for _, invalid := range []string{
		"{", appearanceJSON("ada.missing", "dark", 2),
		appearanceJSON("cobalt", "purple", 2), appearanceJSON("ferro", "dark", -1),
		appearanceJSON("cobalt", "dark", 2) + "{}",
		`{"schema_version":2,"theme":"ferro","mode":"dark","density":"touch","motion":"full","revision":2}`,
		`{"schema_version":1,"theme":"ferro","mode":"dark","density":"slow","motion":"full","revision":2}`,
		`{"schema_version":1,"theme":"ferro","mode":"dark","density":"touch","motion":"none","revision":2}`,
		`{"schema_version":1,"theme":"ferro","mode":"dark","density":"touch","motion":"full"}`,
		`{"schema_version":1,"theme":"paper","theme":"ferro","mode":"dark","density":"touch","motion":"full","revision":2}`,
	} {
		writeAppearance(t, home, invalid)
		w.refresh()
		if w.displayPalette().ID != "paper" {
			t.Fatalf("invalid update changed palette: %s", invalid)
		}
	}
	writeAppearance(t, home, appearanceJSON("cobalt", "dark", 2))
	w.refresh()
	if w.displayPalette().ID != "cobalt" {
		t.Fatal("did not recover after invalid input")
	}
}

func projectedPalette(t *testing.T, base string) palette {
	t.Helper()
	p, found := catalogPalette(base)
	if !found {
		t.Fatal("missing engine palette", base)
	}
	p.ID, p.Name = "ada.midnight", "Midnight"
	return p
}

func TestInstalledThemeProjection(t *testing.T) {
	home := t.TempDir()
	t.Setenv("FERRO_THEME_HOME", home)
	selected := projectedPalette(t, "obsidian")
	writeAppearance(t, home, appearanceJSON(selected.ID, "system", 1))
	var request appearance
	project := func(a appearance) (palette, bool) {
		request = a
		return selected, true
	}
	w := newWorkspaceWithThemes(t.TempDir(), t.TempDir(), "", defaults(), nil, project)
	if w.displayPalette() != selected || request.Theme != selected.ID || request.Mode != "system" || request.Revision != 1 {
		t.Fatalf("startup missed installed theme, got %s, request %+v", w.displayPalette().ID, request)
	}
	// The producer can replace the projected data without touching appearance.json.
	s := composerScreen(t, 100, 36)
	w.paint(s)
	selected = projectedPalette(t, "cobalt")
	w.refreshAppearance()
	w.paint(s)
	cells, _, _ := s.GetContents()
	_, bg, _ := cells[0].Style.Decompose()
	if bg != tcell.GetColor(selected.Canvas) || w.displayPalette() != selected {
		t.Fatal("same-ID palette did not repaint")
	}
	writeAppearance(t, home, `{"schema_version":1,"theme":"ada.midnight","mode":"light","density":"compact","motion":"reduced","revision":2}`)
	selected = projectedPalette(t, "paper")
	w.refreshAppearance()
	if w.displayPalette() != selected || request.Mode != "light" || request.Density != "compact" || request.Motion != "reduced" || request.Revision != 2 {
		t.Fatalf("variant selection lost preferences: %+v", request)
	}
	w.previewTheme("", "")
	if w.menu != themeMenu || w.displayPalette() != selected {
		t.Fatal("installed theme blocked the preview picker")
	}
	keyboard(w, tcell.KeyEsc)
	w.previewTheme("ferro", "")
	keyboard(w, tcell.KeyEnter)
	w.refreshAppearance()
	if w.displayPalette().ID != "ferro" {
		t.Fatal("installed theme displaced explicit override")
	}
}

func TestInstalledThemeProjectionGuards(t *testing.T) {
	home := t.TempDir()
	t.Setenv("FERRO_THEME_HOME", home)
	original := projectedPalette(t, "paper")
	candidate := original
	writeAppearance(t, home, appearanceJSON(original.ID, "dark", 1))
	w := newWorkspaceWithThemes(t.TempDir(), t.TempDir(), "", defaults(), nil, func(a appearance) (palette, bool) {
		if a.Theme != original.ID {
			t.Fatalf("unexpected projection request for %q", a.Theme)
		}
		return candidate, true
	})
	for _, damage := range []func(*palette){
		func(p *palette) { p.ID = "other.midnight" },
		func(p *palette) { p.Name = "Bad\x1bName" },
		func(p *palette) { p.Text = "blue" },
		func(p *palette) { p.Danger = "" },
	} {
		candidate = original
		damage(&candidate)
		w.refreshAppearance()
		if w.displayPalette() != original {
			t.Fatal("bad projection replaced last good palette")
		}
	}
	writeAppearance(t, home, appearanceJSON("../midnight", "dark", 2))
	w.refreshAppearance()
	writeAppearance(t, home, appearanceJSON("cobalt", "dark", 3))
	w.refreshAppearance()
	if w.displayPalette().ID != "cobalt" {
		t.Fatal("installed source shadowed generated catalog")
	}
}

func TestUnknownLocalThemeFallsBackToSharedUntilAvailable(t *testing.T) {
	home := t.TempDir()
	t.Setenv("FERRO_THEME_HOME", home)
	writeAppearance(t, home, appearanceJSON("paper", "light", 1))
	p := defaults()
	p.Theme = "ada.midnight"
	installed := projectedPalette(t, "obsidian")
	available := false
	w := newWorkspaceWithThemes(t.TempDir(), t.TempDir(), "", p, nil, func(a appearance) (palette, bool) {
		return installed, available && a.Theme == installed.ID
	})
	if w.displayPalette().ID != "paper" {
		t.Error("unavailable override blocked shared fallback")
	}
	available = true
	w.refreshAppearance()
	if w.displayPalette() != installed || w.prefs.Theme != installed.ID {
		t.Fatal("override did not recover when its projection became available")
	}
}
