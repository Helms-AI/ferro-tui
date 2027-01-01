package studio

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestEngineResolvesPortableBytesAndSystemChanges(t *testing.T) {
	home := t.TempDir()
	t.Setenv("FERRO_THEME_HOME", home)
	a := defaultAppearance()
	a.Theme = "ferro.midnight"
	a.Revision = math.MaxUint64
	body := []byte("  {\n} ")
	path := installFixture(t, home, a.Theme, body)
	count := 0
	var last snapshotInput
	engine := themeEngine{resolve: func(in snapshotInput) (palette, bool) {
		count++
		last = in
		p := projectedPalette(t, "paper")
		p.ID = in.Appearance.Theme
		return p, true
	}}
	if _, ok := engine.project(a); !ok || !bytes.Equal(last.Source, body) || last.Appearance != a {
		t.Fatal("did not pass the original package and preferences to the engine")
	}
	revision := last.ContentRevision
	engine.project(a)
	if count != 1 {
		t.Fatal("repeated work on idle tick")
	}
	installFixture(t, home, a.Theme, []byte(" {  } "))
	engine.project(a)
	if count != 2 || last.ContentRevision == revision {
		t.Fatal("same-length atomic replacement missed")
	}
	engine.system = systemAppearance{Dark: true, HighContrast: true, ReducedMotion: true}
	engine.project(a)
	if count != 3 || last.System != engine.system {
		t.Fatal("ignored system accessibility change")
	}
	installFixture(t, home, a.Theme, make([]byte, 262145))
	if _, ok := engine.project(a); ok || count != 3 {
		t.Fatal("oversized package reached engine")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, "appearance.json"), path); err != nil {
		t.Fatal(err)
	}
	writeAppearance(t, home, appearanceJSON("paper", "light", 1))
	if _, ok := engine.project(a); ok || count != 3 {
		t.Fatal("followed an installed theme link")
	}
	a.Theme = "cobalt"
	engine.project(a)
	if len(last.Source) != 0 || last.Appearance != a {
		t.Fatal("builtin received portable bytes")
	}
}

func TestSnapshotProjectionUsesEngineTokens(t *testing.T) {
	p := projectedPalette(t, "cobalt")
	input := snapshotInput{Appearance: defaultAppearance(), ContentRevision: 27}
	input.Appearance.Theme = p.ID
	encoded, err := json.Marshal(themeSnapshot{
		Schema: 1, Contract: "@ferro/theme@2", ID: p.ID, Name: p.Name, ContentRevision: 27,
		Tokens: terminalTokens{Canvas: p.Canvas, Rail: p.Rail, Surface: p.Surface, Edge: p.Edge, Text: p.Text, Muted: p.Muted, Quiet: p.Quiet, Accent: p.Accent, Focus: p.Focus, Selected: p.Selected, Good: p.Good, Warning: p.Warning, Danger: p.Danger},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := decodeSnapshot(input, encoded); !ok || got != p {
		t.Fatalf("unexpected projection %+v", got)
	}
	for _, damaged := range [][]byte{nil, []byte("{}"), bytes.ReplaceAll(encoded, []byte(p.ID), []byte("other.theme")), bytes.ReplaceAll(encoded, []byte(p.Canvas), []byte("red")), bytes.ReplaceAll(encoded, []byte("@ferro/theme@2"), []byte("@ferro/theme@1"))} {
		if _, ok := decodeSnapshot(input, damaged); ok {
			t.Fatal("invalid projection accepted")
		}
	}
}
