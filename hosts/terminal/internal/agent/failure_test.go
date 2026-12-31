package agent_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

func TestStructuredFailuresGiveSafeNextSteps(t *testing.T) {
	for _, tc := range []struct{ name, provider, event, want string }{
		{"codex-login", "codex", `{"type":"turn.failed","error":{"code":"invalid_api_key","message":"private"}}`, "Sign in with the CLI and retry"},
		{"claude-login", "claude", `{"type":"assistant","error":"authentication_failed","message":{"content":[{"type":"text","text":"private"}]}}`, "Sign in with the CLI and retry"},
		{"claude-auth-status", "claude", `{"type":"result","is_error":true,"api_error_status":401,"result":"private"}`, "Sign in with the CLI and retry"},
		{"claude-limit", "claude", `{"type":"stream_event","event":{"type":"error","error":{"type":"rate_limit_error","message":"private"}}}`, "Rate limited · wait, then retry"},
		{"codex-limit", "codex", `{"type":"error","status_code":429,"message":"private"}`, "Rate limited · wait, then retry"},
		{"codex-model", "codex", `{"type":"turn.failed","error":{"code":"model_not_found","message":"private"}}`, "Model unavailable · choose one in F5"},
		{"claude-model", "claude", `{"type":"result","is_error":true,"result":"Model not found: private"}`, "Model unavailable · choose one in F5"},
		{"codex-timeout", "codex", `{"type":"error","message":"Request timed out: private"}`, "Timed out · shorten prompt or retry"},
		{"claude-timeout", "claude", `{"type":"result","is_error":true,"error":{"code":"request_timeout"},"result":"private"}`, "Timed out · shorten prompt or retry"},
		{"unknown", "claude", `{"type":"result","is_error":true,"result":"private","error":{"code":"unexpected_code"}}`, "Agent failed · check CLI and retry"},
		{"plain-stderr", "codex", "", "Agent failed · check CLI and retry"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			script := "echo 'private' >&2\n/bin/cat <<'DATA'\n" + tc.event + "\nDATA\nexit 1"
			body, err := run(request(t, tc.provider, script))
			if body != "" || err == nil || err.Error() != tc.want {
				t.Fatal("unexpected failure", body, err)
			}
		})
	}
}

func TestExpiredRequestOffersRetryWithoutLosingDeadline(t *testing.T) {
	req := request(t, "codex", "exit 1")
	ctx, cancel := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer cancel()
	err := agent.Stream(ctx, req, func(string) { t.Fatal("unexpected answer") })
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "retry") {
		t.Fatal("lost deadline or recovery hint", err)
	}
}
