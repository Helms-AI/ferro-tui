package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestBuilderChoiceAndToggle(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.modChat("Create a greeting form")
	b := &w.mods.builder
	keyboard(w, tcell.KeyTab)
	for _, text := range []string{"Add a toggle called Reviewed", "Add a choice field called Priority with Low, Medium, High"} {
		typeText(w, text)
		keyboard(w, tcell.KeyEnter)
		if b.instruction.text() != "" || b.request.Prompt != "" {
			t.Fatal("local edit not handled", w.notice)
		}
	}
	if b.history.Revision() != 3 || len(b.preview.entry.Fields) != 3 {
		t.Fatal("missing fields")
	}
	keyboard(w, tcell.KeyTab)
	for _, k := range []tcell.Key{tcell.KeyDown, tcell.KeyRight, tcell.KeyDown, tcell.KeyRight, tcell.KeyCtrlZ, tcell.KeyCtrlZ, tcell.KeyCtrlY, tcell.KeyCtrlY} {
		keyboard(w, k)
	}
	v := b.preview.form.values()
	if v["reviewed"] != "true" || v["priority"] != "Medium" {
		t.Fatal("lost local selections", v)
	}
	keyboard(w, tcell.KeyCtrlS)
	keyboard(w, tcell.KeyEnter)
	finishRevisionScan(t, w)
	e := w.modNamed("greeting")
	if e == nil || len(e.Fields) != 3 || e.Fields[1].Initial() != "false" || e.Fields[2].Initial() != "Low" || e.ChatEnabled {
		t.Fatal("preview answers became defaults", w.notice)
	}
}

func TestInvalidChoiceStaysLocal(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	scriptedChat(t, w, "unexpected", false)
	w.modChat("Create a greeting form")
	keyboard(w, tcell.KeyTab)
	b := &w.mods.builder
	for _, s := range []string{"Add a choice field called Impact with High", "Add a toggle called Your name"} {
		b.instruction.set(s)
		keyboard(w, tcell.KeyEnter)
		if b.stage != builderChat || b.request.Prompt != "" || b.history.Revision() != 1 || b.instruction.text() != s || w.notice == "" {
			t.Fatal("invalid edit changed history or entered provider review", w.notice)
		}
	}
}

func TestChoiceRedoKeepsLocalAnswer(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.modChat("Create a greeting form")
	b := &w.mods.builder
	report, _ := starterFormDraft("Status report")
	if err := b.history.Push(report); err != nil {
		t.Fatal(err)
	}
	b.recordRevision(report)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyRight)
	keyboard(w, tcell.KeyCtrlZ)
	keyboard(w, tcell.KeyCtrlY)
	if got := b.preview.form.values()["status"]; got != "Ready" {
		t.Fatal("lost status after redo", got)
	}
}
