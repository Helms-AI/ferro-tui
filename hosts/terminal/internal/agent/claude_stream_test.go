package agent_test

import "testing"

func TestClaudeSeparatesStreamedMessagesAndTools(t *testing.T) {
	req := request(t, "claude", `/bin/cat <<'DATA'
{"type":"stream_event","event":{"type":"message_start"}}
{"type":"stream_event","event":{"type":"content_block_start","content_block":{"type":"text"}}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"I'll check where it's de"}}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"fined."}}}
{"type":"stream_event","event":{"type":"content_block_stop"}}
{"type":"assistant","message":{"content":[{"type":"text","text":"I'll check where it's defined."}]}}
{"type":"stream_event","event":{"type":"content_block_start","content_block":{"type":"tool_use","name":"Grep","id":"local"}}}
{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"local","content":"private"}]}}
{"type":"stream_event","event":{"type":"message_start"}}
{"type":"stream_event","event":{"type":"content_block_start","content_block":{"type":"text"}}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":""}}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"Failing check:"}}}
{"type":"stream_event","event":{"type":"content_block_start","content_block":{"type":"text"}}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"\u0060\u0060\u0060ferro-action\nche"}}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"ck\n\u0060\u0060\u0060"}}}
{"type":"result","result":"Failing check:"}
DATA`)
	want := "I'll check where it's defined.\n\nFailing check:\n\n```ferro-action\ncheck\n```"
	if text, err := run(req); err != nil || text != want {
		t.Fatalf("merged Claude paragraphs or damaged action: %q %v", text, err)
	}
}

func TestClaudePreservesExistingBreaksAndSplitFences(t *testing.T) {
	req := request(t, "claude", `/bin/cat <<'DATA'
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"Summary\n"}}}
{"type":"stream_event","event":{"type":"message_start"}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"\n\u0060"}}}
{"type":"stream_event","event":{"type":"content_block_start","content_block":{"type":"text"}}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"\u0060\u0060diff\n--- a/foo\n"}}}
{"type":"stream_event","event":{"type":"content_block_start","content_block":{"type":"text"}}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"+++ b/foo\n\u0060\u0060\u0060"}}}
{"type":"stream_event","event":{"type":"content_block_stop"}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"Done.\n\n"}}}
{"type":"stream_event","event":{"type":"message_start"}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"Final."}}}
{"type":"result","result":"Final."}
DATA`)
	want := "Summary\n\n```diff\n--- a/foo\n+++ b/foo\n```\n\nDone.\n\nFinal."
	if text, err := run(req); err != nil || text != want {
		t.Fatalf("Claude block spacing broke the diff: %q %v", text, err)
	}
}
