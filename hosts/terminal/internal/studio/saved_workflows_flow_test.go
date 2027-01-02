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

func TestSavedWorkflowsFlow(t *testing.T) {
	first, err := mod.TextWorkflow("Release owners", []string{"Owner"})
	if err != nil {
		t.Fatal(err)
	}
	first.ID, first.Name = "team", "Brief"
	first.Fields[0].Default = "private default"
	first.Template = "Check with {owner}"
	second, err := mod.StatusReportTemplate()
	if err != nil {
		t.Fatal(err)
	}
	second.ID, second.Name, second.Title = "daily", "Status report", "Daily snapshot"
	second.Template = "Saved status: {status} for {subject} with {notes}"
	second.Fields[1].Default = "Blocked"
	w, saved := withMod(t, first, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	if err := w.modCatalog().Create(t.TempDir(), second); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 2 {
		t.Fatal("expected both saved workflows", err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	daily := w.modNamed(second.ID)
	if daily == nil {
		t.Fatal("missing saved status report")
	}
	w.mods.forms[saved.ID].fields["owner"].set("private answer")
	w.prefs.ModDirectory = t.TempDir()
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.prefs.Agent = "offline"
	w.agents = nil
	w.attachment = "private notes"
	const request = "Create a workflow called Release using saved workflows Brief and Status report"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if !w.localDashboardRequest(request) || w.menu != builderMenu || b.original != nil || b.history.Revision() != 2 || w.draft.text() != "" {
		t.Fatal("expected independent local workflow preview", w.menu, w.notice)
	}
	check := func(m mod.Manifest, ids ...string) {
		t.Helper()
		if m.Title != "Release" || len(m.Fields) != len(ids) || len(m.Commands) != 1 || m.Commands[0].Action != "render" {
			t.Fatal("expected named render-only workflow")
		}
		for i, id := range ids {
			if m.Fields[i].ID != id || m.Fields[i].Default != "" {
				t.Fatal("unexpected field order or default", id)
			}
		}
		raw, err := json.Marshal(m)
		if err != nil || strings.Contains(string(raw), "private") || b.preview.form.values()["owner"] != "" {
			t.Fatal("private context copied", err)
		}
		if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 2 || !saved.Current() || !daily.Current() {
			t.Fatal("unexpected write or registration", err)
		}
		if w.mods.forms[saved.ID].values()["owner"] != "private answer" || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil || w.parallel.busy() {
			t.Fatal("unexpected dispatch or private context change")
		}
	}
	combined := b.preview.entry.Manifest
	check(combined, "owner", "subject", "status", "notes")
	if combined.Template != "## "+first.Title+"\n\n"+first.Template+"\n\n## "+second.Title+"\n\n"+second.Template {
		t.Fatal("expected saved texts and headings in request order")
	}
	keyboard(w, tcell.KeyCtrlZ)
	check(b.preview.entry.Manifest, "owner")
	if b.preview.entry.Template != first.Template {
		t.Fatal("undo lost first saved workflow text")
	}
	keyboard(w, tcell.KeyCtrlY)
	check(b.preview.entry.Manifest, "owner", "subject", "status", "notes")
	if !reflect.DeepEqual(combined, b.preview.entry.Manifest) {
		t.Fatal("redo changed composition")
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != wizardMenu || w.mods.wizard.step != 5 {
		t.Fatal("expected save review", w.menu, w.notice)
	}
	review := w.mods.wizard.manifest()
	check(review, "owner", "subject", "status", "notes")
	if review.ID != "release" || review.Template != combined.Template {
		t.Fatal("review changed identity or content")
	}
}
