package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func citedWorkspace(t *testing.T) *workspace {
	t.Helper()
	w := requestFixture(t, "codex")
	if err := os.Mkdir(filepath.Join(w.dir, "lib"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(w.dir, "lib", "cart.ferro"), []byte("header\nlet total = calc()\nlast\n"), 0600); err != nil {
		t.Fatal(err)
	}
	w.refresh()
	w.history = []turn{{who: "You", body: "lib/cart.ferro:1"}, {who: "Codex", body: "See `lib/cart.ferro:2:5` and [here](./lib/cart.ferro#L3). Then lib/cart.ferro:2:5."}, {who: "Codex", body: "lib/cart.ferro:1", incomplete: true}}
	return w
}

func TestCitationsFromCompletedAnswers(t *testing.T) {
	w := citedWorkspace(t)
	typeText(w, "/open")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Cited locations" || len(w.options()) != 2 {
		t.Fatal("locations not collected", w.menu, w.notice, len(w.options()))
	}
	keyboard(w, tcell.KeyEnter)
	s := composerScreen(t, 92, 25)
	w.paint(s)
	if w.menu != "Cited source" || !strings.Contains(screenText(s), "lib/cart.ferro:2:5") || !strings.Contains(screenText(s), "let total = calc()") {
		t.Fatal("missing source preview", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.active().Pane != "chat" || w.menu != "" || w.busy != "" {
		t.Fatal("did not return to chat")
	}
	typeText(w, "/open lib/cart.ferro:3")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	if w.active().Pane != "source" || w.active().local().line != 3 {
		t.Fatal("source location not focused", w.notice)
	}
}

func TestCitationsRespectProjectAndSnapshot(t *testing.T) {
	w := citedWorkspace(t)
	w.history = []turn{{who: "Codex", body: "../lib/cart.ferro:1 /lib/cart.ferro:1 https://server/lib/cart.ferro:2 .private/lib/cart.ferro:2 lib/cart.ferro:0"}}
	typeText(w, "/open")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "" || w.busy != "" || !strings.Contains(w.notice, "No cited") {
		t.Fatal("unsafe reference resolved", w.menu, w.notice)
	}
	w.history = []turn{{who: "Codex", body: "lib/cart.ferro:2"}}
	w.draft.set("/open")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Cited locations" {
		t.Fatal("missing picker")
	}
	path := filepath.Join(w.dir, "lib", "cart.ferro")
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path+".old", path); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu == "Cited source" || w.active().Pane == "source" || w.notice == "" {
		t.Fatal("followed replacement link")
	}
}

func TestClickCitedSourcePreservesDraft(t *testing.T) {
	w := citedWorkspace(t)
	w.draft.set("work in progress")
	s := composerScreen(t, 130, 28)
	w.paint(s)
	for y := 0; y < 28; y++ {
		var row strings.Builder
		for x := 0; x < 130; x++ {
			r, _, _, _ := s.GetContent(x, y)
			row.WriteRune(r)
		}
		if i := strings.Index(row.String(), "lib/cart.ferro:2:5"); i >= 0 {
			w.mouse(s, tcell.NewEventMouse(i+3, y, tcell.Button1, tcell.ModNone))
			break
		}
	}
	if w.menu != "Cited source" {
		t.Fatal("no clickable citation", w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.draft.text() != "work in progress" || w.active().Pane != "chat" {
		t.Fatal("navigation lost draft")
	}
}

func TestCitationsFromSideMarkdownAndChangedSource(t *testing.T) {
	w := citedWorkspace(t)
	w.openAgent(w.provider())
	id := w.active().Agent
	side := w.parallel.session(id)
	side.history = []turn{{who: "Codex", body: "**lib/cart.ferro:2** and lib/cart.ferro:3: see here"}}
	typeText(w, "/open")
	keyboard(w, tcell.KeyEnter)
	if w.menu != citationMenu || len(w.options()) != 2 || w.options()[0].label != "lib/cart.ferro:2" {
		t.Fatal("agent markup was not recognized", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	s := composerScreen(t, 70, 25)
	w.paint(s)
	if strings.Contains(screenText(s), "Pinned · lib") || !strings.Contains(screenText(s), "Cited source") {
		t.Fatal("unlabeled preview")
	}
	if err := os.WriteFile(filepath.Join(w.dir, "lib", "cart.ferro"), []byte("header\nreplaced\nlast\n"), 0600); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != citationView || !strings.Contains(w.notice, "changed") {
		t.Fatal("source replaced during preview", w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	typeText(w, "/open lib/cart.ferro:2:5")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "" || w.parallel.busy() || !strings.Contains(w.notice, "No cited") {
		t.Fatal("read the main chat in a side pane", w.notice)
	}
}

func TestClickCitedSourceOnlyAfterCompletion(t *testing.T) {
	w := citedWorkspace(t)
	w.history = nil
	state := w.active().local()
	s := composerScreen(t, 90, 25)
	p := painter{s: s, w: 90, h: 25}
	p.transcript(rect{0, 0, 70, 12}, state, nil, []turn{{who: "Codex", body: "lib/cart.ferro:1"}}, nil)
	if len(state.citations) > 0 {
		t.Fatal("streaming text linked before completion")
	}
}

func TestCitationsExcludeHiddenOperations(t *testing.T) {
	w := citedWorkspace(t)
	w.history = []turn{{who: "Codex", body: "See lib/cart.ferro:2\n\n\x60\x60\x60ferro-mod\n{\"description\": \"lib/cart.ferro:3\"}\n\x60\x60\x60"}}
	typeText(w, "/open")
	keyboard(w, tcell.KeyEnter)
	if w.menu != citationMenu || len(w.options()) != 1 || w.options()[0].label != "lib/cart.ferro:2" {
		t.Fatal("invisible locations listed", len(w.options()))
	}
}
