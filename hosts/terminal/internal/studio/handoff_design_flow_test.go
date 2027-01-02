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

func TestHandoffDesignFlow(t *testing.T) {
	const request = "Create a handoff from open tasks on Desk using workflow Release gate"
	for _, mode := range []string{"preview", "changed", "missing", "disabled", "duplicate"} {
		t.Run(mode, func(t *testing.T) {
			gate, err := mod.StatusReportTemplate()
			if err != nil {
				t.Fatal(err)
			}
			gate.ID, gate.Name, gate.Title = "gate", "Release gate", "Release gate"
			gate.Fields[0].Default = "private default"
			gate.Fields[1].Default = "Blocked"
			gate.Template = "Verify {subject} with {status} and {notes}"
			gate.ReviewQuestion = "What would block release?"
			if mode == "missing" {
				gate.Name, gate.Title = "Other", "Other"
			}
			w, saved := withMod(t, gate, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			board, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{{Title: "Verify API", Status: "In progress"}, {Title: "private archive", Status: "Done"}, {Title: "Check logs", Status: "To do"}})
			if err != nil {
				t.Fatal(err)
			}
			board.ID, board.Name = "desk", "Desk"
			if err := w.modCatalog().Create(t.TempDir(), board); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil || len(entries) != 2 {
				t.Fatal("missing fixtures", err)
			}
			for i := range entries {
				if mode == "disabled" && entries[i].ID == gate.ID {
					entries[i].Disabled = true
				}
			}
			if mode == "duplicate" {
				other := saved
				other.ID, other.Path = "other", "other"
				entries = append(entries, other)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			expected := saved.Source
			if mode == "changed" {
				expected += " "
				if err := os.WriteFile(saved.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			}
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.agents = nil
			w.prefs.Agent = "offline"
			w.prefs.ModDirectory = t.TempDir()
			if mode == "preview" {
				w.mods.forms[gate.ID].fields["notes"].set("private answer")
			}
			w.attachment = "private attachment"
			w.draft.set(request)
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if !w.localDashboardRequest(request) || w.confirm != nil || w.busy != "" || w.parallel.busy() || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.attachment != "private attachment" {
				t.Fatal("unexpected dispatch or lost context", w.notice)
			}
			if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != len(entries) || string(mustRead(t, saved.Path)) != expected || !w.modNamed(board.ID).Current() {
				t.Fatal("unexpected write", err)
			}
			if mode != "preview" {
				if w.menu != "" || b.history.Revision() != 0 || w.draft.text() != request || w.notice == "" || strings.Contains(w.notice, "private") {
					t.Fatal("expected local rejection preserving request", w.menu, w.notice)
				}
				return
			}
			if w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 || w.draft.text() != "" {
				t.Fatal("expected independent custom handoff", w.menu, w.notice)
			}
			m := b.preview.entry.Manifest
			if m.ID == gate.ID || m.ReviewQuestion != gate.ReviewQuestion || len(m.Fields) != 3 || len(m.Commands) != 1 || m.Commands[0].Action != "render" {
				t.Fatal("expected independent render-only gate with review question")
			}
			for i, f := range gate.Fields {
				f.Default = ""
				if !reflect.DeepEqual(f, m.Fields[i]) {
					t.Fatal("changed choice or copied default", f.ID)
				}
			}
			if !strings.Contains(m.Template, gate.Template) || !strings.Contains(m.Template, "Verify API · In progress") || !strings.Contains(m.Template, "Check logs · To do") {
				t.Fatal("missing gate or open tasks")
			}
			raw, err := json.Marshal(m)
			if err != nil || strings.Contains(string(raw), "private") || b.preview.form.values()["notes"] != "" || w.mods.forms[gate.ID].values()["notes"] != "private answer" {
				t.Fatal("leaked or lost private data", err)
			}
		})
	}
}
