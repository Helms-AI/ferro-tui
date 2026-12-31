// Package agent runs one bounded, non-interactive turn with an installed CLI.
// History, tool approvals and workspace selection belong to the caller.
package agent

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

// Provider identifies an executable discovered on PATH.
type Provider struct{ ID, Name, Path string }

// Request is a single turn. Prompt includes any history the user chose to share.
type Request struct {
	Provider                   Provider
	Dir, Prompt, Model, Effort string
	OnActivity                 ActivityObserver
	OnDetails                  DetailsObserver
}

const ollamaModel = "FERRO_TUI_OLLAMA_MODEL"

var validModel = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]{0,159}$`)

// ValidModel checks the CLI adapter's model syntax. An empty model selects
// the provider default, including the configured local default for Ollama.
func ValidModel(providerID, model string) bool {
	if privateIdentifier.MatchString(strings.TrimSuffix(model, "[1m]")) {
		return false
	}
	switch providerID {
	case "codex":
	case "claude":
		if base, ok := strings.CutSuffix(model, "[1m]"); ok {
			return validModel.MatchString(base)
		}
	case "ollama":
		if strings.Contains(strings.ToLower(model), "cloud") {
			return false
		}
	default:
		return false
	}
	return model == "" || validModel.MatchString(model)
}

// Discover uses a fixed preference order. Installed applications and config
// directories alone do not guarantee a usable CLI.
func Discover() []Provider {
	var result []Provider
	for _, p := range []Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}, {ID: "ollama", Name: "Ollama"}} {
		if model := os.Getenv(ollamaModel); p.ID == "ollama" && (model == "" || !ValidModel(p.ID, model)) {
			continue
		}
		path, err := exec.LookPath(p.ID)
		if err == nil && filepath.IsAbs(path) {
			p.Path = path
			result = append(result, p)
		}
	}
	return result
}

func arguments(req Request) ([]string, error) {
	p := req.Provider
	if !filepath.IsAbs(p.Path) || filepath.Base(p.Path) != p.ID {
		return nil, errors.New("select an installed agent")
	}
	if strings.TrimSpace(req.Prompt) == "" || len(req.Prompt) > 1<<20 || !utf8.ValidString(req.Prompt) {
		return nil, errors.New("enter a non-empty prompt up to 1 MiB")
	}
	if req.Model != "" && !ValidModel(p.ID, req.Model) {
		return nil, errors.New("invalid model name")
	}
	switch req.Effort {
	case "", "none", "minimal", "low", "medium", "high", "xhigh", "max":
	default:
		return nil, errors.New("invalid reasoning effort")
	}

	var args []string
	switch p.ID {
	case "codex":
		args = []string{
			"--ask-for-approval", "never", "exec", "--sandbox", "read-only",
			"--ignore-user-config", "--ephemeral", "--no-subagents", "--web-search", "disabled",
			"--disable", "apps", "--disable", "plugins", "--disable", "browser_use",
			"--disable", "skill_mcp_dependency_install", "-c", "mcp_servers={}",
			"--skip-git-repo-check", "--json",
		}
	case "claude":
		args = []string{
			"-p", "--restricted", "--strict-mcp-config", "--permission-mode", "plan",
			"--permission-prompts", "none", "--tools", "Read,Glob,Grep",
			"--disable-slash-commands", "--no-session-persistence", "--output-format", "stream-json",
			"--verbose", "--include-partial-messages",
		}
	case "ollama":
		model := req.Model
		if model == "" {
			model = os.Getenv(ollamaModel)
		}
		if model == "" || !ValidModel(p.ID, model) {
			return nil, errors.New("select an installed local Ollama model")
		}
		return []string{"run", model, "--hidethinking", "--nowordwrap"}, nil
	default:
		return nil, errors.New("unsupported agent")
	}
	if req.Model != "" {
		args = append(args, "--model", req.Model)
	}
	if req.Effort != "" {
		args = append(args, "--effort", req.Effort)
	}
	if p.ID == "codex" {
		args = append(args, "-")
	}
	return args, nil
}

// Use a dedicated process group so a canceled turn also stops nested commands.
func command(ctx context.Context, req Request, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, req.Provider.Path, args...)
	cmd.Dir = req.Dir
	cmd.Env = append(cmd.Environ(), "NO_COLOR=1")
	if req.Provider.ID == "ollama" {
		cmd.Env = append(cmd.Env, "OLLAMA_HOST=127.0.0.1:11434", "OLLAMA_NOHISTORY=1")
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = time.Second
	return cmd
}

// Stream sends the prompt on stdin and calls emit serially with answer text.
// Neither stderr nor raw provider events are exposed to the terminal.
func Stream(ctx context.Context, req Request, emit func(string)) error {
	args, err := arguments(req)
	if err != nil {
		return err
	}
	if emit == nil {
		return errors.New("missing answer destination")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	var table localModelTable
	if req.Provider.ID == "ollama" {
		// 'run' otherwise downloads a missing model without confirmation.
		check := command(ctx, req, "show", args[1])
		if req.OnDetails != nil {
			check.Stdout = &table
		}
		if err := check.Run(); err != nil {
			if ctx.Err() != nil {
				return contextFailure(ctx.Err())
			}
			return errors.New("start Ollama and install the selected model first")
		}
	}

	cmd := command(ctx, req, args...)
	cmd.Stdin = strings.NewReader(req.Prompt)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return errors.New("cannot open agent output")
	}
	if err := cmd.Start(); err != nil {
		if ctx.Err() != nil {
			return contextFailure(ctx.Err())
		}
		return errors.New("cannot launch agent in this folder")
	}
	stop := context.AfterFunc(ctx, func() { _ = out.Close() })
	answer := response{
		emit: emit,
		activity: activityStream{
			details:    Details{ProviderID: req.Provider.ID},
			onActivity: req.OnActivity,
			onDetails:  req.OnDetails,
		},
	}
	if req.Provider.ID == "ollama" {
		answer.activity.details.Model = args[1]
		table.describe(&answer.activity.details)
		answer.activity.publish()
	}
	limit := &io.LimitedReader{R: out, N: 16 << 20}
	readErr := answer.read(req.Provider.ID, limit)
	stop()
	if readErr != nil || limit.N == 0 {
		_ = cmd.Cancel()
	}
	runErr := cmd.Wait()
	if ctx.Err() != nil {
		return contextFailure(ctx.Err())
	}
	if limit.N == 0 {
		return errors.New("agent event stream exceeded 16 MiB")
	}
	if readErr != nil {
		return readErr
	}
	if runErr != nil {
		return unknownFailure
	}
	if !answer.visible {
		return errors.New("agent returned no answer")
	}
	return nil
}
