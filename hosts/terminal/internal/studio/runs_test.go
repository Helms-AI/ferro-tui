package studio

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"github.com/gdamore/tcell/v2"
)

func TestRunHistoryAndLatestObservation(t *testing.T) {
	w := fixture(t)
	at := time.Unix(4000, 0)
	first, _ := w.lookup("check")
	w.recordRun(first, runner.Result{Text: "first"}, at)
	second, _ := w.lookup("test")
	for i := range 6 {
		w.recordRun(second, runner.Result{Failed: i == 5, Text: "bounded", Duration: 17 * time.Millisecond}, at.Add(time.Duration(i+1)*time.Second))
	}
	if len(w.runs.latest) != 5 || !w.runs.latest[0].result.Failed {
		t.Fatal("not newest five")
	}
	if status, when, ok := w.lastRun("check"); !ok || status != "Completed" || !when.Equal(at) {
		t.Fatal("lost dashboard fact on eviction", status, when)
	}
	if status, when, ok := w.lastRun("test"); !ok || status != "Failed" || !when.Equal(at.Add(6*time.Second)) {
		t.Fatal(status, when)
	}
	w.recordRun(runner.Command{ID: "private.secret", Risk: "private"}, runner.Result{}, at)
	if _, _, ok := w.lastRun("private.secret"); ok {
		t.Fatal("published private observation")
	}
}

func TestRunsScreenOpensDiagnostics(t *testing.T) {
	p := newPointerTest(t, "Tools")
	w := p.workspace
	p.screen.SetSize(40, 14)
	keyboard(w, tcell.KeyF7)
	p.paint(p.screen)
	if w.menu != "Runs" || !strings.Contains(screenText(p.screen), "Recent runs") || !strings.Contains(screenText(p.screen), "No runs") {
		t.Fatal("missing empty state", screenText(p.screen))
	}
	keyboard(w, tcell.KeyEscape)
	cmd, _ := w.lookup("check")
	w.recordRun(cmd, runner.Result{Duration: 18 * time.Millisecond, Failed: true, Text: "compiler report", Diagnostics: []runner.Diagnostic{{File: "main.ferro", Line: 2, Column: 4, Message: "unknown"}}}, time.Now())
	w.recordRun(cmd, runner.Result{Text: "fine"}, time.Now())
	keyboard(w, tcell.KeyF7)
	keyboard(w, tcell.KeyDown)
	p.paint(p.screen)
	text := screenText(p.screen)
	for _, word := range []string{"Failed", "18ms", "Rerun"} {
		if !strings.Contains(text, word) {
			t.Error("missing "+word, text)
		}
	}
	keyboard(w, tcell.KeyEnter)
	if w.output != "compiler report" || !w.hasDiagnostics() || w.active().Pane != "output" {
		t.Fatal("report did not reopen")
	}
	keyboard(w, tcell.KeyF7)
	p.paint(p.screen)
	p.at(4, 5, tcell.Button1)
	if w.output != "fine" || w.hasDiagnostics() || w.active().Pane != "output" {
		t.Fatal("mouse did not restore the selected report")
	}
}

func TestRunProcess(t *testing.T) {
	if !slices.Contains(os.Args, "--run-fixture") {
		return
	}
	fmt.Print(strings.Repeat("stage\n", 60), "live marker\n")
	time.Sleep(8 * time.Second)
}

func TestRunsWhileWorking(t *testing.T) {
	p := newPointerTest(t, "Tools")
	p.screen.SetSize(40, 14)
	w := p.workspace
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := runner.Command{Program: exe, ID: "check", Label: "Check", Risk: "inspect", Args: []string{"-test.run=^TestRunProcess$", "--", "--run-fixture"}}
	w.request(cmd)
	defer w.cancel()
	timer := time.NewTimer(4 * time.Second)
	defer timer.Stop()
	for w.busy != "" {
		select {
		case event := <-w.updates:
			w.receive(event)
			if event.progress == "" {
				continue
			}
			w.paint(p.screen)
			if !strings.Contains(screenText(p.screen), "live marker") || len(w.runs.latest) != 0 {
				t.Errorf("output did not follow running tool %s", screenText(p.screen))
			}
			keyboard(w, tcell.KeyF7)
			w.paint(p.screen)
			text := screenText(p.screen)
			if !strings.Contains(text, "Stop task") || !strings.Contains(text, "in progress") || !strings.Contains(text, "Working · Check") {
				t.Errorf("running state missing from F7 %s", text)
			}
			keyboard(w, tcell.KeyCtrlC)
		case <-timer.C:
			t.Fatal("command not stopped")
		}
	}
	if len(w.runs.latest) != 1 || w.runs.latest[0].result.Outcome() != "Canceled" || !strings.Contains(w.output, "live marker") {
		t.Fatal("missing canceled report")
	}
}

func TestRerunRequiresApprovalAndRechecksInputs(t *testing.T) {
	for _, kind := range []string{"private", "execute", "write", "inspect"} {
		t.Run(kind, func(t *testing.T) {
			w := fixture(t)
			cmd := runner.Command{Program: "/bin/echo", ID: "sample", Label: "Sample", Risk: kind, Args: []string{"status"}}
			if kind == "inspect" {
				cmd.Args = []string{"@image"}
			}
			w.commands = append(w.commands, cmd)
			// A saved invocation cannot replace today's command or bypass review.
			historical := cmd
			historical.Args = []string{"previous input"}
			w.recordRun(historical, runner.Result{Text: "prior result"}, time.Now())
			for range 2 {
				keyboard(w, tcell.KeyF7)
				typeText(w, "r")
				if w.busy != "" {
					t.Fatal("started before approval")
				}
				if kind == "inspect" {
					if w.input == nil || w.query.text() != "" {
						t.Fatal("did not request image again")
					}
				} else if w.confirm == nil || !strings.Contains(w.question, "status") || strings.Contains(w.question, "previous input") {
					t.Fatal("missing fresh command approval", w.question)
				}
				keyboard(w, tcell.KeyEscape)
			}
		})
	}
}

func TestRunsCaptureToolCompletion(t *testing.T) {
	w := fixture(t)
	exe, err := exec.LookPath("echo")
	if err != nil {
		t.Fatal(err)
	}
	cmd, _ := w.lookup("check")
	cmd.Program = exe
	cmd.Args = []string{"done"}
	w.startTool(cmd)
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	for w.busy != "" {
		select {
		case event := <-w.updates:
			w.receive(event)
		case <-timer.C:
			t.Fatal("tool did not finish")
		}
	}
	if len(w.runs.latest) != 1 || w.output != "done" || w.runs.latest[0].result.Text != w.output {
		t.Fatal("completion not retained", w.output)
	}
	if files, err := os.ReadDir(w.config); err != nil || len(files) > 0 {
		t.Fatal("tool output persisted", err)
	}
}

func TestRunInputsNeverBypassApproval(t *testing.T) {
	w := fixture(t)
	cmd := runner.Command{ID: "input", Label: "Input", Risk: "write", Program: "/bin/echo", Args: []string{"@query"}}
	w.request(cmd)
	if w.input == nil {
		t.Fatal("missing input")
	}
	typeText(w, "needle")
	keyboard(w, tcell.KeyEnter)
	if w.busy != "" || w.confirm == nil || !strings.Contains(w.question, "needle") {
		t.Fatal("input bypassed approval")
	}
}
