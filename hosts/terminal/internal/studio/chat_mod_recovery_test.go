package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func proposeGreeting(t *testing.T, m mod.Manifest) *workspace {
	t.Helper()
	w, _ := chatModFixture(t, m, nil, greetingCall)
	w.prompt("Greet Ada")
	w.answer(modFence(greetingCall))
	keyboard(w, tcell.KeyF6)
	if !w.reviewingMod() {
		t.Fatal("missing review", w.notice)
	}
	return w
}
func TestModReviewCorrectInvalidEdit(t *testing.T) {
	m := modWizard{name: "Greeting", menu: "Tools"}.manifest()
	m.Fields = append(m.Fields, mod.Field{ID: "topic", Label: "Subject", Kind: "text"})
	w := proposeGreeting(t, m)
	keyboard(w, tcell.KeyCtrlU)
	paste := strings.Repeat("é", 1025)
	w.pasting = true
	typeText(w, paste)
	w.pasting = false
	keyboard(w, tcell.KeyTab)
	typeText(w, "Another edit")
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil || !w.reviewingMod() {
		t.Fatal("recoverable field error discarded the proposal", w.notice)
	}
	if w.chat.action.index != 0 || w.chat.action.textField().text() != paste || w.chat.action.inputs["topic"].text() != "Another edit" {
		t.Fatal("focus or other edits lost")
	}
	screen := composerScreen(t, 40, 14)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "2048") {
		t.Fatal("missing byte limit", screenText(screen))
	}
	keyboard(w, tcell.KeyBackspace2)
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "Another edit") {
		t.Fatal("correction did not reach approval", w.notice)
	}
	typeText(w, "n")
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyF6)
	if !w.reviewingMod() || w.chat.action.inputs["topic"].text() != "Another edit" || w.mods.forms[m.ID].result != "" {
		t.Fatal("canceled approval lost draft or executed")
	}
}
func TestModReviewExpandedTemplateCanBeCorrected(t *testing.T) {
	m := modWizard{name: "Greeting", menu: "Tools"}.manifest()
	m.Template = strings.Repeat("{name}", 70)
	w := proposeGreeting(t, m)
	w.pasting = true
	typeText(w, strings.Repeat("x", 2000))
	w.pasting = false
	keyboard(w, tcell.KeyEnter)
	if !w.reviewingMod() || w.confirm != nil {
		t.Fatal("expanded template limit removed review", w.notice)
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "Ada")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil {
		t.Fatal("cannot correct after expansion failure", w.notice)
	}
}
func TestModReviewRepeatedProposalTracksSourceInputs(t *testing.T) {
	m := modWizard{name: "Greeting", menu: "Tools"}.manifest()
	w := proposeGreeting(t, m)
	typeText(w, " Lovelace")
	keyboard(w, tcell.KeyEscape)
	w.prompt("Repeat")
	w.answer(modFence(greetingCall))
	if w.confirm != nil || w.chat.action.textField().text() != "Ada Lovelace" {
		t.Fatal("lost valid edits on repeat")
	}
	w.mods.forms[m.ID].fields["name"].set("Changed")
	w.prompt("Ask afresh")
	w.answer(modFence(greetingCall))
	if w.confirm == nil || !strings.Contains(w.question, "Replace") {
		t.Fatal("stale request silently won over identical fresh proposal")
	}
	typeText(w, "y")
	keyboard(w, tcell.KeyF6)
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil {
		t.Fatal("could not approve replacement", w.notice)
	}
	typeText(w, "y")
	if !strings.Contains(w.mods.forms[m.ID].result, "Hello, Ada!") {
		t.Fatal("fresh action never ran", w.notice)
	}
}
func TestModReviewDeclinesChangedInputsDuringReply(t *testing.T) {
	m := modWizard{name: "Greeting", menu: "Tools"}.manifest()
	w, e := chatModFixture(t, m, nil, greetingCall)
	w.prompt("Greet Ada")
	w.mods.forms[e.ID].fields["name"].set("Changed while generating")
	w.answer(modFence(greetingCall))
	if w.proposal.kind != "" || w.confirm != nil || w.notice == "" {
		t.Fatal("form edited during provider turn was accepted")
	}
}

const projectCheckCall = `{"mod":"project-checks","command":"check","fields":{"filter":"shipping","failures":"true"}}`

func chatModCheckFixture(t *testing.T, script string) *workspace {
	t.Helper()
	w, _ := chatModFixture(t, modWizard{name: "Project Checks", menu: "Tools", kind: 1}.manifest(), nil, projectCheckCall)
	w.bin = t.TempDir()
	if err := os.WriteFile(filepath.Join(w.bin, "ferro"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	return w
}
func TestModReviewPreflightReservesOutput(t *testing.T) {
	w := chatModCheckFixture(t, "#!/bin/sh\nexit 0\n")
	f := w.mods.forms["project-checks"]
	f.fields["filter"].set("Earlier")
	for range 4 {
		keyboard(w, tcell.KeyCtrlB)
	}
	n, focus := len(w.layout.leaves()), w.focus
	w.prompt("Run checks")
	w.answer(modFence(projectCheckCall))
	keyboard(w, tcell.KeyF6)
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil {
		t.Fatal("asked for approval without room for Output")
	}
	if !w.reviewingMod() || f.fields["filter"].text() != "Earlier" || w.focus != focus || len(w.layout.leaves()) != n || w.busy != "" {
		t.Fatal("preflight changed state", w.notice)
	}
	screen := composerScreen(t, 40, 14)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "pane") {
		t.Fatal("missing recovery instructions", screenText(screen))
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyCtrlW)
	keyboard(w, tcell.KeyF6)
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || f.fields["filter"].text() != "Earlier" {
		t.Fatal("no fresh approval after freeing a pane", w.notice)
	}
	typeText(w, "y")
	finishChat(t, w, false)
	if f.fields["filter"].text() != "shipping" || w.proposal.kind != "" || len(w.runs.latest) != 1 {
		t.Fatal("fresh approval did not run once", w.notice)
	}
}
