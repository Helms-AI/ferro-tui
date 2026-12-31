package studio

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

type testMessage struct {
	Type string `json:"type"`
	Text string `json:"text"`
}
type testEvent struct {
	Type string      `json:"type"`
	Item testMessage `json:"item"`
}

func TestMain(m *testing.M) {
	if os.Getenv("FERRO_TUI_TEST_CLI") == "1" && filepath.Base(os.Args[0]) == "codex" {
		if !strings.Contains(strings.Join(os.Args, " "), "--sandbox read-only") {
			os.Exit(2)
		}
		body := "```diff\n--- a/main.ferro\n+++ b/main.ferro\n@@ -1 +1 @@\n-old\n+new\n```"
		if e := json.NewEncoder(os.Stdout).Encode(testEvent{"item.completed", testMessage{"agent_message", body}}); e != nil {
			os.Exit(3)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func TestAgentToWorkspace(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if err = os.Symlink(exe, filepath.Join(bin, "codex")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("FERRO_TUI_TEST_CLI", "1")
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			w := fixture(t)
			w.prefs.Agent = "codex"
			w.prefs.Mode = mode
			path := filepath.Join(w.dir, "main.ferro")
			if err := os.WriteFile(path, []byte("old\n"), 0600); err != nil {
				t.Fatal(err)
			}
			typeText(w, "Fix the file")
			keyboard(w, tcell.KeyEnter)
			timer := time.NewTimer(10 * time.Second)
			defer timer.Stop()
			for w.busy != "" {
				select {
				case evt := <-w.updates:
					w.receive(evt)
				case <-timer.C:
					t.Fatal("timed out")
				}
			}
			if len(w.history) != 2 {
				t.Fatalf("missing answer %s", w.notice)
			}
			content := func() string {
				b, e := os.ReadFile(path)
				if e != nil {
					t.Fatal(e)
				}
				return string(b)
			}
			if mode != "Auto edit" && content() != "old\n" {
				t.Fatal("changed before approval")
			}
			if mode == "Review" {
				keyboard(w, tcell.KeyF6)
				keyboard(w, tcell.KeyEnter)
				if content() != "old\n" {
					t.Fatal("changed before confirmation")
				}
				typeText(w, "y")
			}
			if mode != "Read only" && content() != "new\n" {
				t.Fatalf("edit not applied: %s", w.notice)
			}
		})
	}
}
func TestLongCommandsHaveAReviewableEnd(t *testing.T) {
	w := fixture(t)
	w.ask(fmt.Sprintf("Approve %s FINAL?", strings.Repeat("test ", 150)), func() {})
	s := tcell.NewSimulationScreen("UTF-8")
	if e := s.Init(); e != nil {
		t.Fatal(e)
	}
	defer s.Fini()
	s.SetSize(40, 15)
	for i := 0; i < 12; i++ {
		keyboard(w, tcell.KeyPgDn)
		w.paint(s)
	}
	if !strings.Contains(screenText(s), "FINAL?") {
		t.Fatal("end of approval hidden")
	}
}
func TestSwitchViewDismissesField(t *testing.T) {
	w := fixture(t)
	w.field("Model", func(s string) {})
	keyboard(w, tcell.KeyF3)
	if w.input != nil {
		t.Fatal("stale modal handler")
	}
}
func TestDrawerIsDiscoverableWhenCollapsed(t *testing.T) {
	w := fixture(t)
	s := tcell.NewSimulationScreen("UTF-8")
	if e := s.Init(); e != nil {
		t.Fatal(e)
	}
	defer s.Fini()
	s.SetSize(54, 18)
	keyboard(w, tcell.KeyF3)
	w.paint(s)
	if !strings.Contains(screenText(s), "1 / 3") {
		t.Fatal("hidden panes are not indicated")
	}
}
