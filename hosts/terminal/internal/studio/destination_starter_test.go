package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"testing"
)

func TestDestinationStarter(t *testing.T) {
	for _, key := range mod.DashboardCapabilities().Destinations {
		label, _ := mod.DestinationLabel(mod.DestinationID(key))
		request := "Build a dashboard with a link to " + label + "."
		w, _ := templatePreviewFixture(t)
		w.layout, w.focus = node{Pane: "chat"}, 0
		w.attachment = "private"
		w.draft.set(request)
		w.submit()
		b := &w.mods.builder
		m := b.preview.entry
		if w.menu != builderMenu || len(m.View) != 1 || m.View[0].Kind != "navigate" || m.View[0].Value != key || b.history.Revision() != 1 || w.draft.text() != "" || w.attachment != "private" || w.busy != "" || b.request.Prompt != "" || !w.localDashboardRequest(request) {
			t.Fatal("missing offline destination preview", key, w.notice)
		}
	}
}
func TestDestinationStarterGuards(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	request := "Build a dashboard with a link to Paused Mods."
	w.chat.queue = []followUp{{}}
	w.draft.set(request)
	if !w.modChat(request) || w.notice != "Finish pending requests first" || w.menu != "" || w.mods.builder.history.Revision() != 0 || w.draft.text() != request {
		t.Fatal("lost queued work")
	}
	w.chat.queue = nil
	w.modChat("Build a dashboard with a link to Paused Mods and a test button")
	if w.mods.builder.history.Revision() != 0 {
		t.Fatal("partial match")
	}
}

func TestLinkedModStarter(t *testing.T) {
	for _, kind := range []string{"dashboard", "workflow"} {
		w, _ := templatePreviewFixture(t)
		w.layout, w.focus = node{Pane: "chat"}, 0
		request := "Build a dashboard with a link to " + kind + " project-explorer."
		w.draft.set(request)
		w.attachment = "private"
		w.submit()
		b := &w.mods.builder
		m := b.preview.entry
		if w.menu != builderMenu || len(m.View) != 1 || m.View[0].Value != kind+":project-explorer" || w.busy != "" || b.request.Prompt != "" || !w.localDashboardRequest(request) || w.attachment != "private" {
			t.Fatal(kind, w.menu, w.notice)
		}
	}
}
