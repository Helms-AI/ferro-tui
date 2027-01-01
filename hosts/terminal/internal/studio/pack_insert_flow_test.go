package studio

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestPackInsertFlow(t *testing.T) {
	for _, mode := range []string{"section", "tab"} {
		t.Run(mode, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.attachment = "private attachment"
			path := filepath.Join(w.dir, "team.json")
			const source = `[{"title":"Monitor","view":[{"kind":"metric","binding":"run.test"}]},{"title":"Quality Checks","view":[{"kind":"button","action":"build"}]}]`
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			pack, err := mod.LoadDashboardTemplates(path)
			if err != nil {
				t.Fatal(err)
			}
			w.chooseTemplateFile()
			typeText(w, "team.json")
			keyboard(w, tcell.KeyEnter)
			if w.menu != templatePackMenu {
				t.Fatal("missing file templates", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.menu != builderMenu || !reflect.DeepEqual(b.preview.entry.Manifest, pack[0]) {
				t.Fatal("missing initial pack preview", w.menu, w.notice)
			}
			// A file edit after opening must not change the available design.
			changed := strings.Replace(source, "build", "check", 1)
			if err := os.WriteFile(path, []byte(changed), 0600); err != nil {
				t.Fatal(err)
			}
			if b.focus {
				keyboard(w, tcell.KeyTab)
			}
			typeText(w, "Add pack template")
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Insert pack template" || b.history.Revision() != 1 {
				t.Fatal("expected pack insertion picker", w.menu, w.notice)
			}
			typeText(w, "quality")
			if rows := w.options(); len(rows) != 1 || !strings.Contains(rows[0].label, pack[1].Title) {
				t.Fatal("missing filtered pack template", w.menu, w.notice)
			}
			section := mod.Component{Kind: "group", Label: pack[1].Title, Children: pack[1].View}
			view := []mod.Component{pack[0].View[0], section}
			if mode == "tab" {
				original := mod.Component{Kind: "group", Label: pack[0].Title, Children: pack[0].View}
				view = []mod.Component{{Kind: "tabs", Children: []mod.Component{original, section}}}
				keyboard(w, tcell.KeyTab)
			} else {
				keyboard(w, tcell.KeyEnter)
			}
			expected, err := mod.Dashboard(pack[0].Title, view)
			if err != nil {
				t.Fatal(err)
			}
			check := func(revision uint64, want mod.Manifest) {
				t.Helper()
				got, ok := b.history.Current()
				if !ok || w.menu != builderMenu || b.history.Revision() != revision || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(b.preview.entry.Manifest, want) || b.instruction.text() != "" {
					t.Fatalf("expected pack snapshot at revision %d, got %s %s", revision, w.menu, w.notice)
				}
				if w.draft.text() != "private draft" || w.attachment != "private attachment" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
					t.Fatal("insertion dispatched work or consumed Chat")
				}
			}
			check(2, expected)
			keyboard(w, tcell.KeyCtrlZ)
			check(3, pack[0])
			keyboard(w, tcell.KeyCtrlY)
			check(4, expected)
			files, err := os.ReadDir(w.prefs.ModDirectory)
			if err != nil || len(files) != 0 || len(w.mods.entries) != 0 || string(mustRead(t, path)) != changed {
				t.Fatal("insertion saved or replaced the pack", err)
			}
		})
	}
}
