package studio

import "testing"

func TestModHealthRequestOffline(t *testing.T) {
	for _, text := range []string{"Build a Mod health dashboard", "Show Mod health", "Please show Mod health."} {
		t.Run(text, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.attachment = "private context"
			w.draft.set(text)
			w.submit()
			b := &w.mods.builder
			if w.menu != builderMenu || b.preview.entry.Title != "Mod health" || !b.focus || b.history.Revision() != 1 || b.replies != nil || b.request.Prompt != "" || w.draft.text() != "" || w.attachment != "private context" || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || len(w.mods.entries) != 0 {
				t.Fatal("expected only an offline Mod health preview", w.menu, w.notice)
			}
		})
	}
}

func TestModHealthRequestBoundaries(t *testing.T) {
	for _, text := range []string{"Which Mods are paused?", "Show Mod health in my website", "Show Mod health and run tests", "Build a Mod health dashboard then publish it", "How do I show Mod health?"} {
		if modHealthRequest.MatchString(text) {
			t.Errorf("intercepted %q", text)
		}
	}
}
