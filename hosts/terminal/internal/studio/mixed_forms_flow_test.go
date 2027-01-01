package studio

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestMixedFormsFlow(t *testing.T) {
	source, err := mod.TextWorkflow("Release owners", []string{"Owner"})
	if err != nil {
		t.Fatal(err)
	}
	source.ID, source.Name = "team", "Team contacts"
	source.Fields[0].Default = "private default"
	source.Template = "Check with {owner}"
	w, saved := withMod(t, source, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.mods.forms[saved.ID].fields["owner"].set("private answer")
	w.prefs.ModDirectory = t.TempDir()
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.prefs.Agent = "offline"
	w.agents = nil
	w.attachment = "private notes"
	const request = "Create a workflow called Release from a template"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	for _, title := range []string{"Mission planning", source.Name} {
		keyboard(w, tcell.KeyCtrlU)
		typeText(w, title)
		if rows := w.options(); w.menu != starterMenu || len(rows) != 1 || rows[0].label != title {
			t.Fatal("missing template", title, w.menu, w.notice)
		}
		keyboard(w, tcell.KeyTab)
	}
	keyboard(w, tcell.KeyCtrlR)
	if rows := w.options(); len(rows) != 2 || !strings.Contains(rows[0].label, "Mission planning") || !strings.Contains(rows[1].label, source.Name) {
		t.Fatal("expected both marked workflows in order", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyRight)
	if rows := w.options(); len(rows) != 2 || !strings.Contains(rows[0].label, source.Name) || w.draft.text() != request {
		t.Fatal("expected saved workflow first and unchanged request")
	}
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	check := func(m mod.Manifest, count int) {
		t.Helper()
		if len(m.Fields) != count || m.Fields[0].ID != "owner" || m.Fields[0].Default != "" || b.preview.form.values()["owner"] != "" || m.Title != "Release" {
			t.Fatal("expected renamed workflow with empty owner")
		}
		raw, err := json.Marshal(m)
		if err != nil || strings.Contains(string(raw), "private") {
			t.Fatal("private default, answer or attachment copied into design", err)
		}
		if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 1 || !saved.Current() || w.mods.forms[saved.ID].values()["owner"] != "private answer" || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
			t.Fatal("unexpected write, dispatch or private context change", err)
		}
	}
	combined := b.preview.entry.Manifest
	if w.menu != builderMenu || b.history.Revision() != 2 || b.original != nil || w.draft.text() != "" {
		t.Fatal("expected combined preview", w.menu, w.notice)
	}
	check(combined, 5)
	mission, err := mod.MissionPlanningTemplate()
	if err != nil {
		t.Fatal(err)
	}
	if combined.Template != "## "+source.Title+"\n\n"+source.Template+"\n\n## "+mission.Title+"\n\n"+mission.Template || !reflect.DeepEqual(combined.Fields[1:], mission.Fields) {
		t.Fatal("expected original workflow titles and content in reviewed order")
	}
	keyboard(w, tcell.KeyCtrlZ)
	check(b.preview.entry.Manifest, 1)
	if b.preview.entry.Template != source.Template {
		t.Fatal("undo did not restore first source")
	}
	keyboard(w, tcell.KeyCtrlY)
	check(b.preview.entry.Manifest, 5)
	if !reflect.DeepEqual(b.preview.entry.Manifest, combined) {
		t.Fatal("redo changed composition")
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != wizardMenu || w.mods.wizard.step != 5 {
		t.Fatal("expected save review", w.menu, w.notice)
	}
	review := w.mods.wizard.manifest()
	check(review, 5)
	if review.ID != "release" || review.Template != combined.Template {
		t.Fatal("review changed name or content")
	}
}
