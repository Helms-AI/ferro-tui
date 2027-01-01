package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestOfflineModContractsJSON(t *testing.T) {
	app, out := testCLI(t)
	t.Chdir(t.TempDir())
	if err := app.run([]string{"mod", "contracts", "--json"}); err != nil {
		t.Fatal("missing combined Mod contract", err)
	}
	var sections map[string]json.RawMessage
	if err := json.Unmarshal(out.Bytes(), &sections); err != nil || string(sections["version"]) != "1" {
		t.Fatal("expected Mod contracts version 1", err, out)
	}
	for _, section := range []struct{ key, command string }{
		{"dashboard", "capabilities"},
		{"form", "form-capabilities"},
		{"tasks", "task-capabilities"},
		{"panes", "pane-capabilities"},
		{"dashboard_pack", "pack-capabilities"},
		{"workflow_template", "workflow-capabilities"},
	} {
		out.Reset()
		if err := app.run([]string{"mod", section.command, "--json"}); err != nil {
			t.Fatal(section.command, err)
		}
		var got, want bytes.Buffer
		if json.Compact(&got, sections[section.key]) != nil || json.Compact(&want, out.Bytes()) != nil || !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Errorf("%s differs from mod %s --json", section.key, section.command)
		}
	}
	var dashboard mod.DashboardContract
	if err := json.Unmarshal(sections["dashboard"], &dashboard); err != nil {
		t.Fatal(err)
	}
	var metrics []map[string]string
	if err := json.Unmarshal(sections["metrics"], &metrics); err != nil || len(metrics) != len(dashboard.Bindings) || len(metrics) == 0 {
		t.Fatal("expected one descriptor per dashboard binding", err)
	}
	for i, id := range dashboard.Bindings {
		want, ok := mod.LookupMetric(mod.MetricID(id))
		got := metrics[i]
		if !ok || got["id"] != id || got["title"] != want.Title || got["discovery"] != want.Discovery {
			t.Errorf("expected %s descriptor at index %d, got %v", id, i, got)
		}
	}
	for _, dir := range []string{".", os.Getenv("HOME")} {
		if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
			t.Fatal("unexpected write", files, err)
		}
	}
}

func TestModContractsUsage(t *testing.T) {
	app, out := testCLI(t)
	if err := app.run([]string{"mod", "contracts"}); err != nil || !strings.HasPrefix(out.String(), "Mod contracts v1") {
		t.Error("missing plain contract summary", err, out)
	}
	out.Reset()
	if err := app.run([]string{"--help"}); err != nil || !strings.Contains(out.String(), "ferro-tui mod contracts [--json]") {
		t.Error("missing contracts help", err)
	}
	for _, args := range [][]string{{"mod", "contracts", "file.json"}, {"mod", "contracts", "--verbose"}, {"mod", "contracts", "--json", "--json"}, {"mod", "contracts", "file.json", "--json"}} {
		out.Reset()
		if err := app.run(args); err == nil || !strings.Contains(err.Error(), "mod contracts") || out.Len() != 0 {
			t.Errorf("missing contracts usage error for %q", args)
		}
	}
	app.out = closedModOutput{}
	for _, args := range [][]string{{"mod", "contracts"}, {"mod", "contracts", "--json"}} {
		if err := app.run(args); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("lost output error for %q: %v", args, err)
		}
	}
}
