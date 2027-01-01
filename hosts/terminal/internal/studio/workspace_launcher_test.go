package studio

import (
	"os"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestWorkspaceLauncherIntent(t *testing.T) {
	for _, text := range []string{
		"Build a workspace launcher",
		"Create me a workspace dashboard beside Chat",
		"Please create my workspace launcher.",
		"  MAKE A WORKSPACE DASHBOARD!  ",
		"Please  build me a workspace launcher beside chat.",
	} {
		if got := requestedDashboardStarter(text); got != "Workspace launcher" {
			t.Errorf("missed %q, got %q", text, got)
		}
	}
	for _, text := range []string{
		"Create my workspace launcher and save",
		"Build a workspace dashboard beside Chat. Run tests",
		"Build a workspace launcher\nPublish it",
		"Build a workspace\tlauncher",
		"Build a workspace launcher in my app",
		"How do I build a workspace dashboard?",
		"Open my workspace launcher",
		"Create my workspace",
		"Build a dashboard for my workspace",
	} {
		if got := requestedDashboardStarter(text); got != "" {
			t.Errorf("claimed %q as %q", text, got)
		}
	}
}

func TestWorkspaceLauncherOffline(t *testing.T) {
	for _, request := range []string{"Build a workspace launcher", "Create me a workspace dashboard beside Chat"} {
		t.Run(request, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.prefs.Agent = "offline"
			w.attachment = "private notes"
			w.draft.set("")
			typeText(w, request)
			if !w.localDashboardRequest(request) {
				t.Error("launcher could escape local follow-up routing")
			}
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.menu != builderMenu || b.stage != builderChat || !b.focus || b.history.Revision() != 1 || b.original != nil || b.preview.entry.Title != "Workspace launcher" {
				t.Fatal("missing local launcher preview", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyCtrlS)
			if w.menu != wizardMenu {
				t.Fatal("save skipped review", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEscape)
			if w.menu != builderMenu || b.history.Revision() != 1 {
				t.Fatal("cancel lost launcher draft")
			}
			files, err := os.ReadDir(w.prefs.ModDirectory)
			if err != nil || len(files) != 0 || len(w.mods.entries) != 0 || w.layout.Pane != "chat" {
				t.Fatal("launcher saved or placed before approval", err)
			}
			if w.draft.text() != "" || w.attachment != "private notes" || len(w.history) != 0 || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
				t.Fatal("preview dispatched work or changed private context")
			}
		})
	}
}
