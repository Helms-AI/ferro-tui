package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestPackSelectionRequest(t *testing.T) {
	for _, text := range []string{"Please export a dashboard pack.", "EXPORT A DASHBOARD PACK"} {
		got, ok := parseTemplateRequest(text)
		if !ok || got != (templateRequestSpec{Pack: true}) {
			t.Fatalf("not a picker request %q: %+v", text, got)
		}
	}
}

func TestPackSelectionGuard(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	const request = "Export a dashboard pack"
	w.draft.set(request)
	w.submit()
	if w.menu != "Choose pack dashboards" {
		t.Fatal(w.menu, w.notice)
	}
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "Enter Path") {
		t.Fatal(screenText(s))
	}
	w.draft.set("new private draft")
	keyboard(w, tcell.KeyEnter)
	if w.input != nil || w.confirm != nil || w.draft.text() != "new private draft" || !strings.Contains(w.notice, "Draft changed") {
		t.Fatal("stale draft", w.notice)
	}
}
