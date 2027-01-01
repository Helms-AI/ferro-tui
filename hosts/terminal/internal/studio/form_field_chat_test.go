package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestAddTextFieldInBuilder(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.modChat("Build me a status report form")
	b := &w.mods.builder
	w.key(tcell.NewEventKey(tcell.KeyRune, 'X', tcell.ModNone))
	keyboard(w, tcell.KeyTab)
	b.instruction.set("Add a text field called Owner")
	keyboard(w, tcell.KeyEnter)
	m, _ := b.history.Current()
	if len(m.Fields) != 4 || m.Fields[3].Label != "Owner" || b.stage != builderChat || b.request.Prompt != "" || b.instruction.text() != "" || b.preview.textField().text() != "X" {
		t.Fatal("edit failed or input lost", w.notice)
	}
	for _, key := range []tcell.Key{tcell.KeyCtrlZ, tcell.KeyCtrlY} {
		keyboard(w, key)
		if (len(b.preview.entry.Fields) == 4) != (key == tcell.KeyCtrlY) || b.preview.textField().text() != "X" {
			t.Fatal("history lost form input")
		}
	}
	scriptedChat(t, w, "unexpected", false)
	b.instruction.set("Add a text field called Owner")
	keyboard(w, tcell.KeyEnter)
	if b.stage != builderChat || b.request.Prompt != "" || b.history.Revision() != 4 || b.instruction.text() == "" || w.notice == "" {
		t.Fatal("duplicate sent or changed draft", w.notice)
	}
}
func TestStarterFormShowsLocalEditExample(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.modChat("Create a greeting form")
	s := composerScreen(t, 130, 32)
	w.paint(s)
	if !strings.Contains(screenText(s), "Add a text field") {
		t.Fatal("no local form edit example")
	}
}

func TestRedoRestoresTemporaryAnswerOnlyOnSameBranch(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.modChat("Create a greeting form")
	b := &w.mods.builder
	add := func() {
		b.instruction.set("Add a text field called Owner")
		if !w.localBuilderAction() {
			t.Fatal(w.notice)
		}
	}
	add()
	keyboard(w, tcell.KeyDown)
	w.key(tcell.NewEventKey(tcell.KeyRune, 'A', tcell.ModNone))
	keyboard(w, tcell.KeyCtrlZ)
	w.key(tcell.NewEventKey(tcell.KeyRune, 'B', tcell.ModNone))
	keyboard(w, tcell.KeyCtrlY)
	values := b.preview.form.values()
	if values["owner"] != "A" || values["name"] != "B" {
		t.Fatal("lost temporary answers", values)
	}
	keyboard(w, tcell.KeyCtrlZ)
	add()
	if b.preview.form.values()["owner"] != "" {
		t.Fatal("old answer crossed a new edit")
	}
}
