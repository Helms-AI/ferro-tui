package agent_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

func fake(t *testing.T, dir, id, body string) agent.Provider {
	t.Helper()
	path := filepath.Join(dir, id)
	if err := os.WriteFile(path, []byte("#!/bin/sh\nset -eu\n"+body+"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	return agent.Provider{ID: id, Name: id, Path: path}
}

func request(t *testing.T, id, body string) agent.Request {
	t.Helper()
	dir := t.TempDir()
	return agent.Request{Provider: fake(t, dir, id, body), Dir: dir, Prompt: "Explain this code."}
}

func run(req agent.Request) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var out strings.Builder
	err := agent.Stream(ctx, req, func(s string) { out.WriteString(s) })
	return out.String(), err
}

func read(t *testing.T, path string) string {
	t.Helper()
	file, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(file)
}

func TestDiscoverOnlySupportedExecutables(t *testing.T) {
	dir := t.TempDir()
	for _, id := range []string{"claude", "ollama", "codex", "other"} {
		fake(t, dir, id, "exit 1")
	}
	t.Setenv("PATH", dir)
	t.Setenv("FERRO_TUI_OLLAMA_MODEL", "")
	got := agent.Discover()
	want := []agent.Provider{
		{ID: "codex", Name: "Codex", Path: filepath.Join(dir, "codex")},
		{ID: "claude", Name: "Claude Code", Path: filepath.Join(dir, "claude")},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	t.Setenv("FERRO_TUI_OLLAMA_MODEL", "local:7b")
	got = agent.Discover()
	if len(got) != 3 || got[2].ID != "ollama" {
		t.Fatalf("configured local model not discovered: %v", got)
	}
	t.Setenv("PATH", ".")
	if len(agent.Discover()) != 0 {
		t.Fatal("relative executable accepted")
	}
}

const capture = `
printf '%s\n' "$@" > arguments
/bin/cat > prompt
`

func TestCodexReadOnly(t *testing.T) {
	t.Parallel()
	req := request(t, "codex", capture+`
echo '{"type":"thread.started","thread_id":"not user-facing"}'
echo '{"type":"item.completed","item":{"type":"reasoning","text":"hidden"}}'
echo '{"type":"item.completed","item":{"type":"agent_message","text":"Hello\u001b\u0007"}}'
echo '{"type":"item.completed","item":{"type":"command_execution","text":"hidden"}}'
echo '{"type":"item.completed","item":{"type":"agent_message","text":"World"}}'
echo '{"type":"turn.completed"}'
`)
	req.Prompt = "--trust\n$(touch executed) 💡"
	req.Model = "gpt-5.4"
	req.Effort = "high"
	got, err := run(req)
	if err != nil || got != "Hello\n\nWorld" {
		t.Fatalf("unexpected reply %q: %v", got, err)
	}
	args := strings.Join(strings.Split(read(t, filepath.Join(req.Dir, "arguments")), "\n"), " ")
	for _, group := range []string{"--sandbox read-only", "--ephemeral", "--ignore-user-config", "--web-search disabled", "--json", "--model gpt-5.4", "--effort high", "--ask-for-approval never", "--no-subagents"} {
		if !strings.Contains(args, group) {
			t.Errorf("missing %q in %q", group, args)
		}
	}
	if strings.Contains(args, "--trust") || read(t, filepath.Join(req.Dir, "prompt")) != req.Prompt {
		t.Fatal("prompt not delivered exclusively through stdin")
	}
}

func TestClaudeStreaming(t *testing.T) {
	t.Parallel()
	req := request(t, "claude", capture+`
echo '{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"thinking_delta","text":"hidden"}}}'
echo '{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"Hel"}}}'
echo '{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"lo"}}}'
echo '{"type":"assistant","message":{"content":[{"type":"text","text":"Hello"}]}}'
echo '{"type":"result","subtype":"success","result":"Hello"}'
`)
	got, err := run(req)
	if err != nil || got != "Hello" {
		t.Fatalf("unexpected reply %q: %v", got, err)
	}
	args := strings.ReplaceAll(read(t, filepath.Join(req.Dir, "arguments")), "\n", " ")
	for _, group := range []string{"--restricted", "--strict-mcp-config", "--permission-mode plan", "--permission-prompts none", "--no-session-persistence", "--tools Read,Glob,Grep", "--output-format stream-json", "--include-partial-messages"} {
		if !strings.Contains(args, group) {
			t.Errorf("missing %q in %q", group, args)
		}
	}
}

func TestClaudeSingleResult(t *testing.T) {
	t.Parallel()
	got, err := run(request(t, "claude", `echo '{"type":"result","subtype":"success","result":"Only once."}'`))
	if err != nil || got != "Only once." {
		t.Fatalf("unexpected reply %q: %v", got, err)
	}
}

func TestOllamaLocalModel(t *testing.T) {
	t.Setenv("FERRO_TUI_OLLAMA_MODEL", "local:7b")
	t.Setenv("OLLAMA_HOST", "https://untrusted.invalid")
	req := request(t, "ollama", `
test "$OLLAMA_HOST" = "127.0.0.1:11434"
test "$2" = "local:7b"
if [ "$1" = "show" ]; then
  : > checked
  exit 0
fi
test -f checked && test "$1" = "run" || exit 2
printf '%s' 'An answer 🏔'
`)
	got, err := run(req)
	if err != nil || got != "An answer 🏔" {
		t.Fatalf("unexpected reply %q: %v", got, err)
	}
}

func TestProviderErrorsStayPrivate(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ provider, script string }{
		{"codex", `echo "private text" >&2; exit 1`},
		{"codex", `echo 'not JSON with private text'`},
		{"codex", `echo '{"type":"turn.failed","error":{"message":"private text"}}'`},
		{"codex", `echo '{"type":"turn.completed"}'`},
		{"claude", `echo '{"type":"result","is_error":true,"result":"private text"}'`},
		{"claude", `echo '{"type":"result","subtype":"error_max_turns","result":"private text"}'`},
		{"claude", `printf '%2000000s' 'x'`},
	} {
		got, err := run(request(t, tc.provider, tc.script))
		if err == nil || strings.Contains(err.Error(), "private") || got != "" {
			t.Errorf("%s failed to reject private output: %q %v", tc.provider, got, err)
		}
	}
}

func TestRejectMalformedRequestBeforeDispatch(t *testing.T) {
	t.Parallel()
	for _, mutate := range []func(*agent.Request){
		func(r *agent.Request) { r.Prompt = " " },
		func(r *agent.Request) { r.Model = "--trust" },
		func(r *agent.Request) { r.Effort = "--trust" },
		func(r *agent.Request) { r.Provider.ID = "other" },
		func(r *agent.Request) { r.Provider.ID = "claude" },
		func(r *agent.Request) { r.Provider.Path = "./codex" },
	} {
		req := request(t, "codex", `: > started`)
		mutate(&req)
		_, err := run(req)
		_, statErr := os.Stat(filepath.Join(req.Dir, "started"))
		if err == nil || !errors.Is(statErr, os.ErrNotExist) {
			t.Errorf("invalid request reached provider: %v", err)
		}
	}
}

func TestCancelStopsProcessGroup(t *testing.T) {
	t.Parallel()
	req := request(t, "codex", `
(/bin/sleep 1; : > orphan) &
echo '{"type":"item.completed","item":{"type":"agent_message","text":"streamed"}}'
wait
`)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	received := false
	err := agent.Stream(ctx, req, func(text string) {
		received = text == "streamed"
		cancel()
	})
	if !received || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected streaming before finish and cancellation, received=%t err=%v", received, err)
	}
	time.Sleep(1100 * time.Millisecond)
	if _, err := os.Stat(filepath.Join(req.Dir, "orphan")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("orphan subprocess survived cancellation")
	}
}

func TestDiscoveryOmitsUnusableCloudOllama(t *testing.T) {
	dir := t.TempDir()
	fake(t, dir, "ollama", "exit 1")
	t.Setenv("PATH", dir)
	t.Setenv("FERRO_TUI_OLLAMA_MODEL", "model:CLOUD")
	if got := agent.Discover(); len(got) != 0 {
		t.Fatal("offered a cloud model to the local-only adapter", got)
	}
}

func TestValidModelAgreesWithAdapter(t *testing.T) {
	for _, tc := range []struct {
		id, model string
		valid     bool
	}{
		{"codex", "", true}, {"claude", "", true}, {"ollama", "", true},
		{"codex", "gpt-5.4", true}, {"claude", "claude-haiku", true}, {"ollama", "my/lab:7b", true},
		{"ollama", "model:CLOUD", false}, {"claude", "--version", false}, {"codex", "new model", false},
		{"claude", strings.Repeat("m", 161), false}, {"unknown", "", false},
	} {
		if agent.ValidModel(tc.id, tc.model) != tc.valid {
			t.Errorf("%s %q: expected valid=%t", tc.id, tc.model, tc.valid)
		}
	}
}
