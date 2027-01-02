package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestOfflineThemeCapabilities(t *testing.T) {
	app, out := testCLI(t)
	t.Chdir(t.TempDir())
	if err := app.run([]string{"mod", "theme-capabilities", "--json"}); err != nil {
		t.Fatal(err)
	}
	type descriptor struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	type catalog struct {
		Version int          `json:"version"`
		Themes  []descriptor `json:"themes"`
	}
	want := []descriptor{{"ferro", "Ferro"}, {"ferro-light", "Ferro Light"}, {"obsidian", "Obsidian"}, {"paper", "Paper"}, {"cobalt", "Cobalt"}, {"cobalt-light", "Cobalt Light"}, {"high-contrast", "High Contrast"}}
	var got catalog
	decoder := json.NewDecoder(bytes.NewReader(out.Bytes()))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&got); err != nil || !json.Valid(out.Bytes()) || got.Version != 1 || !slices.Equal(got.Themes, want) {
		t.Fatal("unexpected theme contract", err, out)
	}
	standalone := bytes.Clone(bytes.TrimSpace(out.Bytes()))
	out.Reset()
	if err := app.run([]string{"mod", "contracts", "--json"}); err != nil {
		t.Fatal(err)
	}
	var contracts struct {
		Themes json.RawMessage `json:"themes"`
	}
	if err := json.Unmarshal(out.Bytes(), &contracts); err != nil || !bytes.Equal(standalone, contracts.Themes) {
		t.Fatal("theme catalog differs in bundled contracts", err)
	}
	out.Reset()
	if err := app.run([]string{"mod", "theme-capabilities"}); err != nil || !strings.HasPrefix(out.String(), "Theme contract v1\n") {
		t.Fatal("missing theme heading", err, out)
	}
	for _, theme := range want {
		if !strings.Contains(out.String(), theme.Name+" ("+theme.ID+")") {
			t.Errorf("missing theme %s", theme.ID)
		}
	}
	for _, dir := range []string{".", os.Getenv("HOME")} {
		if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
			t.Fatal("unexpected write", files, err)
		}
	}
}

func TestThemeCapabilitiesUsage(t *testing.T) {
	app, out := testCLI(t)
	if err := app.run([]string{"--help"}); err != nil || !strings.Contains(out.String(), "ferro-tui mod theme-capabilities [--json]") {
		t.Error("missing theme help", err)
	}
	out.Reset()
	if err := app.run([]string{"mod", "contracts"}); err != nil || !strings.Contains(out.String(), "Themes v1 · 7 palettes") || !strings.Contains(out.String(), "mod theme-capabilities") {
		t.Error("missing theme summary", err)
	}
	for _, args := range [][]string{{"mod", "theme-capabilities", "file.json"}, {"mod", "theme-capabilities", "--verbose"}, {"mod", "theme-capabilities", "--json", "--json"}} {
		out.Reset()
		if err := app.run(args); err == nil || !strings.Contains(err.Error(), "mod theme-capabilities") || out.Len() != 0 {
			t.Errorf("missing usage error for %q", args)
		}
	}
	app.out = closedModOutput{}
	for _, args := range [][]string{{"mod", "theme-capabilities"}, {"mod", "theme-capabilities", "--json"}} {
		if err := app.run(args); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("lost output error for %q: %v", args, err)
		}
	}
}
