package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestWorkflowExportDisclosesEmbeddedTasks(t *testing.T) {
	const title = "Review confidential roadmap"
	const status = "In progress"
	board, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{{Title: title, Status: status}})
	if err != nil {
		t.Fatal(err)
	}
	form, err := board.TaskHandoff(mod.TasksOpen)
	if err != nil {
		t.Fatal(err)
	}
	form.ID, form.Name = "handoff", "Shift report"
	const answer = "Private owner"
	const fallback = "Private next step"
	form.Fields[1].Default = fallback
	w, saved := withMod(t, form, nil)
	t.Cleanup(w.mods.stop)
	w.dir = t.TempDir()
	typeText(w, answer)
	if w.mods.forms[saved.ID].values()["owner"] != answer {
		t.Fatal("missing live form answer")
	}
	keyboard(w, tcell.KeyF2)
	w.draft.set("Export workflow Shift report to report.json")
	path := filepath.Join(w.dir, "report.json")
	keyboard(w, tcell.KeyEnter)
	if w.menu != workflowExportField || w.query.text() != "report.json" {
		t.Fatal("expected export destination", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, path) {
		t.Fatal("expected confirmation", w.notice)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("output must not exist before approval", err)
	}
	disclosure := strings.ToLower(w.question)
	for _, want := range []string{"template text", "task titles", "statuses", "excludes answers", "defaults"} {
		if !strings.Contains(disclosure, want) {
			t.Errorf("missing %q in disclosure %q", want, w.question)
		}
	}
	for _, private := range []string{title, status, answer, fallback, "{owner}"} {
		if strings.Contains(w.question, private) {
			t.Fatal("confirmation exposed template or form data")
		}
	}
	typeText(w, "y")
	exported, err := mod.LoadWorkflowTemplate(path)
	if err != nil || exported.Template != form.Template || !strings.Contains(exported.Template, title) || !strings.Contains(exported.Template, status) {
		t.Fatal("approved export must retain the task snapshot", err, w.notice)
	}
	data := string(mustRead(t, path))
	if strings.Contains(data, answer) || strings.Contains(data, fallback) || !saved.Current() {
		t.Fatal("export included form data or changed the original")
	}
}
