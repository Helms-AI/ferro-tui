package studio

import (
	"bytes"
	"math"
	"os"
	"testing"
)

func TestReleasedEngineSnapshot(t *testing.T) {
	rt, err := openThemeRuntime()
	if err != nil {
		t.Fatal(err)
	}
	defer rt.close()
	body, err := os.ReadFile("testdata/ferro.midnight.ferro-theme.json")
	if err != nil {
		t.Fatal(err)
	}
	a := defaultAppearance()
	a.Theme = "ferro.midnight"
	a.Revision = math.MaxUint64
	in := snapshotInput{Appearance: a, Source: body, System: systemAppearance{Dark: true, ReducedMotion: true}, ContentRevision: math.MaxUint64}
	p, ok := rt.resolve(in)
	if !ok || p.ID != a.Theme || p.Name != "Midnight" || p.Accent != "#1d4ed8" || p.Focus != p.Accent {
		t.Fatalf("Midnight projection: %+v", p)
	}
	in.Appearance.Theme = "ada.wrong"
	if _, ok := rt.resolve(in); ok {
		t.Fatal("mismatched package accepted")
	}
	in.Appearance.Theme = a.Theme
	in.Source = []byte("invalid")
	if _, ok := rt.resolve(in); ok {
		t.Fatal("malformed source accepted")
	}
	in.Source = nil
	in.Appearance.Theme = "cobalt"
	in.System.Dark = false
	if p, ok := rt.resolve(in); !ok || p.ID != "cobalt-light" {
		t.Fatalf("system light: %+v", p)
	}
	in.System.HighContrast = true
	if p, ok := rt.resolve(in); !ok || p.ID != "high-contrast" {
		t.Fatalf("system contrast: %+v", p)
	}
}

func TestLiveWorkspaceUsesOneEngine(t *testing.T) {
	rt, err := openThemeRuntime()
	if err != nil {
		t.Fatal(err)
	}
	defer rt.close()
	home := t.TempDir()
	t.Setenv("FERRO_THEME_HOME", home)
	body, err := os.ReadFile("testdata/ferro.midnight.ferro-theme.json")
	if err != nil {
		t.Fatal(err)
	}
	installFixture(t, home, "ferro.midnight", body)
	writeAppearance(t, home, appearanceJSON("cobalt", "system", 1))
	engine := themeEngine{resolve: rt.resolve}
	w := newWorkspaceWithCatalog(t.TempDir(), t.TempDir(), "", defaults(), nil, engine.sources())
	if got := w.currentPalette().ID; got != "cobalt-light" {
		t.Errorf("builtin ignored system light: %s", got)
	}
	engine.system.Dark = true
	w.refreshAppearance()
	if got := w.currentPalette().ID; got != "cobalt" {
		t.Errorf("system change ignored: %s", got)
	}
	writeAppearance(t, home, appearanceJSON("ferro.midnight", "system", 2))
	w.refreshAppearance()
	if w.currentPalette().Accent != "#1d4ed8" {
		t.Fatal("Midnight not applied")
	}
	installFixture(t, home, "ferro.midnight", bytes.ReplaceAll(body, []byte("#1d4ed8"), []byte("#1d4ed7")))
	w.refreshAppearance()
	if w.currentPalette().Accent != "#1d4ed7" {
		t.Fatal("stale installed palette")
	}
	w.previewTheme("paper", "")
	w.applyTheme("paper")
	if w.currentPalette().ID != "paper" {
		t.Error("explicit light selection lost")
	}
	engine.system.HighContrast = true
	w.refreshAppearance()
	if w.currentPalette().ID != "high-contrast" || w.prefs.Theme != "paper" {
		t.Error("OS contrast must override rendering without changing the saved choice")
	}
	engine.system.HighContrast = false
	w.refreshAppearance()
	if w.currentPalette().ID != "paper" {
		t.Fatal("contrast change erased override")
	}
}

func TestEngineVariantFallbackPreservesPortableChoice(t *testing.T) {
	rt, err := openThemeRuntime()
	if err != nil {
		t.Fatal(err)
	}
	defer rt.close()
	home := t.TempDir()
	t.Setenv("FERRO_THEME_HOME", home)
	const id = "ada.ink"
	const src = `{"schema_version":1,"contract_id":"@ferro/theme-schema@1","id":"ink","name":"Ink","version":"1.0.0","variants":[{"mode":"dark","base":"cobalt","tokens":{}}]}`
	path := installFixture(t, home, id, []byte(src))
	writeAppearance(t, home, appearanceJSON("paper", "light", 1))
	p := defaults()
	p.Theme = id
	engine := themeEngine{resolve: rt.resolve}
	w := newWorkspaceWithCatalog(t.TempDir(), t.TempDir(), "", p, nil, engine.sources())
	if w.currentPalette().ID != "ferro-light" || w.prefs.Theme != id {
		t.Errorf("missing engine fallback: %+v", w.currentPalette())
	}
	w.previewTheme("Ink", "")
	if w.menu != themeMenu || w.displayPalette().ID != "ferro-light" {
		t.Error("could not preview missing variant")
	}
	w.menuAt("")
	writeAppearance(t, home, appearanceJSON("paper", "dark", 2))
	w.refreshAppearance()
	if w.currentPalette().ID != id {
		t.Fatal("lost saved theme after fallback")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	w.refreshAppearance()
	if w.currentPalette().ID != "obsidian" || w.prefs.Theme != id {
		t.Fatal("removed override should fall back to shared without forgetting selection")
	}
	installFixture(t, home, id, []byte(src))
	w.refreshAppearance()
	if w.currentPalette().ID != id {
		t.Fatal("reinstallation missed")
	}
}

func TestLivePreviewTracksReplacementAndRejectsRemovedTheme(t *testing.T) {
	rt, err := openThemeRuntime()
	if err != nil {
		t.Fatal(err)
	}
	defer rt.close()
	home := t.TempDir()
	t.Setenv("FERRO_THEME_HOME", home)
	const id = "ferro.midnight"
	body, err := os.ReadFile("testdata/ferro.midnight.ferro-theme.json")
	if err != nil {
		t.Fatal(err)
	}
	path := installFixture(t, home, id, body)
	writeAppearance(t, home, appearanceJSON(id, "dark", 1))
	engine := themeEngine{resolve: rt.resolve}
	w := newWorkspaceWithCatalog(t.TempDir(), t.TempDir(), "", defaults(), nil, engine.sources())
	w.previewTheme(id, "")
	installFixture(t, home, id, bytes.ReplaceAll(body, []byte("#1d4ed8"), []byte("#1d4ed7")))
	w.refreshAppearance()
	if w.displayPalette().Accent != "#1d4ed7" {
		t.Error("stale active preview")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	w.refreshAppearance()
	w.applyTheme(id)
	if w.prefs.Theme != "" || w.currentPalette().ID == id {
		t.Error("removal left a stale or pinned theme")
	}
}
