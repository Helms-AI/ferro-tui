package studio

import (
	"os"
	"testing"
)

func TestRestoreIntentKeepsFailedRequestsLocal(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	w.attachment = "unsent attachment"
	for _, text := range []string{
		"Restore dashboard", "Preview previous dashboard", "Restore dashboard: Quality", "Preview previous dashboard\nQuality",
		"Restore dashboard Missing", "Please preview previous dashboard Missing.", "Restore dashboard Quality and run tests",
		"Restore dashboard quality", "Preview previous dashboard Quality",
	} {
		w.notice = ""
		w.draft.set(text)
		if !w.modChat(text) || w.notice == "" || w.menu != "" || w.draft.text() != text || w.attachment != "unsent attachment" || len(w.history) != 0 || w.busy != "" || w.confirm != nil || w.mods.builder.history.Revision() != 0 || string(mustRead(t, e.Path)) != e.Source {
			t.Errorf("failed request %q should stay local and editable: %s", text, w.notice)
		}
	}
}

func TestRestoreIntentStaleSource(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	external := e.Source + " "
	if err := os.WriteFile(e.Path, []byte(external), 0600); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"Restore dashboard quality", "Please preview previous dashboard QUALITY."} {
		w.notice = ""
		w.draft.set(text)
		w.submit()
		if w.notice != revisionChanged || w.menu != "" || w.draft.text() != text || string(mustRead(t, e.Path)) != external || w.confirm != nil || len(w.history) != 0 {
			t.Fatalf("stale request %q reached the wrong route: %s", text, w.notice)
		}
	}
}

func TestRestoreIntentLeavesOtherChatAlone(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	for _, text := range []string{"How do I restore dashboard Quality?", "Restore dashboards", "Restore dashboard.json", "Preview previous changes", "Restore previous commit", "/restore dashboard Quality"} {
		if w.modChat(text) {
			t.Fatalf("intercepted %q", text)
		}
	}
}
