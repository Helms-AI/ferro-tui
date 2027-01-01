package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestHandoffPickerFlow(t *testing.T) {
	for _, mode := range []string{"preview", "changed workflow", "changed board"} {
		t.Run(mode, func(t *testing.T) {
			board, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{
				{Title: "Draft migration", Status: "To do"},
				{Title: "Review archive", Status: "Done"},
				{Title: "Review API", Status: "In progress"},
				{Title: "Review UI", Status: "To do"},
			})
			if err != nil {
				t.Fatal(err)
			}
			board.ID, board.Name = "desk", "Desk"
			w, saved := withMod(t, board, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			gate, err := mod.TextWorkflow("Release gate", []string{"Verification", "Decision"})
			if err != nil {
				t.Fatal(err)
			}
			gate.ID, gate.Name = "gate", "Release gate"
			gate.Fields[0].Default = "private default"
			gate.ReviewQuestion = "What would block release?"
			if err := w.modCatalog().Create(t.TempDir(), gate); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil || len(entries) != 2 {
				t.Fatal("missing fixtures", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			workflow := w.modNamed(gate.ID)
			if workflow == nil {
				t.Fatal("missing workflow")
			}
			w.prefs.ModDirectory = t.TempDir()
			w.prefs.Agent = "offline"
			w.agents = nil
			keyboard(w, tcell.KeyF2)
			const request = "Show open tasks on Desk"
			w.draft.set(request)
			w.attachment = "private attachment"
			keyboard(w, tcell.KeyEnter)
			typeText(w, "migration")
			keyboard(w, tcell.KeyCtrlT)
			keyboard(w, tcell.KeyCtrlU)
			typeText(w, "Review")
			keyboard(w, tcell.KeyDown)
			keyboard(w, tcell.KeyCtrlT)
			filtered := func() {
				t.Helper()
				if rows := w.options(); w.menu != taskListMenu || w.query.text() != "Review" || w.choice != 1 || len(rows) != 2 || rows[1].label != "Review UI" || w.mods.taskTarget.marks.Count() != 2 || w.draft.text() != request {
					t.Fatal("expected filtered list with two marks and Review UI selected", w.menu, w.query.text(), w.choice)
				}
			}
			pick := func() {
				t.Helper()
				keyboard(w, tcell.KeyCtrlO)
				if w.menu != "Handoff workflow" || w.query.text() != "" {
					t.Fatal("expected searchable handoff workflow picker", w.menu, w.notice)
				}
				typeText(w, "missing")
				if len(w.options()) != 0 {
					t.Fatal("unexpected search result")
				}
				keyboard(w, tcell.KeyCtrlU)
				typeText(w, "release")
				if hint := w.footer(40); !strings.Contains(hint, "Enter Preview") {
					t.Fatal("wrong selection hint", hint)
				}
				if rows := w.options(); len(rows) != 1 || rows[0].label != gate.Name {
					t.Fatal("missing release gate", w.menu, w.notice)
				}
			}
			filtered()
			pick()
			keyboard(w, tcell.KeyEscape)
			filtered()
			pick()
			boardSource, gateSource := saved.Source, workflow.Source
			if mode == "changed board" {
				boardSource += " "
				if err := os.WriteFile(saved.Path, []byte(boardSource), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "changed workflow" {
				gateSource += " "
				if err := os.WriteFile(workflow.Path, []byte(gateSource), 0600); err != nil {
					t.Fatal(err)
				}
			}
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || string(mustRead(t, saved.Path)) != boardSource || string(mustRead(t, workflow.Path)) != gateSource || len(w.mods.entries) != 2 {
				t.Fatal("unexpected write", err)
			}
			if w.attachment != "private attachment" || w.confirm != nil || w.busy != "" || w.parallel.busy() || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
				t.Fatal("unexpected dispatch or attachment loss", w.notice)
			}
			if mode != "preview" {
				if w.menu == builderMenu || b.history.Revision() != 0 || w.notice == "" || w.draft.text() != request {
					t.Fatal("expected stale rejection preserving draft", w.menu, w.notice)
				}
				return
			}
			m := b.preview.entry.Manifest
			if w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 || len(m.Fields) != 2 || m.Fields[0].Label != "Verification" || m.Fields[0].Default != "" || m.Fields[1].Label != "Decision" || m.ReviewQuestion != gate.ReviewQuestion || !strings.HasSuffix(m.Template, strings.Replace(gate.Template, "## Release gate", "## Task handoff", 1)) {
				t.Fatal("missing independent custom handoff", w.menu, w.notice)
			}
			_, rest, ok := strings.Cut(m.Template, "Draft migration · To do")
			if !ok || !strings.Contains(rest, "Review UI · To do") || strings.Contains(m.Template, "Review API") || strings.Contains(m.Template, "Review archive") || strings.Contains(m.Template, "private") {
				t.Fatal("expected only marked rows in saved order")
			}
		})
	}
}
