package studio

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Keep the on-disk layouts independent from the constructors under test.
func TestSavedLayoutCompatibility(t *testing.T) {
	const saved = `{"Start":"Mine","Layouts":{
		"Chat":{"split":"row","ratio":73,"a":{"pane":"chat"},"b":{"pane":"status"}},
		"Project":{"split":"row","ratio":23,"a":{"pane":"files"},"b":{"split":"column","ratio":60,"a":{"pane":"source"},"b":{"pane":"chat"}}},
		"Tools":{"split":"row","ratio":34,"a":{"pane":"tools"},"b":{"split":"column","ratio":40,"a":{"pane":"status"},"b":{"pane":"output"}}},
		"Mine":{"split":"row","ratio":50,"a":{"pane":"mod","mod":"absent"},"b":{"pane":"review"}},
		"Legacy":{"pane":"panel","title":"Quality","items":[{"label":"Check","value":"Before commit","action":"check"}]}
	}}`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(saved), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := loadSettings(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Chat", "Project", "Tools"} {
		if !reflect.DeepEqual(p.Layouts[name], preset(name)) {
			t.Errorf("%s no longer matches its saved preset", name)
		}
	}
	w := workspace{prefs: p}
	w.open(p.Start)
	if w.active().Mod != "absent" || w.layout.B.Pane != "review" {
		t.Fatal("uninstalled Mod displaced saved layout")
	}
	s := composerScreen(t, 48, 14)
	w.paint(s)
	if got := screenText(s); !strings.Contains(got, "Unavailable") {
		t.Fatal("missing Mod should offer recovery", got)
	}
	if err := p.save(dir); err != nil {
		t.Fatal(err)
	}
	again, err := loadSettings(dir)
	if err != nil || again.Start != p.Start || !reflect.DeepEqual(again.Layouts, p.Layouts) {
		t.Fatal("saved layout round trip", err)
	}
}

func TestSavedLayoutBoundaries(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		layout    string
		savedOnly bool
	}{
		{`{"pane":"missing"}`, false},
		{`{"pane":"mod","mod":"invalid.id"}`, false},
		{`{"pane":"chat","mod":"other"}`, false},
		{`{"pane":"mod","mod":"absent"}`, true},
		{`{"pane":"agent","agent":"codex"}`, true},
		{`{"pane":"panel","title":"Quality","items":[{"label":"Check","value":"Before commit","action":"check"}]}`, true},
	} {
		if _, err := decodeLayout(tc.layout); err == nil {
			t.Errorf("generated layout accepted %s", tc.layout)
		}
		doc := `{"Start":"Mine","Layouts":{"Mine":` + tc.layout + `}}`
		if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(doc), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := loadSettings(dir); (err == nil) != tc.savedOnly {
			t.Errorf("unexpected saved layout verdict for %s: %v", tc.layout, err)
		}
	}
}
