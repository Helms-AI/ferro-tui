package studio

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestPortableIDsAndRevisions(t *testing.T) {
	maxSlug := strings.Repeat("a", 64)
	if !validInstalledThemeID(maxSlug + "." + maxSlug) {
		t.Error("64-byte slugs rejected")
	}
	for _, bad := range []string{"-ada.ink", "ada-.ink", "ada.-ink", "ada.ink-", "ada..ink", "a--b.ink", "ada.a--b", maxSlug + "x.ink", "ada." + maxSlug + "x", "Ada.ink", "ada.ink/../x"} {
		if validInstalledThemeID(bad) {
			t.Errorf("accepted invalid id %q", bad)
		}
	}
	home := t.TempDir()
	for _, revision := range []string{"0", "18446744073709551615", "-1", "null", "18446744073709551616", "1.0"} {
		writeAppearance(t, home, strings.Replace(appearanceJSON("ferro", "system", 1), `"revision":1`, `"revision":`+revision, 1))
		a, ok := readAppearance(filepath.Join(home, "appearance.json"))
		want := revision == "0" || revision == fmt.Sprint(uint64(math.MaxUint64))
		if ok != want || (ok && fmt.Sprint(a.Revision) != revision) {
			t.Errorf("revision %s decoded as %v, ok=%t", revision, a.Revision, ok)
		}
	}
}

func installFixture(t *testing.T, home, id string, data []byte) string {
	t.Helper()
	dir := filepath.Join(home, "themes")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(dir, id+".ferro-theme.json")
	if err := os.WriteFile(name+".tmp", data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(name+".tmp", name); err != nil {
		t.Fatal(err)
	}
	return name
}

func TestPortablePickerSavesAndRestoresOverride(t *testing.T) {
	home := t.TempDir()
	t.Setenv("FERRO_THEME_HOME", home)
	config := t.TempDir()
	custom := projectedPalette(t, "cobalt")
	project := func(a appearance) (palette, bool) {
		return custom, a.Theme == custom.ID
	}
	installFixture(t, home, custom.ID, []byte("{}"))
	w := newWorkspaceWithThemes(t.TempDir(), config, "", defaults(), nil, project)
	w.previewTheme(custom.Name, "")
	if w.menu != themeMenu || w.displayPalette() != custom {
		t.Fatal("installed theme absent from preview without appearance.json")
	}
	keyboard(w, tcell.KeyEnter)
	saved, err := loadSettings(config)
	if err != nil || saved.Theme != custom.ID || w.currentPalette() != custom {
		t.Fatal("did not pin the qualified ID", saved.Theme, err)
	}
	w = newWorkspaceWithThemes(t.TempDir(), config, "", saved, nil, project)
	if w.currentPalette() != custom {
		t.Fatal("offline local override missed on restart")
	}
	writeAppearance(t, home, appearanceJSON("paper", "light", 1))
	w.refreshAppearance()
	if w.currentPalette() != custom {
		t.Fatal("shared update displaced override")
	}
	w.previewTheme("", "")
	settingRow(t, w, "Use shared theme").choose()
	if w.currentPalette().ID != "paper" || w.prefs.Theme != "" {
		t.Fatal("could not resume shared appearance")
	}
}
