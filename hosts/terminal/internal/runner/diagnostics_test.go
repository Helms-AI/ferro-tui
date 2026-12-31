package runner_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

func compilerOutput(t *testing.T, id, mode, raw string) runner.Result {
	t.Helper()
	cmd := fixture(t, mode, raw)
	cmd.ID = id
	cmd.Program = "ferro"
	dir := t.TempDir()
	install(t, dir, cmd.Program)
	return runner.Run(t.Context(), dir, dir, cmd)
}

func TestCompilerLocations(t *testing.T) {
	const jsonErrors = `{"schema_version":1,"ok":false,"diagnostics":[{"file":"./src/another.ferro","line":3,"col":18,"message":"unresolved identifier: unknown"},{"file":"./src/main.ferro","line":7,"col":9,"message":"type mismatch: u"}]}`
	const plainErrors = "ferro compile: 2 error(s):\n./src/another.ferro:3:18: error: unresolved identifier: unknown\n./src/main.ferro:7:9: error: type mismatch: u\n"
	want := []runner.Diagnostic{
		{File: "./src/another.ferro", Line: 3, Column: 18, Message: "unresolved identifier: unknown"},
		{File: "./src/main.ferro", Line: 7, Column: 9, Message: "type mismatch: u"},
	}
	for _, tc := range []struct{ id, mode, raw string }{{"check", "write", jsonErrors}, {"build", "failure", plainErrors}, {"test", "failure", plainErrors}} {
		got := compilerOutput(t, tc.id, tc.mode, tc.raw)
		if !got.Failed || !slices.Equal(got.Diagnostics, want) || !strings.Contains(got.Text, "type mismatch: u") {
			t.Errorf("%s: %+v", tc.id, got)
		}
	}
}

func TestCompilerOutputFallback(t *testing.T) {
	for _, tc := range []struct{ id, mode, raw string }{
		{"check", "write", `{"ok":false,"schema_version":1,"diagnostics":[{"line":4,"col":2,"message":"bad code"}]}`},
		{"check", "write", `{"ok":false,"schema_version":2,"diagnostics":[{"file":"x.ferro","line":4,"col":2,"message":"bad code"}]}`},
		{"check", "write", `{"ok":false,"diagnostics":[{"file":"x.ferro","line":0,"col":2,"message":"bad code"}]}`},
		{"check", "write", `{"ok":false,"diagnostics":[{"file":"x\u001b[0m.ferro","line":1,"col":2,"message":"bad code"}]}`},
		{"test", "failure", "test.ferro:1:3: error: bad code"},
		{"build", "failure", "ferro compile: 2 error(s):\ntest.ferro:1:3: error: bad code\n"},
	} {
		got := compilerOutput(t, tc.id, tc.mode, tc.raw)
		if len(got.Diagnostics) > 0 || !strings.Contains(got.Text, "bad code") {
			t.Errorf("expected fallback, got %+v", got)
		}
	}
}

func TestDiagnosticAttachmentTextIsSanitized(t *testing.T) {
	got := compilerOutput(t, "check", "write", `{"schema_version":1,"ok":false,"diagnostics":[{"file":"src/file name.ferro","line":1,"col":2,"message":"\u001b[31mproblem\u001b[0m api_key=privateValue"}]}`)
	if len(got.Diagnostics) != 1 || got.Diagnostics[0].Message != "problem api_key=[redacted]" {
		t.Fatalf("unexpected message %+v", got.Diagnostics)
	}
}

func TestOnlyStructuredCleanCheckHasEmptyDiagnosticReport(t *testing.T) {
	for _, tc := range []struct {
		raw   string
		clean bool
	}{
		{`{"schema_version":1,"ok":true,"diagnostics":[]}`, true},
		{`{"ok":true,"diagnostics":[]}`, true},
		{`{"ok":true,"violations":[]}`, false},
		{`{"schema_version":-1,"ok":true,"diagnostics":[]}`, false},
		{`{"ok":false,"diagnostics":[]}`, false},
		{`{"diagnostics":[]}`, false},
		{`{"ok":true,"diagnostics":null}`, false},
		{`Checks passed.`, false},
	} {
		got := compilerOutput(t, "check", "write", tc.raw)
		if (got.HasDiagnosticReport() && len(got.Diagnostics) == 0) != tc.clean || !tc.clean && strings.HasPrefix(tc.raw, "{") && strings.Contains(got.Text, "Checks passed.") {
			t.Errorf("wrong report for %s: %#v", tc.raw, got)
		}
	}
}

func TestTruncatedCheckCannotClearOriginalError(t *testing.T) {
	dir := t.TempDir()
	const fake = `#!/bin/sh
printf '{"ok":true,"diagnostics":[]}'
printf '%140000s' 'x'
`
	if err := os.WriteFile(filepath.Join(dir, "ferro"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	cmd := runner.Command{Program: "ferro", ID: "check", Risk: "inspect"}
	result := runner.Run(t.Context(), dir, dir, cmd)
	if result.HasDiagnosticReport() || !strings.Contains(result.Text, "truncated") || strings.Contains(result.Text, "Checks passed.") {
		t.Fatal("wrong result for clipped check")
	}
}

func TestUnsuccessfulCheckCannotClearOriginalError(t *testing.T) {
	dir := t.TempDir()
	const fake = `#!/bin/sh
printf '{"ok":true,"diagnostics":[]}'
exit 1
`
	if err := os.WriteFile(filepath.Join(dir, "ferro"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	cmd := runner.Command{Program: "ferro", ID: "check", Risk: "inspect"}
	result := runner.Run(t.Context(), dir, dir, cmd)
	if result.HasDiagnosticReport() || !result.Failed || strings.Contains(result.Text, "Checks passed.") {
		t.Fatal("wrong result for unsuccessful check", result)
	}
}
