package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

type packCapabilityOutput struct {
	PackVersion       int    `json:"pack_version"`
	DashboardSchema   int    `json:"dashboard_schema"`
	MaxBytes          int    `json:"max_bytes"`
	LegacyArrayImport bool   `json:"legacy_array_import"`
	DefaultExport     string `json:"default_export"`
}

func TestOfflinePackCapabilities(t *testing.T) {
	app, out := testCLI(t)
	t.Chdir(t.TempDir())
	if err := app.run([]string{"mod", "pack-capabilities", "--json"}); err != nil || !json.Valid(out.Bytes()) {
		t.Errorf("missing pack capabilities JSON: %v %q", err, out)
	} else {
		var got packCapabilityOutput
		decoder := json.NewDecoder(bytes.NewReader(out.Bytes()))
		decoder.DisallowUnknownFields()
		want := packCapabilityOutput{PackVersion: 1, DashboardSchema: 2, MaxBytes: 16384, LegacyArrayImport: true, DefaultExport: "array"}
		if err := decoder.Decode(&got); err != nil || got != want {
			t.Errorf("expected pack contract %+v, got %+v: %v", want, got, err)
		}
	}
	out.Reset()
	if err := app.run([]string{"mod", "pack-capabilities"}); err != nil {
		t.Error("missing pack summary", err)
	}
	for _, part := range []string{"Template pack v1", "Dashboard schema 2", "16384 bytes", "array"} {
		if !strings.Contains(out.String(), part) {
			t.Errorf("missing %q in %q", part, out)
		}
	}
	for _, dir := range []string{".", os.Getenv("HOME")} {
		if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
			t.Errorf("unexpected writes under %s: %v %v", dir, files, err)
		}
	}
}

func TestPackCapabilitiesUsage(t *testing.T) {
	app, out := testCLI(t)
	if err := app.run([]string{"--help"}); err != nil || !strings.Contains(out.String(), "ferro-tui mod pack-capabilities [--json]") {
		t.Error("missing pack capabilities help", err)
	}
	for _, args := range [][]string{{"mod", "pack-capabilities", "extra"}, {"mod", "pack-capabilities", "--verbose"}, {"mod", "pack-capabilities", "--json", "--json"}, {"mod", "pack-capabilities", "--json", "file.json"}} {
		out.Reset()
		if err := app.run(args); err == nil || out.Len() != 0 {
			t.Errorf("accepted %q", args)
		}
	}
	app.out = closedModOutput{}
	for _, args := range [][]string{{"mod", "pack-capabilities"}, {"mod", "pack-capabilities", "--json"}} {
		if err := app.run(args); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("lost output error %q: %v", args, err)
		}
	}
}
