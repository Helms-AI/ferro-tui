package studio

import (
	"strings"
	"testing"
)

func TestTableFilterDisplay(t *testing.T) {
	for _, cols := range []int{40, 100} {
		w := fixture(t)
		screen := composerScreen(t, cols, 14)
		w.menuAt(tableSearchMenu)
		w.mods.tables = &tableSearch{facetLabel: "Status · Queued"}
		w.query.set("API")
		w.paint(screen)
		text := screenText(screen)
		if hint := w.footer(cols); width(hint) > cols-2 || !strings.Contains(text, "Tab Filter") {
			t.Errorf("table search at %d has hint %q", cols, hint)
		}
		if !strings.Contains(text, "Status · Queued") || !strings.Contains(text, "Search API") {
			t.Errorf("missing filter or search at %d\n%s", cols, text)
		}
		w.mods.tables.facetLabel = ""
		w.paint(screen)
		if strings.Contains(screenText(screen), "Status · Queued") {
			t.Fatal("stale filter")
		}
	}
}

func TestTableFilterRowDisplay(t *testing.T) {
	for _, menu := range []string{tableColumnMenu, tableValueMenu} {
		w := fixture(t)
		screen := composerScreen(t, 40, 14)
		w.menuAt(menu)
		w.mods.tables = &tableSearch{}
		label, detail := strings.Repeat("行", 32)+"-123", strings.Repeat("x", 48)+"-987"
		w.mods.formChoices = []option{{label: label, detail: detail}}
		w.paint(screen)
		text := screenText(screen)
		if !strings.Contains(text, "-123") || !strings.Contains(text, "-987") {
			t.Errorf("missing distinguishing suffix at %s\n%s", menu, text)
		}
		if row := w.mods.formChoices[0]; row.label != label || row.detail != detail {
			t.Error("rendering mutated original rows")
		}
	}
}
