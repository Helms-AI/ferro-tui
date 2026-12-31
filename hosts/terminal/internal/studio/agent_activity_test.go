package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func activityProvider(t *testing.T, id, events string) agent.Provider {
	t.Helper()
	name := filepath.Join(t.TempDir(), id)
	body := "#!/bin/sh\n/bin/cat <<'EVENTS'\n" + events + "\nEVENTS\n"
	if err := os.WriteFile(name, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	return agent.Provider{ID: id, Name: agentLabel(id), Path: name}
}

const activityCodexEvents = `{"type":"item.started","item":{"id":"opaque","type":"command_execution","command":"/bin/zsh -lc 'rg hidden-value src'"}}
{"type":"item.updated","item":{"type":"command_execution","aggregated_output":"hidden-value"}}
{"type":"item.completed","item":{"type":"command_execution","aggregated_output":"hidden-value"}}
{"type":"item.completed","item":{"type":"agent_message","text":"Finished."}}`

const activityClaudeEvents = `{"type":"stream_event","event":{"type":"content_block_start","content_block":{"type":"tool_use","name":"Read","input":{"file_path":"hidden-value"}}}}
{"type":"tool_progress","tool_name":"Read","tool_use_id":"hidden-value"}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"Finished."}}}
{"type":"result","result":"Finished."}`

func TestChatShowsAgentActivityBeforeText(t *testing.T) {
	for _, tc := range []struct{ id, events, label string }{
		{"codex", activityCodexEvents, "Searching"},
		{"claude", activityClaudeEvents, "Reading files"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			p := newPointerTest(t, "Chat")
			p.screen.SetSize(40, 14)
			provider := activityProvider(t, tc.id, tc.events)
			p.agents = []agent.Provider{provider}
			p.prefs.Agent = tc.id
			p.send("Inspect")
			p.notice = "Draft kept"
			defer func() {
				if p.cancel != nil {
					p.cancel()
				}
			}()
			sawStatus := false
			deadline := time.After(5 * time.Second)
			for p.busy != "" {
				select {
				case evt := <-p.updates:
					p.receive(evt)
					p.paint(p.screen)
					text := screenText(p.screen)
					if strings.Contains(text, "hidden-value") || strings.Contains(text, "opaque") {
						t.Fatal("private payload entered Chat", text)
					}
					if strings.Contains(text, tc.label) && p.live.Len() == 0 && !evt.done {
						if !strings.Contains(text, provider.Name) || !strings.Contains(text, "Draft kept") {
							t.Fatal("provider or new notice hidden", text)
						}
						sawStatus = true
					}
				case <-deadline:
					t.Fatal("agent timed out")
				}
			}
			if !sawStatus {
				t.Fatal("missing readable live status before answer")
			}
			if strings.Contains(screenText(p.screen), tc.label) || len(p.history) != 2 || p.history[1].body != "Finished." {
				t.Fatal("activity leaked past turn", p.history)
			}
		})
	}
}

func TestSideAgentActivityIsolation(t *testing.T) {
	p := comparison(t)
	defer p.parallel.stop()
	p.agents = []agent.Provider{activityProvider(t, "codex", activityCodexEvents), activityProvider(t, "claude", activityClaudeEvents)}
	for _, provider := range p.agents {
		p.launchSide(provider, sideRequest{text: "Inspect"})
	}
	expected := map[string]string{"codex": "Searching", "claude": "Reading files"}
	deadline := time.After(5 * time.Second)
	for p.parallel.busy() {
		select {
		case e := <-p.parallel.events:
			p.parallel.receive(e)
			p.paint(p.screen)
			text := screenText(p.screen)
			if strings.Contains(text, "hidden-value") {
				t.Fatal("private payload entered pane", text)
			}
			if label, ok := expected[e.id]; ok && strings.Contains(text, agentLabel(e.id)+" · "+label) {
				delete(expected, e.id)
				if e.id == "codex" {
					keyboard(p.workspace, tcell.KeyEscape)
				}
			}
		case <-deadline:
			t.Fatal("agents timed out")
		}
	}
	if len(expected) > 0 {
		t.Fatal("missing independent side status", expected)
	}
	if p.parallel.session("codex").failed == nil || p.parallel.session("claude").failed != nil {
		t.Fatal("cancellation crossed agent boundary")
	}
	if strings.Contains(screenText(p.screen), "Reading files") || strings.Contains(screenText(p.screen), "Searching") {
		t.Fatal("stale tool activity")
	}
}

func TestAgentDetailsBelongToTheirTurns(t *testing.T) {
	p := newPointerTest(t, "Chat")
	codex := activityProvider(t, "codex", activityCodexEvents+"\n"+`{"type":"turn.completed","usage":{"input_tokens":44,"cached_input_tokens":20,"output_tokens":2}}`)
	claude := activityProvider(t, "claude", `{"type":"system","subtype":"init","model":"claude-test"}`+"\n"+activityClaudeEvents)
	p.agents = []agent.Provider{codex, claude}
	p.prefs.Agent = codex.ID
	p.send("first")
	finishChat(t, p.workspace, false)
	if p.details.ProviderID != "codex" || p.details.ToolCalls != 1 || p.details.InputTokens == nil || *p.details.InputTokens != 44 {
		t.Fatal("missing Codex details", p.details)
	}
	p.launchSide(claude, sideRequest{text: "another"})
	finishSideRequests(t, p.workspace)
	s := p.parallel.session(claude.ID)
	if s.details.Model != "claude-test" || s.details.ToolCalls != 1 || s.details.InputTokens != nil || p.details.Model != "" {
		t.Fatal("details crossed main and reviewer", p.details, s.details)
	}
	p.send("second")
	if p.details.InputTokens != nil || p.details.ToolCalls != 0 {
		t.Fatal("previous details leaked", p.details)
	}
	finishChat(t, p.workspace, false)
}
