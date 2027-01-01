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

func TestPackReadyFlow(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private attachment"
	path := filepath.Join(w.dir, "team.json")
	const source = `[
 {"title":"Quality","view":[{"kind":"button","action":"test"}]},
 {"title":"Monitor","view":[{"kind":"metric","binding":"run.build"}]},
 {"title":"Activity","view":[{"kind":"navigate","value":"agents.status"}]}]`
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
		t.Fatal("missing file templates", w.notice)
	}
	typeText(w, "Monitor")
	if rows := w.options(); len(rows) != 1 || rows[0].label != pack[1].Title {
		t.Fatal("expected only the second template")
	}
	keyboard(w, tcell.KeyTab)
	if w.menu != "Template details" {
		t.Fatal("missing template details", w.menu, w.notice)
	}
	screen := composerScreen(t, 110, 32)
	w.paint(screen)
	text := screenText(screen)
	for _, cue := range []string{"Monitor", "Combine as tabs", "Ctrl+T"} {
		if !strings.Contains(text, cue) {
			t.Errorf("missing %q on compatible pack details", cue)
		}
	}
	b := &w.mods.builder
	if b.history.Revision() != 0 || strings.Contains(text, "private") {
		t.Fatal("details opened a draft or disclosed private content")
	}
	changed := strings.Replace(source, "test", "check", 1)
	if err := os.WriteFile(path, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	var tabs []mod.Component
	for _, i := range []int{1, 0, 2} {
		tabs = append(tabs, mod.Component{Kind: "group", Label: pack[i].Title, Children: pack[i].View})
	}
	expected, err := mod.Dashboard(pack[1].Title, []mod.Component{{Kind: "tabs", Children: tabs}})
	if err != nil {
		t.Fatal(err)
	}
	check := func(revision uint64, want mod.Manifest) {
		t.Helper()
		got, ok := b.history.Current()
		if !ok || w.menu != builderMenu || b.history.Revision() != revision || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(b.preview.entry.Manifest, want) || b.instruction.text() != "" {
			t.Fatalf("expected original pack snapshot at revision %d, got %d, %s", revision, b.history.Revision(), w.notice)
		}
		if w.draft.text() != "private draft" || w.attachment != "private attachment" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
			t.Fatal("insertion dispatched work or changed Chat")
		}
		if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 || string(mustRead(t, path)) != changed {
			t.Fatal("unexpected registration or file changes", err)
		}
	}
	keyboard(w, tcell.KeyCtrlT)
	check(2, expected)
	keyboard(w, tcell.KeyCtrlZ)
	check(3, pack[1])
	keyboard(w, tcell.KeyCtrlY)
	check(4, expected)
}
