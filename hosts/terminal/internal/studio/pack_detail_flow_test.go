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

func TestPackDetailFlow(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.attachment = "private attachment"
	const pack = `{"pack_version":1,"dashboard_schema":2,"templates":[
 {"title":"Overview","view":[{"kind":"text","value":"Welcome"}]},
 {"title":"Release alpha","view":[{"kind":"text","value":"Alpha"}]},
 {"title":"Release beta","view":[{"kind":"tabs","children":[
 {"kind":"group","label":"Summary","children":[
 {"kind":"text","value":"private static content"},
 {"kind":"button","action":"test"},
 {"kind":"navigate","value":"themes.preview"},
 {"kind":"navigate","value":"layouts.saved"},
 {"kind":"navigate","value":"agents.menu"},
 {"kind":"navigate","value":"project.files"},
 {"kind":"navigate","value":"runs.menu"},
 {"kind":"navigate","value":"tasks.local"},
 {"kind":"navigate","value":"agents.status"},
 {"kind":"navigate","value":"workflows.saved"}]},
 {"kind":"group","label":"Links","children":[{"kind":"navigate","value":"dashboard:release-gate"}]}]}]}]}`
	path := filepath.Join(t.TempDir(), "pack.json")
	if err := os.WriteFile(path, []byte(pack), 0600); err != nil {
		t.Fatal(err)
	}
	templates, err := mod.LoadDashboardTemplates(path)
	if err != nil {
		t.Fatal(err)
	}
	want, err := mod.Dashboard(templates[2].Title, templates[2].View)
	if err != nil {
		t.Fatal(err)
	}
	w.openTemplatePack(templates)
	typeText(w, "Release")
	keyboard(w, tcell.KeyDown)
	selected := func() {
		t.Helper()
		if rows := w.options(); w.menu != "File templates" || w.query.text() != "Release" || len(rows) != 2 || w.choice != 1 || rows[1].label != "Release beta" {
			t.Fatal("lost filtered selection", w.menu, w.query.text(), w.choice)
		}
	}
	selected()
	keyboard(w, tcell.KeyTab)
	if w.menu != "Template details" {
		t.Fatal("expected selected template details", w.menu, w.notice)
	}
	s := composerScreen(t, 100, 36)
	draw := func() string {
		t.Helper()
		w.paint(s)
		text := screenText(s)
		if strings.Contains(strings.ToLower(text), "private") {
			t.Fatal("details exposed private text")
		}
		return text
	}
	text := draw()
	for _, cue := range []string{"Release beta", "Approval required · Run tests", "release-gate · Missing"} {
		if !strings.Contains(text, cue) {
			t.Fatalf("missing %q in details\n%s", cue, text)
		}
	}
	s.SetSize(60, 14)
	before := draw()
	keyboard(w, tcell.KeyPgDn)
	if after := draw(); before == after || w.menu != "Template details" {
		t.Fatal("expected scrollable details")
	}
	if err := os.WriteFile(path, []byte("[]"), 0600); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyEscape)
	selected()
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || !b.fromPack || !reflect.DeepEqual(b.preview.entry.Manifest, want) {
		t.Fatal("expected original loaded snapshot", w.menu, w.notice)
	}
	if w.draft.text() != "private draft" || w.attachment != "private attachment" || w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
		t.Fatal("unexpected dispatch or private context change")
	}
	if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 {
		t.Fatal("unexpected Mod write or registration", err)
	}
}
