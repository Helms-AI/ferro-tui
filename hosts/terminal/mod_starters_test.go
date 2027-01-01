package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestOfflineWorkflowStarters(t *testing.T) {
	app, out := testCLI(t)
	t.Chdir(t.TempDir())
	type starter struct {
		ID     string `json:"id"`
		Title  string `json:"title"`
		Detail string `json:"detail"`
		Prompt string `json:"prompt"`
	}
	type catalog struct {
		Version    int       `json:"version"`
		FormSchema int       `json:"form_schema"`
		Starters   []starter `json:"starters"`
	}
	if err := app.run([]string{"mod", "starters", "--json"}); err != nil {
		t.Fatal("missing offline starter catalog", err)
	}
	var got catalog
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || got.Version != 1 || got.FormSchema != 1 || len(got.Starters) < 4 {
		t.Fatal("expected starter catalog v1 for form schema 1", err, out)
	}
	out.Reset()
	if err := app.run([]string{"mod", "starters"}); err != nil {
		t.Fatal("missing starter summary", err)
	}
	seen := make(map[string]bool)
	for _, item := range got.Starters {
		if seen[item.ID] || item.ID == "" || item.Title == "" || item.Detail == "" || item.Prompt == "" {
			t.Errorf("incomplete or duplicate starter: %+v", item)
		}
		seen[item.ID] = true
		if !strings.Contains(out.String(), item.Title) || !strings.Contains(out.String(), item.Prompt) {
			t.Errorf("missing title or prompt for %q", item.ID)
		}
	}
	for _, dir := range []string{".", os.Getenv("HOME")} {
		if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
			t.Fatal("unexpected write", files, err)
		}
	}
}

func TestWorkflowStartersUsage(t *testing.T) {
	app, out := testCLI(t)
	if err := app.run([]string{"--help"}); err != nil || !strings.Contains(out.String(), "ferro-tui mod starters [--json]") {
		t.Error("missing starter help", err)
	}
	for _, args := range [][]string{{"mod", "starters", "extra"}, {"mod", "starters", "--verbose"}, {"mod", "starters", "--json", "--json"}, {"mod", "starters", "file.json", "--json"}} {
		out.Reset()
		if err := app.run(args); err == nil || !strings.Contains(err.Error(), "mod starters") || out.Len() != 0 {
			t.Errorf("missing starter usage error for %q", args)
		}
	}
	app.out = closedModOutput{}
	for _, args := range [][]string{{"mod", "starters"}, {"mod", "starters", "--json"}} {
		if err := app.run(args); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("lost output error for %q: %v", args, err)
		}
	}
}
