package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestBriefCacheEquivalence(t *testing.T) {
	m, err := mod.TextWorkflow("Release", []string{"Objective"})
	if err != nil {
		t.Fatal(err)
	}
	m.ReviewQuestion = "Which blockers remain?"
	var live draftPreview
	live.update(m)
	answer := "Initial target"
	live.textField().set(answer)
	const height = 13
	check := func(stage string, cols, scroll int, visible, absent string) {
		t.Helper()
		var fresh draftPreview
		fresh.update(m)
		fresh.textField().set(answer)
		draw := func(v *draftPreview, s tcell.SimulationScreen) {
			s.Clear()
			v.draw(painter{s, defaults().palette(), cols, height}, rect{0, 0, cols, height}, true)
			s.Show()
		}
		reference := composerScreen(t, cols, height)
		draw(&fresh, reference)
		if scroll > 0 {
			fresh.scroll = scroll
			draw(&fresh, reference)
		}
		expected, _, _ := reference.GetContents()
		screen := composerScreen(t, cols, height)
		for frame := range 3 {
			draw(&live, screen)
			actual, _, _ := screen.GetContents()
			text := screenText(screen)
			if live.scroll != fresh.scroll || !reflect.DeepEqual(actual, expected) {
				t.Fatalf("%s frame %d differs from fresh preview at scroll %d vs %d\n%s\nwant\n%s", stage, frame, live.scroll, fresh.scroll, text, screenText(reference))
			}
			if !strings.Contains(text, visible) || strings.Contains(text, absent) {
				t.Fatalf("%s stale or missing text\n%s", stage, text)
			}
		}
	}
	check("initial", 70, 0, "Initial target", "Updated")
	answer = "Updated " + strings.Repeat("verify **build** and check results ", 5) + "Final"
	live.textField().set(answer)
	check("changed answer", 70, 0, "Updated", "Initial target")
	check("narrow", 24, 0, "Updated", "Initial target")
	live.key(tcell.NewEventKey(tcell.KeyPgDn, 0, 0))
	if live.scroll == 0 {
		t.Fatal("fixture did not scroll")
	}
	check("scrolled", 24, live.scroll, "verify", "Agent question")
	check("wider", 70, live.scroll, "Final", "Initial target")
	m.ReviewQuestion = "Which checks failed?"
	live.update(m)
	check("new question", 70, 0, "Which checks failed?", "blockers")
	m, err = m.WithTitle("Launch")
	if err != nil {
		t.Fatal(err)
	}
	live.update(m)
	check("renamed", 70, 0, "Launch", "Release")
	m.ReviewQuestion = ""
	live.update(m)
	check("removed question", 70, 0, "Launch", "Agent question")
	answer = "Done"
	live.textField().set(answer)
	check("plain brief changed", 70, 0, "Done", "Updated")
}
