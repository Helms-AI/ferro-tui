package studio

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResponsiveTiles(t *testing.T) {
	for _, name := range []string{"Chat", "Project", "Tools"} {
		l := preset(name)
		if l.validate(0) != nil {
			t.Fatal(name)
		}
		wide := l.tiles(rect{0, 0, 154, 36}, 0)
		if len(wide) < 2 {
			t.Fatal("expected docked layout", name)
		}
		if s := l.tiles(rect{0, 0, 48, 12}, 1); len(s) != 1 || s[0].index != 1 {
			t.Fatal("focus lost on collapse", s)
		}
		for _, a := range wide {
			for _, b := range wide {
				if a.index != b.index && a.x < b.x+b.w && a.x+a.w > b.x && a.y < b.y+b.h && a.y+a.h > b.y {
					t.Fatal("panes overlap")
				}
			}
		}
	}
}
func TestLayoutEditor(t *testing.T) {
	l := node{Pane: "chat"}
	l.divide("row", "files")
	l.B.divide("column", "tools")
	if len(l.leaves()) != 3 {
		t.Fatal("split")
	}
	l.adjust(2, 5)
	if l.B.Ratio != 55 {
		t.Fatal("resize nearest divider")
	}
	l.close(1)
	if len(l.leaves()) != 2 || l.B.Pane != "tools" {
		t.Fatal("remove")
	}
}
func TestGeneratedLayout(t *testing.T) {
	for _, s := range []string{`{"pane":"panel","title":"Run","items":[{"label":"go","action":"private.x"}]}`, `{"pane":"bash"}`, `{"pane":"chat","command":"rm"}`, `{"split":"row","ratio":0}`, `{"pane":"chat"}{}`} {
		if _, e := decodeLayout(s); e == nil {
			t.Fatal(s)
		}
	}
	n, e := decodeLayout(`{"pane":"panel","title":"Quality","items":[{"label":"Check","action":"check"}]}`)
	if e != nil || n.Pane != "panel" {
		t.Fatal(n, e)
	}
}
func TestSavePreferences(t *testing.T) {
	dir := t.TempDir()
	p := defaults()
	p.Start = "Project"
	p.Agent = "codex"
	p.Layouts["mine"] = preset("Tools")
	if e := p.save(dir); e != nil {
		t.Fatal(e)
	}
	info, _ := os.Stat(filepath.Join(dir, "settings.json"))
	if info.Mode().Perm() != 0600 {
		t.Fatal("private settings")
	}
	q, e := loadSettings(dir)
	if e != nil || q.Start != "Project" || q.Agent != "codex" || q.Layouts["mine"].Pane != p.Layouts["mine"].Pane {
		t.Fatal(q, e)
	}
	b, _ := json.Marshal(q)
	if strings.Contains(string(b), "prompt") {
		t.Fatal("never save transcripts")
	}
}
