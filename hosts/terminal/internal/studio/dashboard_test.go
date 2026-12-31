package studio

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"github.com/gdamore/tcell/v2"
)

const dashboardProposal = "```ferro-ui\n" + `{"split":"row","ratio":65,"a":{"pane":"chat"},"b":{"pane":"panel","title":"Build board","items":[{"label":"Compile","action":"build"},{"label":"Check","binding":"run.check"},{"label":"Reminder","value":"Review changes"}]}}` + "\n```"

func TestDashboardBindingsAreClosed(t *testing.T) {
	for _, binding := range []string{"run.check", "run.test", "run.build", "workspace.files", "tools.ready"} {
		if _, err := decodeLayout(`{"pane":"panel","title":"Status","items":[{"label":"Fact","binding":"` + binding + `"}]}`); err != nil {
			t.Errorf("binding %s rejected: %v", binding, err)
		}
	}
	for _, item := range []string{
		`"binding":"run.private.demo"`, `"binding":"run.recall"`, `"binding":"env.PATH"`,
		`"binding":"tools.ready","value":"99"`, `"binding":"run.check","action":"check"`,
		`"action":"test","value":"passed"`, `"binding":"workspace.files","command":"scan"`,
	} {
		if _, err := decodeLayout(`{"pane":"panel","title":"Status","items":[{"label":"Fact",` + item + `}]}`); err == nil {
			t.Errorf("accepted %s", item)
		}
	}
}

func TestDashboardPreviewInert(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.focus = 1
	p.draft.set("keep this")
	draft := p.draft
	orig := p.layout.clone()
	p.answer(dashboardProposal)
	keyboard(p.workspace, tcell.KeyF6)
	p.paint(p.screen)
	text := screenText(p.screen)
	for _, cue := range []string{"Layout preview", "Conversation", "│", "Build board", "Build project", "AI note", "Review changes", "No result"} {
		if !strings.Contains(text, cue) {
			t.Errorf("preview missing %q", cue)
		}
	}
	if strings.Contains(text, "↵") {
		t.Error("preview advertised a runnable action")
	}
	p.at(100, 4, tcell.Button1)
	p.at(100, 4, tcell.ButtonNone)
	p.screen.SetSize(40, 14)
	p.paint(p.screen)
	if strings.Contains(screenText(p.screen), "Build board") {
		t.Error("preview ignored terminal collapse")
	}
	keyboard(p.workspace, tcell.KeyTab)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Build board") {
		t.Error("collapsed panel inaccessible")
	}
	keyboard(p.workspace, tcell.KeyDown)
	typeText(p.workspace, "d")
	if !reflect.DeepEqual(p.layout, orig) || !reflect.DeepEqual(p.draft, draft) || p.focus != 1 || p.menu != "" || p.busy != "" || p.confirm != nil || p.proposal.kind != "" || p.name != "Project" {
		t.Fatal("review or discard changed the live workspace")
	}
	if _, err := os.Stat(filepath.Join(p.config, "settings.json")); !os.IsNotExist(err) {
		t.Fatal("discard saved the layout")
	}
}

func TestDashboardApprovalUndo(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.focus = 1
	p.zoom = true
	orig := p.layout.clone()
	p.answer(dashboardProposal)
	keyboard(p.workspace, tcell.KeyF6)
	keyboard(p.workspace, tcell.KeyEnter)
	if p.confirm == nil || p.name != "Project" {
		t.Fatal("no confirmation gate")
	}
	typeText(p.workspace, "y")
	if p.layout.B.Title != "Build board" || p.name != "" || p.zoom || p.busy != "" {
		t.Fatal("layout did not apply in isolation")
	}
	p.saveAs("MyBoard")
	keyboard(p.workspace, tcell.KeyCtrlP)
	typeText(p.workspace, "Undo generated layout")
	keyboard(p.workspace, tcell.KeyEnter)
	if !reflect.DeepEqual(p.layout, orig) || p.focus != 1 || !p.zoom || p.name != "Project" || p.menu != "" {
		t.Fatal("undo lost previous pane state")
	}
	if p.saved(t, "MyBoard").B.Title != "Build board" || !reflect.DeepEqual(p.saved(t, "Project"), preset("Project")) {
		t.Fatal("undo changed a saved preset")
	}
	p.menuAt("Commands")
	typeText(p.workspace, "Undo generated layout")
	if len(p.options()) != 0 {
		t.Fatal("undo remained after use")
	}
}

func TestDashboardRecentObservations(t *testing.T) {
	p := newPointerTest(t, "Chat")
	cmd, _ := p.lookup("check")
	observed := time.Now().Add(-6 * time.Minute)
	p.recordRun(cmd, runner.Result{Failed: true, Text: "private output stays out"}, observed)
	p.answer(dashboardProposal)
	p.accept()
	p.paint(p.screen)
	view := screenText(p.screen)
	if !strings.Contains(view, "Stale") || !strings.Contains(view, "Failed") || !strings.Contains(view, observed.Format("15:04")) || strings.Contains(view, "private output") {
		t.Fatal("missing timestamp, stale result or unsafe output")
	}
	p.recordRun(cmd, runner.Result{}, time.Now())
	p.paint(p.screen)
	view = screenText(p.screen)
	if !strings.Contains(view, "Live") || !strings.Contains(view, "Completed") || strings.Contains(view, "Stale") || p.busy != "" {
		t.Fatal("did not show updated read-only result")
	}
}

func TestDashboardCompactPointerAndStaticNote(t *testing.T) {
	p := newPointerTest(t, "Chat")
	p.screen.SetSize(40, 14)
	p.files = []string{"a.ferro", "b.ferro"}
	n, err := decodeLayout(`{"pane":"panel","title":"Today","items":[{"label":"Use version control","value":"Commit first"},{"label":"Files","binding":"workspace.files"},{"label":"Tools","binding":"tools.ready"}]}`)
	if err != nil {
		t.Fatal(err)
	}
	p.layout = n
	p.paint(p.screen)
	view := screenText(p.screen)
	if !strings.Contains(view, "AI note") || !strings.Contains(view, "2 files") || !strings.Contains(view, "ready") {
		t.Fatal(view)
	}
	p.at(5, 7, tcell.Button1)
	p.at(5, 7, tcell.ButtonNone)
	if p.active().local().selection != 1 {
		t.Fatal("wrong compact target")
	}
	keyboard(p.workspace, tcell.KeyEnter)
	if p.busy != "" || p.confirm != nil {
		t.Fatal("bound fact started a command")
	}
}

func TestDashboardPreviewLongSource(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.files = []string{"first.ferro", "second.ferro"}
	p.file = 1
	p.source = "first row\n" + strings.Repeat("middle row\n", 50) + "last row"
	p.answer("```ferro-ui\n" + `{"split":"row","ratio":25,"a":{"pane":"files"},"b":{"pane":"source"}}` + "\n```")
	keyboard(p.workspace, tcell.KeyF6)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "second.ferro") || strings.Count(screenText(p.screen), "first.ferro") != 1 {
		t.Error("file preview relabeled the selected source")
	}
	keyboard(p.workspace, tcell.KeyTab)
	for range 10 {
		keyboard(p.workspace, tcell.KeyPgDn)
		p.paint(p.screen)
	}
	view := screenText(p.screen)
	if !strings.Contains(view, "last row") || strings.Contains(view, "first row") {
		t.Error("could not scroll to the last row of source")
	}
	keyboard(p.workspace, tcell.KeyPgUp)
	p.paint(p.screen)
	if strings.Contains(screenText(p.screen), "last row") {
		t.Error("page up should move immediately after hitting the end")
	}
	keyboard(p.workspace, tcell.KeyEscape)
	if p.file != 1 || p.proposal.kind != "ferro-ui" || p.menu != "" {
		t.Fatal("preview changed underlying selection or Esc lost the proposal")
	}
}

func TestDashboardUndoAfterReplacingPreset(t *testing.T) {
	p := newPointerTest(t, "Project")
	orig := p.layout.clone()
	p.answer(dashboardProposal)
	p.accept()
	p.saveAs("Project")
	typeText(p.workspace, "y")
	keyboard(p.workspace, tcell.KeyCtrlP)
	typeText(p.workspace, "Undo generated layout")
	keyboard(p.workspace, tcell.KeyEnter)
	if !reflect.DeepEqual(p.layout, orig) || p.name != "" {
		t.Fatal("recovered layout must not overwrite the new Project")
	}
	p.open("Chat")
	p.open("Project")
	if p.layout.B.Title != "Build board" {
		t.Fatal("lost the replacement preset")
	}
}

func TestDashboardReadsExistingPanels(t *testing.T) {
	p := newPointerTest(t, "Chat")
	// Older saved layouts allowed a descriptive value next to an action.
	p.layout = node{Pane: "panel", Title: "Tools", Items: []item{{Label: "Run tests", Action: "test", Value: "Fast"}}}
	p.saveAs("Legacy")
	if saved := p.saved(t, "Legacy"); !reflect.DeepEqual(saved, p.layout) {
		t.Fatal("legacy panel failed to round-trip")
	}
}

func TestDashboardNarrowTrustedLabels(t *testing.T) {
	p := newPointerTest(t, "Chat")
	p.screen.SetSize(85, 18)
	p.ready["build"] = false
	p.answer("```ferro-ui\n" + `{"split":"row","ratio":70,"a":{"pane":"chat"},"b":{"pane":"panel","title":"Project","items":[{"label":"Open file","action":"build"},{"label":"Passed","binding":"run.test"}]}}` + "\n```")
	keyboard(p.workspace, tcell.KeyF6)
	p.paint(p.screen)
	view := screenText(p.screen)
	if strings.Contains(view, "Passed") || !strings.Contains(view, "Build project") || !strings.Contains(view, "Unavailable") {
		t.Fatal("narrow panes must prioritize verified labels over model-supplied claims")
	}
}
