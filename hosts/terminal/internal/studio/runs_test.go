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

// Hold the completion event until the test has navigated through the menu.
// The renderer receives snapshots independently of child process scheduling.
func beginRun(t *testing.T, w *workspace) {
	t.Helper()
	cmd := runner.Command{ID: "build", Label: "Build", Program: "/bin/echo", Args: []string{"completed output"}, Risk: "inspect"}
	w.request(cmd)
	if w.cancel == nil {
		t.Fatal("could not launch fixture")
	}
	t.Cleanup(w.cancel)
	w.receive(update{progress: "initial output"})
}

func finishRun(t *testing.T, w *workspace) {
	t.Helper()
	timer := time.NewTimer(4 * time.Second)
	defer timer.Stop()
	for w.busy != "" {
		select {
		case event := <-w.updates:
			w.receive(event)
		case <-timer.C:
			t.Fatal("tool did not finish")
		}
	}
}

func TestRunsBrowseDuringTaskAndResumeLive(t *testing.T) {
	p := newPointerTest(t, "Tools")
	p.screen.SetSize(40, 14)
	w := p.workspace
	cmd, _ := w.lookup("test")
	w.recordRun(cmd, runner.Result{Text: "past output"}, time.Now())
	beginRun(t, w)
	keyboard(w, tcell.KeyF7)
	w.paint(p.screen)
	text := screenText(p.screen)
	if !strings.Contains(text, "Live") || !strings.Contains(text, "Enter Open") || strings.Contains(text, "Rerun") {
		t.Errorf("live and saved results should be available\n%s", text)
	}
	keyboard(w, tcell.KeyDown)
	typeText(w, "r")
	if w.confirm != nil || w.menu != "Runs" {
		t.Fatal("offered to run another command")
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != "" || w.output != "past output" || w.active().Pane != "output" {
		t.Fatal("could not open saved report during task")
	}
	w.receive(update{progress: "updated output"})
	w.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "past output") || !strings.Contains(screenText(p.screen), "F7 Live") {
		t.Fatal("progress replaced the selected report or hid live control", screenText(p.screen))
	}
	keyboard(w, tcell.KeyF7)
	w.paint(p.screen)
	p.at(4, 5, tcell.Button1)
	if w.menu != "" || w.output != "updated output" || w.resultName != "Build" {
		t.Fatal("clicking Live did not restore the most recent frame")
	}
	w.receive(update{progress: "more progress"})
	if w.output != "more progress" {
		t.Fatal("live output did not resume")
	}
	finishRun(t, w)
	if w.output != "completed output" {
		t.Fatal("final report missing from live view")
	}
}

func TestRunsKeepEvictedDiagnostics(t *testing.T) {
	p := errorsPane(t)
	w := p.workspace
	cmd, _ := w.lookup("check")
	w.recordRun(cmd, runner.Result{Text: "old report", Diagnostics: w.diagnostics.items}, time.Now())
	for i := range 4 {
		w.recordRun(cmd, runner.Result{Text: fmt.Sprintf("newer %d", i)}, time.Now())
	}
	beginRun(t, w)
	keyboard(w, tcell.KeyF7)
	for range 5 {
		keyboard(w, tcell.KeyDown)
	}
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyDown)
	if !w.hasDiagnostics() || w.diagnostics.selected != 1 {
		t.Fatal("old diagnostics not selectable")
	}
	w.receive(update{progress: "updated output"})
	if !w.hasDiagnostics() || w.diagnostics.selected != 1 {
		t.Fatal("progress reset diagnostic selection")
	}
	keyboard(w, tcell.KeyEnter)
	if w.active().Pane != "source" || w.active().local().line != 3 {
		t.Fatal("could not open an old diagnostic while streaming")
	}
	w.show("output")
	finishRun(t, w)
	if w.output != "old report" || !w.hasDiagnostics() || w.diagnostics.selected != 1 || w.resultName != cmd.Label {
		t.Fatal("completion changed the selected report")
	}
	if len(w.runs.latest) != 5 || w.runs.latest[0].result.Text != "completed output" || w.runs.latest[4].result.Text != "newer 0" {
		t.Fatal("incorrect retained reports")
	}
	if status, _, ok := w.lastRun("build"); !ok || status != "Completed" {
		t.Fatal("background result missing from dashboard")
	}
	keyboard(w, tcell.KeyCtrlG)
	if !strings.Contains(w.attachment, "main.ferro:3:4") {
		t.Fatal("wrong diagnostic after eviction", w.attachment)
	}
}

func TestRunsPreserveScrolledReport(t *testing.T) {
	p := newPointerTest(t, "Tools")
	w := p.workspace
	cmd, _ := w.lookup("check")
	report := strings.Repeat("old log\n", 90)
	w.recordRun(cmd, runner.Result{Text: report}, time.Now())
	beginRun(t, w)
	keyboard(w, tcell.KeyF7)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyPgDn)
	w.paint(p.screen)
	offset := w.active().local().scroll
	if offset == 0 || w.output != report {
		t.Fatal("could not scroll old log during task")
	}
	w.receive(update{progress: "latest output"})
	w.paint(p.screen)
	if w.active().local().scroll != offset || w.output != report {
		t.Fatal("scroll changed on progress")
	}
	finishRun(t, w)
	w.paint(p.screen)
	if w.active().local().scroll != offset || w.output != report || !strings.Contains(screenText(p.screen), "Completed") {
		t.Fatal("completion lost the old log or hid the outcome")
	}
	keyboard(w, tcell.KeyF7)
	keyboard(w, tcell.KeyEnter)
	if w.output != "completed output" || w.active().local().scroll != 0 {
		t.Fatal("newly completed report did not open")
	}
}

func TestRunsCompletionKeepsHighlightedOldest(t *testing.T) {
	p := newPointerTest(t, "Tools")
	p.screen.SetSize(40, 14)
	w := p.workspace
	for i := range 5 {
		w.recordRun(runner.Command{Label: fmt.Sprintf("Report %d", i)}, runner.Result{Text: fmt.Sprint(i)}, time.Now())
	}
	beginRun(t, w)
	keyboard(w, tcell.KeyF7)
	for range 5 {
		keyboard(w, tcell.KeyDown)
	}
	finishRun(t, w)
	w.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Report 0") || w.choice != 5 {
		t.Fatal("completion evicted the row under the cursor", screenText(p.screen))
	}
	keyboard(w, tcell.KeyEnter)
	if w.output != "0" {
		t.Fatal("opened a different report")
	}
	keyboard(w, tcell.KeyF7)
	if len(w.options()) != 5 {
		t.Fatal("highlighted row outlived the menu")
	}
}

func TestRunsHistoryDiagnosticWarnings(t *testing.T) {
	p := newPointerTest(t, "Tools")
	w := p.workspace
	cmd, _ := w.lookup("check")
	w.recordRun(cmd, runner.Result{Diagnostics: []runner.Diagnostic{{File: "gone.ferro", Line: 1, Column: 2}}}, time.Now())
	beginRun(t, w)
	keyboard(w, tcell.KeyF7)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	w.paint(p.screen)
	text := screenText(p.screen)
	if !strings.Contains(text, "Source file missing") || !strings.Contains(text, "Working · Build") {
		t.Fatal("active status hid the diagnostic warning", text)
	}
	finishRun(t, w)
}

func TestRunsNarrowMenuLongLabel(t *testing.T) {
	p := newPointerTest(t, "Tools")
	p.screen.SetSize(40, 14)
	w := p.workspace
	for i := range 5 {
		w.recordRun(runner.Command{Label: fmt.Sprintf("Report %d", i)}, runner.Result{}, time.Now())
	}
	w.request(runner.Command{ID: "long", Program: "/bin/echo", Label: strings.Repeat("Long name ", 8), Risk: "inspect"})
	t.Cleanup(w.cancel)
	keyboard(w, tcell.KeyF7)
	for range 5 {
		keyboard(w, tcell.KeyDown)
	}
	w.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Report 0") {
		t.Error("busy message covered a report", screenText(p.screen))
	}
	finishRun(t, w)
	w.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Report 0") {
		t.Error("completion covered a report", screenText(p.screen))
	}
}

func TestRunsCancelFromHistory(t *testing.T) {
	w := fixture(t)
	cmd, _ := w.lookup("check")
	w.recordRun(cmd, runner.Result{Text: "past output"}, time.Now())
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	w.request(runner.Command{Program: exe, ID: "build", Label: "Build", Risk: "inspect", Args: []string{"-test.run=^TestRunProcess$", "--", "--run-fixture"}})
	t.Cleanup(w.cancel)
	keyboard(w, tcell.KeyF7)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlC)
	finishRun(t, w)
	if w.output != "past output" || w.runs.latest[0].result.Outcome() != "Canceled" || w.quit {
		t.Fatal("cancellation displaced history or failed to stop the task")
	}
}

func TestRunsHighlightedEvictionStillRequiresApproval(t *testing.T) {
	w := fixture(t)
	cmd := runner.Command{ID: "approval", Label: "Test action", Program: "/bin/echo", Args: []string{"original action"}, Risk: "execute"}
	w.commands = append(w.commands, cmd)
	w.recordRun(cmd, runner.Result{}, time.Now())
	for range 4 {
		w.recordRun(runner.Command{ID: "other", Label: "Other"}, runner.Result{}, time.Now())
	}
	beginRun(t, w)
	keyboard(w, tcell.KeyF7)
	for range 5 {
		keyboard(w, tcell.KeyDown)
	}
	finishRun(t, w)
	typeText(w, "r")
	if w.confirm == nil || !strings.Contains(w.question, "original action") || w.busy != "" {
		t.Fatal("rerun changed target or skipped approval", w.question)
	}
}
