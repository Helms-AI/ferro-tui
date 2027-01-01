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

func TestOfflineTaskCapabilities(t *testing.T) {
	app, out := testCLI(t)
	t.Chdir(t.TempDir())
	if err := app.run([]string{"mod", "task-capabilities", "--json"}); err != nil || !json.Valid(out.Bytes()) {
		t.Fatal("missing task contract JSON", err, out)
	}
	want, err := json.Marshal(mod.TaskCapabilities())
	if err != nil || !bytes.Equal(bytes.TrimSpace(out.Bytes()), want) {
		t.Fatal("expected exact JSON task contract", err, out)
	}
	out.Reset()
	if err := app.run([]string{"mod", "task-capabilities"}); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"Task contract v1", "Dashboard schema 2", "Tasks", "Task, Status", "32 rows", "Project tasks (tasks.local) · To do, In progress, Done",
		"Open tasks (tasks.open) · To do, In progress",
		"Active tasks (tasks.active) · In progress",
		"Pending tasks (tasks.pending) · To do",
		"Completed tasks (tasks.completed) · Done"} {
		if !strings.Contains(out.String(), part) {
			t.Errorf("missing %q in %s", part, out)
		}
	}
	for _, dir := range []string{".", os.Getenv("HOME")} {
		if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
			t.Fatal("unexpected write", files, err)
		}
	}
}

func TestTaskCapabilitiesUsage(t *testing.T) {
	app, out := testCLI(t)
	if err := app.run([]string{"--help"}); err != nil || !strings.Contains(out.String(), "ferro-tui mod task-capabilities [--json]") {
		t.Error("missing task help", err)
	}
	for _, args := range [][]string{{"mod", "task-capabilities", "file.json"}, {"mod", "task-capabilities", "--verbose"}, {"mod", "task-capabilities", "--json", "--json"}} {
		out.Reset()
		if err := app.run(args); err == nil || !strings.Contains(err.Error(), "mod task-capabilities") || out.Len() != 0 {
			t.Errorf("missing usage error for %q", args)
		}
	}
	app.out = closedModOutput{}
	for _, args := range [][]string{{"mod", "task-capabilities"}, {"mod", "task-capabilities", "--json"}} {
		if err := app.run(args); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("lost output error for %q: %v", args, err)
		}
	}
}
