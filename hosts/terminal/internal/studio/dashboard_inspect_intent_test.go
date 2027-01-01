package studio

import (
	"os"
	"testing"
)

func TestDashboardInspectChat(t *testing.T) {
	for _, text := range []string{"Explain dashboard Project Pulse", "Inspect dashboard pulse", "Please inspect dashboard PROJECT PULSE."} {
		t.Run(text, func(t *testing.T) {
			w, e := copyIntentSource(t)
			w.draft.set(text)
			w.submit()
			if w.menu != dashboardInspector || w.draft.text() != "" || w.attachment != "private" || len(w.history) != 0 || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 || string(mustRead(t, e.Path)) != e.Source {
				t.Fatal("expected a local, read-only inspector", w.menu, w.notice)
			}
		})
	}
}

func TestDashboardInspectFailuresStayLocal(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	for _, text := range []string{"Explain dashboard", "Inspect dashboard Missing", "Explain dashboard Quality and run tests", "Inspect dashboard\nQuality", "Inspect dashboard Quality"} {
		if text == "Inspect dashboard Quality" {
			if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
				t.Fatal(err)
			}
		}
		w.notice = ""
		w.draft.set(text)
		if !w.modChat(text) || w.notice == "" || w.menu != "" || w.draft.text() != text || len(w.history) != 0 || w.busy != "" || w.confirm != nil {
			t.Fatalf("failed inspection %q should stay local and editable: %s", text, w.notice)
		}
	}
}

func TestDashboardInspectLeavesOtherChatAlone(t *testing.T) {
	w, _ := copyIntentSource(t)
	for _, text := range []string{"How do I inspect dashboard Pulse?", "Explain dashboards", "Inspect dashboard.json", "/inspect dashboard Pulse", "/explain dashboard Pulse"} {
		if w.modChat(text) {
			t.Fatalf("intercepted %q", text)
		}
	}
	for _, text := range []string{"What can dashboard Mods do?", dashboardCommand} {
		if !w.modChat(text) || w.menu != dashboardGuide {
			t.Fatalf("lost guide for %q", text)
		}
		w.menuAt("")
	}
}
