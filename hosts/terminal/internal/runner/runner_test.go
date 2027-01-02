package runner_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

func fixture(t *testing.T, args ...string) runner.Command {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return runner.Command{Program: exe, Label: "Test tool", Args: append([]string{"-test.run=^TestProcess$", "--"}, args...)}
}

// TestProcess lets tests invoke this executable with actual argv, pipes and signals.
func TestProcess(t *testing.T) {
	i := slices.Index(os.Args, "--")
	if i < 0 {
		return
	}
	args := os.Args[i+1:]
	switch args[0] {
	case "argv":
		cwd, _ := os.Getwd()
		fmt.Printf("%s\n%s\n%s\n", cwd, filepath.SplitList(os.Getenv("PATH"))[0], strings.Join(args[1:], " "))
	case "designer":
		fmt.Print(os.Getenv("FERRO_DESIGNER_CORE_BIN"))
	case "write":
		fmt.Print(args[1])
	case "failure":
		fmt.Fprint(os.Stderr, args[1])
		os.Exit(3)
	case "flood":
		fmt.Print(strings.Repeat("X", 1<<20))
	case "disk":
		var call struct {
			Params struct {
				Name      string
				Arguments struct{ Path string }
			}
		}
		if err := json.NewDecoder(os.Stdin).Decode(&call); err != nil || call.Params.Name != "ferro_drill_directory" || call.Params.Arguments.Path != args[1] {
			fmt.Fprintln(os.Stderr, "Wrong disk query")
			os.Exit(4)
		}
		fmt.Print(`{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"{\"children\":[{\"name\":\"src\",\"size_label\":\"12 KB\"}],\"total_label\":\"15 KB\",\"partial\":true}"}],"isError":false}}`)
	case "architect":
		var call struct {
			Params struct {
				Name      string
				Arguments struct{ Root string }
			}
		}
		if err := json.NewDecoder(os.Stdin).Decode(&call); err != nil || call.Params.Name != args[1] || call.Params.Arguments.Root != args[2] {
			fmt.Fprintln(os.Stderr, "Wrong architecture question")
			os.Exit(4)
		}
		reply, _ := json.Marshal(args[3])
		fmt.Printf(`{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":%s}],"isError":%s}}`, reply, args[4])
	case "private":
		content, err := io.ReadAll(os.Stdin)
		if err != nil || len(content) != 0 {
			os.Exit(5)
		}
		fmt.Print("Private action")
	case "fork":
		child := exec.Command(os.Args[0], "-test.run=^TestProcess$", "--", "wait")
		child.Stdout = os.Stdout
		child.Stderr = os.Stderr
		if err := child.Start(); err != nil {
			os.Exit(6)
		}
		_ = child.Wait()
	case "wait":
		time.Sleep(8 * time.Second)
	default:
		os.Exit(7)
	}
	os.Exit(0)
}

func install(t *testing.T, dir, name string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.Symlink(fixture(t).Program, p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestResolve(t *testing.T) {
	dir := t.TempDir()
	external := t.TempDir()
	fallback := install(t, external, "ferro")
	t.Setenv("PATH", external)
	if got := runner.Resolve(dir, "ferro"); got != fallback {
		t.Errorf("PATH executable = %q", got)
	}
	bundled := install(t, dir, "ferro")
	for _, test := range []struct{ program, want string }{
		{"ferro", bundled}, {fallback, fallback}, {"../ferro", ""}, {"./ferro", ""}, {"", ""}, {dir, ""}, {"no-such-tool", ""},
	} {
		if got := runner.Resolve(dir, test.program); got != test.want {
			t.Errorf("Resolve(%q) = %q, want %q", test.program, got, test.want)
		}
	}
}

func TestLiteralArgumentsAndEnvironment(t *testing.T) {
	dir, binDir := t.TempDir(), t.TempDir()
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	testArg := "hello $(exit 2) ; * 'foo'"
	cmd := fixture(t, "argv", testArg)
	got := runner.Run(t.Context(), dir, binDir, cmd)
	if got.Failed || got.Text != dir+"\n"+binDir+"\n"+testArg || got.Duration <= 0 {
		t.Fatalf("unexpected result %+v", got)
	}
	install(t, binDir, "ferro-designer")
	core := install(t, binDir, "ferro-designer-core")
	cmd = fixture(t, "designer")
	cmd.Program = "ferro-designer"
	got = runner.Run(t.Context(), dir, binDir, cmd)
	if got.Failed || got.Text != core {
		t.Fatalf("designer path %+v", got)
	}
}

func TestErrorHandling(t *testing.T) {
	dir := t.TempDir()
	for _, test := range []struct {
		cmd runner.Command
		cue string
	}{
		{runner.Command{Program: "ferro-tool-not-installed"}, "not found"},
		{fixture(t, "failure", "provider failed"), "provider failed"},
		{fixture(t, "write", `{"ok":false,"error":"access denied"}`), "access denied"},
	} {
		got := runner.Run(t.Context(), dir, "", test.cmd)
		if !got.Failed || !strings.Contains(strings.ToLower(got.Text), test.cue) {
			t.Errorf("want %q in failure, got %+v", test.cue, got)
		}
	}
}

func TestDeadlineStopsSubprocessGroup(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	got := runner.Run(ctx, t.TempDir(), "", fixture(t, "fork"))
	if !got.Failed || !strings.Contains(got.Text, "timed out") || got.Duration > 2*time.Second {
		t.Errorf("deadline result %+v", got)
	}
	ctx, cancel = context.WithCancel(t.Context())
	cancel()
	got = runner.Run(ctx, t.TempDir(), "", fixture(t, "wait"))
	if !got.Failed || !strings.Contains(got.Text, "anceled") {
		t.Errorf("cancel result %+v", got)
	}
}

func TestDiskAndPrivateInput(t *testing.T) {
	dir := t.TempDir()
	cmd := fixture(t, "disk", dir)
	cmd.ID = "usage"
	got := runner.Run(t.Context(), dir, "", cmd)
	for _, cue := range []string{"12 KB", "src", "15 KB", "partial"} {
		if got.Failed || !strings.Contains(strings.ToLower(got.Text), strings.ToLower(cue)) {
			t.Errorf("disk missing %q in %+v", cue, got)
		}
	}
	cmd = fixture(t, "private")
	cmd.ID = "usage"
	cmd.Risk = "private"
	cmd.ExpectedSHA256 = fixtureDigest(t, cmd.Program)
	got = runner.Run(t.Context(), dir, "", cmd)
	if got.Failed || got.Text != "Private action" {
		t.Errorf("private output %+v", got)
	}
}

// The running Ferro Architect app answers over MCP. Ferro TUI holds no copy of it.
func TestArchitectAnswers(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		id, tool, report, broken string
		failed                   bool
		want                     string
	}{
		{"analyze", "plugger_analyze", `{"ok":true,"ferro_files":12,"total_loc":1234}`, "false", false, "12 Ferro files · 1234 lines"},
		{"audit", "plugger_audit_atomic", `{"ok":true,"schema_version":1,"violations":[]}`, "false", false, "Checks passed."},
		{"governance", "plugger_governance", `{"ok":false,"violations":[{"file":"a.lock","line":1,"col":2,"message":"missing hash"}]}`, "false", true, "a.lock:1:2  missing hash"},
		{"analyze", "plugger_analyze", "Open Ferro Architect and allow this folder.", "true", true, "Open Ferro Architect and allow this folder."},
		{"audit", "plugger_audit_atomic", "no report", "false", true, "Ferro Architect did not return a valid report."},
	} {
		cmd := fixture(t, "architect", tc.tool, dir, tc.report, tc.broken)
		cmd.ID = tc.id
		got := runner.Run(t.Context(), dir, "", cmd)
		if got.Failed != tc.failed || got.Text != tc.want {
			t.Errorf("%s: got %+v, want %q", tc.id, got, tc.want)
		}
	}
	cmd := fixture(t, "private")
	cmd.ID = "analyze"
	cmd.Risk = "private"
	cmd.ExpectedSHA256 = fixtureDigest(t, cmd.Program)
	if got := runner.Run(t.Context(), dir, "", cmd); got.Failed || got.Text != "Private action" {
		t.Errorf("an add-on got an architecture question: %+v", got)
	}
}

func TestMissingArchitectSaysWhatToInstall(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	got := runner.Run(t.Context(), t.TempDir(), "", runner.Command{ID: "audit", Program: "architect", Args: []string{"mcp"}})
	if !got.Failed || got.Text != "Ferro Architect is not installed. Install the app, then try again." {
		t.Errorf("unexpected result %+v", got)
	}
}

func TestBoundedOutput(t *testing.T) {
	got := runner.Run(t.Context(), t.TempDir(), "", fixture(t, "flood"))
	if got.Failed || len(got.Text) >= 300<<10 || !strings.Contains(got.Text, "truncated") {
		t.Errorf("unexpected output, %d bytes", len(got.Text))
	}
}

func fixtureDigest(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func TestPrivateDigestRequiredAtLaunch(t *testing.T) {
	cmd := fixture(t, "private")
	cmd.Risk = "private"
	for _, digest := range []string{"", strings.Repeat("0", 64)} {
		cmd.ExpectedSHA256 = digest
		got := runner.Run(t.Context(), t.TempDir(), "", cmd)
		if !got.Failed || strings.Contains(got.Text, "Private action") {
			t.Errorf("unverified invocation %+v", got)
		}
	}
}
