package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func templatePreviewFixture(t *testing.T) (*workspace, mod.Manifest) {
	t.Helper()
	t.Setenv("PATH", t.TempDir())
	w := fixture(t)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.agents = nil
	w.prefs.ModDirectory = t.TempDir()
	w.draft.set("private draft")
	templates, err := mod.DashboardTemplates()
	if err != nil || len(templates) == 0 {
		t.Fatal("no templates", err)
	}
	return w, templates[0]
}

func TestOfflineTemplateKeep(t *testing.T) {
	w, m := templatePreviewFixture(t)
	w.ready["test"] = true
	if !w.previewDashboardTemplate(m) {
		t.Fatal("cannot preview offline", w.notice)
	}
	b := &w.mods.builder
	if w.menu != builderMenu || !b.focus || b.history.Revision() != 1 || b.original != nil || b.request.Prompt != "" || b.replies != nil {
		t.Fatal("expected local preview only")
	}
	m.View[0].Children[0].Binding = "run.check"
	if b.preview.entry.View[0].Children[0].Binding != "run.build" {
		t.Fatal("preview aliases caller")
	}
	screen := composerScreen(t, 40, 14)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "Project Pulse") || !strings.Contains(screenText(screen), "Tab Chat") || strings.Contains(screenText(screen), "←→ Edit") {
		t.Fatal("preview footer should offer Chat without suggesting direct edits", screenText(screen))
	}
	keyboard(w, tcell.KeyEnter)
	if w.busy != "" || w.confirm != nil || len(w.runs.latest) > 0 || w.menu != builderMenu {
		t.Fatal("preview dispatched an action")
	}
	keyboard(w, tcell.KeyTab)
	w.paint(screen)
	if got := screenText(screen); !strings.Contains(got, "Offline") || !strings.Contains(got, "Keep it under Quality") || !strings.Contains(got, "Ask Keep this Mod") || strings.Contains(got, "Ask Ask") {
		t.Error("missing offline local instruction", screenText(screen))
	}
	typeText(w, "Make this compact")
	keyboard(w, tcell.KeyEnter)
	w.paint(screen)
	if b.stage != builderChat || b.request.Prompt != "" || b.replies != nil || b.instruction.text() != "Make this compact" || !strings.Contains(screenText(screen), "agent") || !strings.Contains(screenText(screen), "Ctrl+S") {
		t.Fatal("offline edit requires guidance and must retain the instruction", screenText(screen))
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "Keep it under Quality")
	keyboard(w, tcell.KeyEnter)
	path := filepath.Join(w.prefs.ModDirectory, "project-pulse", "mod.json")
	if _, err := os.Stat(path); !os.IsNotExist(err) || w.menu != wizardMenu || w.mods.wizard.menu != "Quality" {
		t.Fatal("expected review before writing")
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != builderMenu || b.history.Revision() != 1 {
		t.Fatal("discarded preview on cancel")
	}
	keyboard(w, tcell.KeyCtrlS)
	keyboard(w, tcell.KeyEnter)
	finishRevisionScan(t, w)
	e := w.modNamed("project-pulse")
	if e == nil || e.ChatEnabled || e.Title != m.Title || w.active().Mod != e.ID || w.draft.text() != "private draft" || len(w.runs.latest) != 0 || w.confirm != nil || w.busy != "" {
		t.Fatal("template not registered privately or changed workspace", w.notice)
	}
}

func TestTemplatePreviewGuards(t *testing.T) {
	for _, guard := range []string{"invalid dashboard", "form", "queued", "waiting", "busy", "approval", "active builder"} {
		t.Run(guard, func(t *testing.T) {
			w, m := templatePreviewFixture(t)
			switch guard {
			case "invalid dashboard":
				m.View[0].Children[0].Binding = "private"
			case "form":
				m = previewExample()
				m.ID, m.Name, m.Menu = "preview", "Preview", "Mods"
			case "queued":
				w.chat.queue = []followUp{{}}
			case "waiting":
				w.chat.waiting = true
			case "busy":
				w.busy = "working"
			case "approval":
				w.confirm = func() { t.Fatal("approved existing action") }
			case "active builder":
				w.menu = builderMenu
				w.mods.builder.instruction.set("not saved")
			}
			menu := w.menu
			if w.previewDashboardTemplate(m) || w.menu != menu || w.mods.builder.history.Revision() != 0 || w.draft.text() != "private draft" || w.notice == "" {
				t.Fatal("template replaced pending work or failed silently", w.notice)
			}
		})
	}
}

func TestTemplateEditReviewAndLocalUndo(t *testing.T) {
	w, m := templatePreviewFixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	if !w.previewDashboardTemplate(m) {
		t.Fatal(w.notice)
	}
	keyboard(w, tcell.KeyTab)
	revisionReply(t, w, strings.Replace(roundTripDashboard, "Project Pulse", "New title", 1))
	w.agents = nil
	typeText(w, "undo")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if b.preview.entry.Title != m.Title || b.stage != builderChat || b.replies != nil {
		t.Fatal("offline undo did not restore template")
	}
}
