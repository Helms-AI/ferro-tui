package runner_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

// A real child process waits for its parent to observe progress before
// proceeding. A timeout bounds failures without relying on the scheduler.
func TestStreamProcess(t *testing.T) {
	i := slices.Index(os.Args, "--")
	if i < 0 {
		return
	}
	args := os.Args[i+1:]
	switch args[0] {
	case "steps":
		fmt.Fprintln(os.Stdout, "[1/2] Building")
		time.Sleep(8 * time.Second)
	case "json":
		fmt.Fprintln(os.Stdout, "{\n  \"env\": {\n    \"UNRELATED\": \"hidden-value\"")
		fmt.Fprintln(os.Stderr, "started")
		time.Sleep(8 * time.Second)
	case "progress":
		fmt.Fprint(os.Stdout, "\x1b[31mfirst stage\x1b[0m\nAuthorization: Bearer private-value\npassword=")
		fmt.Fprint(os.Stderr, "warning\n")
		for {
			if _, err := os.Stat(args[1]); err == nil {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		fmt.Fprint(os.Stdout, "hidden-value\nfinished\n")
	case "fork":
		child := exec.Command(os.Args[0], "-test.run=^TestStreamProcess$", "--", "wait")
		child.Stdout = os.Stdout
		child.Stderr = os.Stderr
		if err := child.Start(); err != nil {
			os.Exit(1)
		}
		fmt.Fprintln(os.Stdout, child.Process.Pid)
		_ = child.Wait()
	case "wait":
		time.Sleep(8 * time.Second)
	}
	os.Exit(0)
}

func TestStreamSteps(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	seen := false
	got := runner.Stream(ctx, t.TempDir(), "", streamCommand(t, "steps"), func(p runner.Progress) {
		seen = p.Text == "[1/2] Building"
		cancel()
	})
	if !seen || got.Outcome() != "Canceled" {
		t.Fatal("missed progress or wrong status", got)
	}
}

func TestStreamCanceledJSON(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	got := runner.Stream(ctx, t.TempDir(), "", streamCommand(t, "json"), func(p runner.Progress) {
		if strings.Contains(p.Text, "hidden-value") {
			t.Error("partial JSON reached a progress frame")
		}
		cancel()
	})
	if strings.Contains(got.Text, "hidden-value") || got.Outcome() != "Canceled" || !strings.Contains(got.Text, "started") {
		t.Fatal("cancel exposed partial JSON or missed stderr")
	}
}

func TestStreamErrorJSON(t *testing.T) {
	cmd := fixture(t, "failure", `{"env":{"SESSION":"hidden-value"},"message":"failed"}`)
	got := runner.Stream(t.Context(), t.TempDir(), "", cmd, func(runner.Progress) {})
	if strings.Contains(got.Text, "hidden-value") || got.Outcome() != "Failed" || !strings.Contains(got.Text, "failed") {
		t.Fatal("exposed or lost structured error output")
	}
}

func streamCommand(t *testing.T, args ...string) runner.Command {
	cmd := fixture(t, args...)
	cmd.Args[0] = "-test.run=^TestStreamProcess$"
	return cmd
}

func TestStreamBeforeCompletion(t *testing.T) {
	dir := t.TempDir()
	gate := filepath.Join(dir, "ready")
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	var frames []string
	got := runner.Stream(ctx, dir, "", streamCommand(t, "progress", gate), func(p runner.Progress) {
		frames = append(frames, p.Text)
		if strings.Contains(p.Text, "first stage") && strings.Contains(p.Text, "warning") {
			if err := os.WriteFile(gate, []byte("ready"), 0600); err != nil {
				t.Error(err)
			}
		}
	})
	if got.Failed || !strings.Contains(got.Text, "finished") || len(frames) == 0 {
		t.Errorf("no live progress %q %+v", frames, got)
	}
	for _, s := range append(frames, got.Text) {
		if strings.Contains(s, "private-value") || strings.Contains(s, "hidden-value") || strings.Contains(s, "\x1b") {
			t.Errorf("unsafe progress %q", s)
		}
	}
}

func TestStreamCancelStopsGroup(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	pid := 0
	got := runner.Stream(ctx, t.TempDir(), "", streamCommand(t, "fork"), func(p runner.Progress) {
		pid, _ = strconv.Atoi(strings.TrimSpace(p.Text))
		if pid > 0 {
			cancel()
		}
	})
	if pid <= 0 || got.Outcome() != "Canceled" || !got.Failed {
		t.Fatalf("missing cancellation %d %+v", pid, got)
	}
	deadline := time.Now().Add(time.Second)
	for syscall.Kill(pid, 0) == nil {
		if time.Now().After(deadline) {
			t.Fatal("descendant still running")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
