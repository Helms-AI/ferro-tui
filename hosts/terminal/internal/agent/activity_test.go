package agent_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

func TestPublicActivityPhases(t *testing.T) {
	for _, tc := range []struct {
		name, id, events string
		phases           []agent.Activity
	}{
		{"Codex tools", "codex", `{"type":"item.started","item":{"type":"reasoning","text":"private"}}
{"type":"item.started","item":{"type":"command_execution","command":"/bin/zsh -lc \"sed -n 1p secret\""}}
{"type":"item.updated","item":{"type":"command_execution","aggregated_output":"private"}}
{"type":"item.completed","item":{"type":"command_execution"}}
{"type":"item.started","item":{"type":"command_execution","command":"rg pattern ."}}
{"type":"item.started","item":{"type":"command_execution","command":"custom-command private"}}
{"type":"item.completed","item":{"type":"agent_message","text":"OK"}}`, []agent.Activity{agent.Reading, agent.Working, agent.Searching, agent.UsingTool, agent.Responding}},
		{"Claude tools", "claude", `{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"thinking_delta","text":"private"}}}
{"type":"stream_event","event":{"type":"content_block_start","content_block":{"type":"tool_use","name":"Glob","input":{"pattern":"private"}}}}
{"type":"tool_progress","tool_name":"Grep","tool_use_id":"private"}
{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read","input":{"file_path":"private"}}]}}
{"type":"tool_progress","tool_name":"unrecognized\u001b[0m"}
{"type":"user","message":{"content":[{"type":"tool_result","content":"private"}]}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"O"}}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"K"}}}
{"type":"result","result":"OK"}`, []agent.Activity{agent.Searching, agent.Reading, agent.UsingTool, agent.Working, agent.Responding}},
		{"Unknown items", "codex", `{"type":"tool_progress","tool_name":"Read"}
{"type":"item.completed","item":{"type":"mystery","text":"hidden"}}
{"type":"item.completed","item":{"type":"agent_message","text":"OK"}}`, []agent.Activity{agent.Responding}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := request(t, tc.id, "/bin/cat <<'DATA'\n"+tc.events+"\nDATA")
			var got []agent.Activity
			req.OnActivity = func(phase agent.Activity) { got = append(got, phase) }
			text, err := run(req)
			if err != nil || strings.TrimSpace(text) != "OK" || !slices.Equal(got, tc.phases) {
				t.Fatalf("text=%q phases=%v want=%v err=%v", text, got, tc.phases, err)
			}
		})
	}
}

func TestParallelToolsKeepCurrentActivity(t *testing.T) {
	for _, tc := range []struct{ id, events string }{
		{"codex", `{"type":"item.started","item":{"type":"command_execution","command":"cat file.txt","id":"read"}}
{"type":"item.started","item":{"type":"command_execution","command":"rg text","id":"search"}}
{"type":"item.completed","item":{"type":"command_execution","id":"search"}}
{"type":"item.completed","item":{"type":"command_execution","id":"read"}}
{"type":"item.completed","item":{"type":"agent_message","text":"OK"}}`},
		{"claude", `{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read","id":"read"},{"type":"tool_use","name":"Glob","id":"search"}]}}
{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"search"}]}}
{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"read"}]}}
{"type":"result","result":"OK"}`},
	} {
		t.Run(tc.id, func(t *testing.T) {
			req := request(t, tc.id, "/bin/cat <<'DATA'\n"+tc.events+"\nDATA")
			var phases []agent.Activity
			req.OnActivity = func(phase agent.Activity) { phases = append(phases, phase) }
			expected := []agent.Activity{agent.Reading, agent.Searching, agent.Reading, agent.Working, agent.Responding}
			if text, err := run(req); err != nil || text != "OK" || !slices.Equal(phases, expected) {
				t.Fatalf("expected progress of remaining tool after peer finished, got %v (%v)", phases, err)
			}
		})
	}
}
