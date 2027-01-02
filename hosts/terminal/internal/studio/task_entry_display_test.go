package studio

import (
	"strings"
	"testing"
)

func TestTaskEntryDisplay(t *testing.T) {
	for _, cols := range []int{40, 100} {
		w := fixture(t)
		screen := composerScreen(t, cols, 14)
		w.menuAt(taskListMenu)
		w.paint(screen)
		if hint := w.footer(cols); width(hint) > cols-2 || !strings.Contains(screenText(screen), "Tab New task") {
			t.Errorf("task list at %d has hint %q", cols, hint)
		}
		w.field("New project task", func(string) { t.Fatal("paint dispatched input") })
		w.query.set("Review API")
		w.paint(screen)
		text := screenText(screen)
		if hint := w.footer(cols); width(hint) > cols-2 || !strings.Contains(text, "Enter Preview") || strings.Contains(text, "Enter Save") || !strings.Contains(text, "Title Review API") {
			t.Errorf("new task at %d has hint %q and screen\n%s", cols, hint, text)
		}
		w.menuAt("New project task")
		if strings.Contains(w.footer(cols), "Enter Preview") {
			t.Error("preview offered without input")
		}
	}
}
