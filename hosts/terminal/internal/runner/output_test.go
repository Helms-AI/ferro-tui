package runner_test

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

func TestReadableResults(t *testing.T) {
	for _, tc := range []struct {
		program, raw string
		failed       bool
		want         []string
		absent       string
	}{
		{"ferro", `{"ok":false,"schema_version":1,"diagnostics":[{"file":"src/main.ferro","line":6,"col":13,"message":"unknown variable"}]}`, true, []string{"src/main.ferro:6:13", "unknown variable"}, "schema_version"},
		{"ferro", `{"ok":true,"diagnostics":[]}`, false, []string{"passed"}, "diagnostics"},
		{"ferro-harness-detect", `{"harnesses":[{"display_name":"Codex CLI","detected":true,"acp":{"mode":"cli_json"}},{"display_name":"No Agent","detected":false}]}`, false, []string{"Codex CLI", "CLI"}, "No Agent"},
		{"ferro-harness-detect", `{"acp_ready":[]}`, false, []string{"No "}, "acp_ready"},
		{"ferro-memories", `{"ok":true,"cards":[{"id":"opaque_id","title":"Ferro syntax","summary":"Use pub fn"}]}`, false, []string{"Ferro syntax", "Use pub fn"}, "opaque_id"},
		{"ferro-memories", `{"ok":true,"cards":[]}`, false, []string{"No "}, "cards"},
		{"ferro-architect", `{"ok":true,"ferro_files":12,"total_loc":1234}`, false, []string{"12", "1", "lines"}, "total_loc"},
		{"ferro-acp", `{"combined_text":"ok","receipt":{"raw_frame":"debug value"}}`, false, []string{"ok"}, "debug value"},
		{"ferro-capture", `{"ok":false,"error":{"code":"ERR","message":"Denied","hint":"Grant permission"}}`, true, []string{"Denied", "Grant permission"}, "ERR"},
		{"ferro", `{"ok":false,"diagnostics":[]}`, true, []string{"false"}, "passed"},
		{"ferro-designer", `{"schema_version":1,"all_passed":true,"themes_checked":1,"palettes":[{"id":"high-contrast","text_on_canvas_x100":2100,"accent_btn_x100":1466}]}`, false, []string{"High contrast", "21.00", "14.66"}, "schema_version"},
		{"ferro-designer", `{"schema_version":1,"name":"Ferro Core","default_theme":"ferro","tokens_count":11,"components_count":4,"lock_sha256":"never display"}`, false, []string{"Ferro Core", "11 tokens", "4 components"}, "never display"},
		{"ferro-desktop", `{"ok":true,"data":{"permissions":{"accessibility":true,"screen_recording":false},"session_id":"opaque"}}`, false, []string{"Accessibility", "Screen recording", "Allowed", "Denied"}, "opaque"},
		{"other", `{"result":42,"label":"status"}`, false, []string{"\n  \"result\": 42", "status"}, "absent"},
	} {
		t.Run(tc.program, func(t *testing.T) {
			dir := t.TempDir()
			cmd := fixture(t, "write", tc.raw)
			install(t, dir, tc.program)
			cmd.Program = tc.program
			got := runner.Run(t.Context(), dir, dir, cmd)
			if got.Failed != tc.failed || strings.Contains(got.Text, tc.absent) {
				t.Errorf("unexpected output %+v", got)
			}
			for _, part := range tc.want {
				if !strings.Contains(got.Text, part) {
					t.Errorf("missing %q in %+v", part, got)
				}
			}
		})
	}
}

func TestTranscriptSafety(t *testing.T) {
	for _, test := range []struct{ mode, data string }{
		{"write", "\x1b[31mreport\x1b[0m\n\x1b]52;c;clipdata\x07\nAuthorization: Bearer secretValue\napi_key=privateValue\n\u202e"},
		{"failure", "report\n-----BEGIN PRIVATE KEY-----\nprivateValue\n-----END PRIVATE KEY-----\npassword: secretValue"},
		{"write", `{"label":"report","access_token":"secretValue","apiKey":"privateValue","nested":[{"private_key":"privateValue"}]}`},
		{"write", `{"label":"report","token":"privateValue","env":{"SOME_NAME":"secretValue"}}`},
		{"write", "report\nsecretToken=ghp_0123" + strings.Repeat("4", 32)},
	} {
		got := runner.Run(t.Context(), t.TempDir(), "", fixture(t, test.mode, test.data))
		if !strings.Contains(got.Text, "report") {
			t.Errorf("dropped useful text %+v", got)
		}
		for _, bad := range []string{"secretValue", "privateValue", "\x1b", "\u202e", "clipdata", "ghp_0123"} {
			if strings.Contains(got.Text, bad) {
				t.Errorf("transcript contains %q", bad)
			}
		}
	}
}
