// Package runner executes a single resolved tool invocation for the terminal.
package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Command contains argv, never source text for a shell. The caller owns approval.
type Command struct {
	ID, Label, Program, Detail, Risk string
	Args                             []string
	ExpectedSHA256                   string `json:"-"`
}

// Result is the terminal transcript of a completed tool invocation.
type Result struct {
	// Nil means no structured report. An empty, non-nil slice records a clean Check.
	Diagnostics []Diagnostic
	Text        string
	Failed      bool
	Duration    time.Duration
	interrupted error
}

const (
	streamLimit    = 128 << 10
	commandTimeout = 2 * time.Minute
)

// Resolve prefers a bundle executable, then the user's PATH. Private add-ons
// may specify a complete path. Never run a relative path from a workspace.
func Resolve(binDir, program string) string {
	if filepath.IsAbs(program) {
		return executable(program)
	}
	if program == "" || program == "." || program == ".." || filepath.Base(program) != program {
		return ""
	}
	if binDir != "" {
		if dir, err := filepath.Abs(binDir); err == nil {
			if p := executable(filepath.Join(dir, program)); p != "" {
				return p
			}
		}
	}
	return executable(program)
}

func executable(program string) string {
	p, err := exec.LookPath(program)
	if err != nil || !filepath.IsAbs(p) {
		return ""
	}
	info, err := os.Stat(p)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	return p
}

// Keep draining after the cap so verbose children can finish without blocking.
type transcript struct {
	mu      sync.Mutex
	buf     bytes.Buffer
	clipped bool
}

func (out *transcript) Write(p []byte) (int, error) {
	out.mu.Lock()
	defer out.mu.Unlock()
	n := min(len(p), streamLimit-out.buf.Len())
	_, _ = out.buf.Write(p[:n])
	out.clipped = out.clipped || n < len(p)
	return len(p), nil
}

// Run executes a previously approved command in the selected workspace. The
// timeout and cancellation apply to the child's process group, including clang.
func Run(ctx context.Context, dir, binDir string, cmd Command) Result {
	return Stream(ctx, dir, binDir, cmd, nil)
}

// Stream delivers bounded, sanitized progress snapshots on the calling goroutine.
// The returned Result always contains the final formatted report.
func Stream(ctx context.Context, dir, binDir string, cmd Command, observe Observer) (result Result) {
	start := time.Now()
	defer func() { result.Duration = time.Since(start) }()
	path := Resolve(binDir, cmd.Program)
	if path == "" && cmd.Program == "architect" {
		return Result{Failed: true, Text: "Ferro Architect is not installed. Install the app, then try again."}
	}
	if path == "" {
		return Result{Failed: true, Text: clean(filepath.Base(cmd.Program)) + " not found. Check the tool installation and PATH."}
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return Result{Failed: true, Text: "Cannot resolve the workspace directory."}
	}
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	if cmd.Risk == "private" {
		path, err = verifiedCopy(cmd.Program, cmd.ExpectedSHA256)
		if err != nil {
			return Result{Failed: true, Text: err.Error()}
		}
		defer os.Remove(path)
	}
	proc := exec.CommandContext(ctx, path, cmd.Args...)
	proc.Dir = root
	proc.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	proc.Cancel = func() error {
		err := syscall.Kill(-proc.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	proc.WaitDelay = time.Second
	proc.Env = proc.Environ()
	if binDir != "" {
		if dir, e := filepath.Abs(binDir); e == nil {
			search := dir
			if inherited := os.Getenv("PATH"); inherited != "" {
				search += string(os.PathListSeparator) + inherited
			}
			proc.Env = append(proc.Env, "PATH="+search)
		}
	}
	if cmd.Risk != "private" {
		if cmd.Program == "ferro-designer" {
			if core := executable(filepath.Join(filepath.Dir(path), "ferro-designer-core")); core != "" {
				proc.Env = append(proc.Env, "FERRO_DESIGNER_CORE_BIN="+core)
			}
		}
		if cmd.ID == "usage" {
			proc.Stdin = diskRequest(root)
		}
		if tool := architectTools[cmd.ID]; tool != "" {
			proc.Stdin = toolRequest(tool, architectArguments{Root: root})
		}
	}
	var out, stderr transcript
	proc.Stdout, proc.Stderr = &out, &stderr
	err = runObserved(proc, &out, &stderr, observe)
	result = format(cmd, out.buf.Bytes())
	// A complete JSON prefix can precede a truncated stream or a process
	// failure. Neither is reliable evidence that the check passed.
	if cmd.ID == "check" && result.Diagnostics != nil && (out.clipped || stderr.clipped || err != nil && len(result.Diagnostics) == 0) {
		result.Diagnostics = nil
		result.Text = "Incomplete check report."
	}
	if err != nil && !stderr.clipped && cmd.Program == "ferro" && cmd.Risk != "private" &&
		(cmd.ID == "build" || cmd.ID == "test") {
		result.Diagnostics = compileErrors(stderr.buf.String())
	}
	if stderr.buf.Len() > 0 {
		text, _ := logText(stderr.buf.Bytes())
		result.Text = join(result.Text, text)
	}
	if err != nil {
		result.Failed = true
		result.interrupted = ctx.Err()
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			result.Text = join(result.Text, "Command timed out.")
		case errors.Is(ctx.Err(), context.Canceled):
			result.Text = join(result.Text, "Command canceled.")
		case proc.ProcessState == nil:
			result.Text = join(result.Text, "Cannot start the command. Check the workspace and executable permissions.")
		default:
			result.Text = join(result.Text, fmt.Sprintf("Command failed (%s).", err))
		}
	}
	if out.clipped || stderr.clipped {
		result.Text = join(result.Text, "[output truncated]")
	}
	result.Text = clean(result.Text)
	if result.Text == "" {
		if result.Failed {
			result.Text = "Command failed."
		} else {
			result.Text = "Completed."
		}
	}
	return result
}

func join(first, second string) string {
	return strings.TrimSpace(strings.TrimSpace(first) + "\n" + strings.TrimSpace(second))
}

type diskArguments struct {
	Path       string `json:"path"`
	MaxEntries int    `json:"max_entries"`
}

type architectArguments struct {
	Root string `json:"root"`
}

// The tools of the Ferro Architect app that answer each action.
var architectTools = map[string]string{
	"analyze": "plugger_analyze", "audit": "plugger_audit_atomic", "governance": "plugger_governance",
}

type toolArguments interface {
	diskArguments | architectArguments
}

type toolCall[T toolArguments] struct {
	Name      string `json:"name"`
	Arguments T      `json:"arguments"`
}

type rpcRequest[T toolArguments] struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int         `json:"id"`
	Method  string      `json:"method"`
	Params  toolCall[T] `json:"params"`
}

func diskRequest(root string) *bytes.Buffer {
	return toolRequest("ferro_drill_directory", diskArguments{Path: root, MaxEntries: 15})
}

func toolRequest[T toolArguments](name string, arguments T) *bytes.Buffer {
	call := toolCall[T]{Name: name, Arguments: arguments}
	req := rpcRequest[T]{JSONRPC: "2.0", ID: 1, Method: "tools/call", Params: call}
	var body bytes.Buffer
	_ = json.NewEncoder(&body).Encode(req)
	return &body
}
