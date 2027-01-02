package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestLinkedWorkflowReusesStatusForm(t *testing.T) {
	for _, mode := range []string{"keyboard", "click", "standalone", "zoom"} {
		t.Run(mode, func(t *testing.T) {
			form := previewExample()
			launcher, err := mod.WorkflowDashboard([]string{form.ID})
			if err != nil {
				t.Fatal(err)
			}
			launcher.ID, launcher.Name = "launcher", "Launcher"
			w, source := withMod(t, launcher, nil)
			t.Cleanup(w.mods.stop)
			if err := w.modCatalog().Create(t.TempDir(), form); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			target := w.modNamed(form.ID)
			if target == nil {
				t.Fatal("missing saved workflow")
			}
			w.prefs.Panes = map[string]paneBinding{"status": {Form: target.ID, Path: target.Path}}
			w.layout = node{Split: "row", Ratio: 58, A: &node{Pane: "mod", Mod: source.ID}, B: &node{Pane: "status"}}
			w.focus = 1
			s := composerScreen(t, 120, 32)
			w.paint(s)
			typeText(w, "private-answer")
			keyboard(w, tcell.KeyEnter)
			status := w.layout.B
			local := w.paintedStatusForm(status, target)
			if local == nil || !strings.Contains(local.result, "private-answer") {
				t.Fatal("missing local preview")
			}
			result := local.result
			w.draft.set("unsent")
			w.attachment = "private context"
			expected := status
			if mode == "standalone" {
				expected = w.layout.A.addMod(target.ID)
			}
			w.focus = 0
			w.zoom = mode == "zoom"
			w.paint(s)
			leaves := w.layout.leaves()
			if mode != "click" {
				keyboard(w, tcell.KeyEnter)
			} else {
				view := w.active().dashboardFor(&source)
				w.dashboardAction(&source, view.click(2, 0))
			}
			w.paint(s)
			if w.active() != expected || w.zoom || !slices.Equal(w.layout.leaves(), leaves) || w.layout.Ratio != 58 {
				t.Errorf("unexpected workflow focus, got %s with %d panes", w.active().Pane, len(w.layout.leaves()))
			}
			if current := w.paintedStatusForm(status, target); current != local || current.fields["who"].text() != "private-answer" || current.result != result {
				t.Fatal("lost private Status form state")
			}
			if w.modContext(target.ID).body != "" || (w.mods.forms[target.ID] != nil && w.mods.forms[target.ID].fields["who"].text() != "") {
				t.Fatal("private answer entered standalone workflow context")
			}
			assertPaneChatLocal(t, w)
			if w.draft.text() != "unsent" || w.menu != "" || len(w.runs.latest) != 0 || w.parallel.busy() || w.mods.builder.replies != nil || w.mods.builder.request.Prompt != "" {
				t.Fatal("workflow link initiated work or disturbed Chat")
			}
		})
	}
}
