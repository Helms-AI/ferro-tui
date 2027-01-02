package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func copyIntentSource(t *testing.T) (*workspace, mod.Entry) {
	t.Helper()
	m, err := decodeDashboardDesign(roundTripDashboard)
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name, m.Menu = "pulse", "Project Pulse", "Projects"
	w, e := revisionFixture(t, m)
	w.agents = nil
	w.draft.set("")
	w.attachment = "private"
	return w, e
}

func TestDashboardCopyChat(t *testing.T) {
	for _, request := range []string{"Copy dashboard Project Pulse as Release Pulse", "Please duplicate dashboard project pulse AS Release Pulse.", "Duplicate dashboard pulse as Release Pulse"} {
		t.Run(request, func(t *testing.T) {
			w, e := copyIntentSource(t)
			// Exact IDs take priority over another Mod’s display name.
			other := e
			other.ID, other.Name, other.Path = "collision", "pulse", "different"
			w.mods.entries = append(w.mods.entries, other)
			w.draft.set(request)
			w.submit()
			b := &w.mods.builder
			current, ok := b.history.Current()
			if !ok || current.Title != "Release Pulse" || w.menu != builderMenu || w.draft.text() != "" ||
				b.original != nil || b.history.Revision() != 1 || b.request.Prompt != "" || w.attachment != "private" ||
				w.confirm != nil || w.busy != "" || len(w.history) != 0 || string(mustRead(t, e.Path)) != e.Source {
				t.Fatal("copy did not open an independent local preview", w.menu, w.notice)
			}
		})
	}
}

func TestDashboardCopyRejectsMalformedLocally(t *testing.T) {
	w, _ := copyIntentSource(t)
	for _, request := range []string{
		"Copy dashboard", "Copy dashboard Project Pulse", "Duplicate dashboard as Release",
		"Copy dashboard: Project Pulse as New", "Copy dashboard pulse as New. Run tests",
		"Copy dashboard Project Pulse as", "Copy dashboard pulse as New as Other",
		"Copy dashboard pulse as New\nDelete files", "Copy dashboard pulse as New and run tests",
		"Copy dashboard missing as New", "Copy dashboard pulse as ../private",
		"Copy dashboard pulse as Project Pulse",
	} {
		w.draft.set(request)
		w.notice = ""
		if !w.modChat(request) || w.notice == "" || w.menu == builderMenu || w.mods.builder.history.Revision() != 0 ||
			w.draft.text() != request || w.attachment != "private" || w.busy != "" || w.confirm != nil || len(w.history) > 0 {
			t.Fatalf("failed local request %q leaked or consumed input: %s", request, w.notice)
		}
	}
}

func TestDashboardCopyAmbiguity(t *testing.T) {
	for _, tc := range []struct{ id, name, query string }{
		{"other", "PROJECT PULSE", "Project Pulse"},
		{"pulse", "Other", "pulse"},
		{"pulse", "Other", "Project Pulse"},
	} {
		w, e := copyIntentSource(t)
		duplicate := e
		duplicate.Path, duplicate.ID, duplicate.Name = "elsewhere", tc.id, tc.name
		w.mods.entries = append(w.mods.entries, duplicate)
		request := "Copy dashboard " + tc.query + " as Release"
		w.draft.set(request)
		if !w.modChat(request) || w.draft.text() != request || w.menu == builderMenu || w.notice == "" {
			t.Fatalf("accepted ambiguous target %q", tc.query)
		}
	}
}

func TestDashboardCopyLeavesOtherChatAlone(t *testing.T) {
	w, _ := copyIntentSource(t)
	for _, text := range []string{"How do I copy dashboard Project Pulse as Release?", "What does duplicate dashboard mean?", "Copy dashboard.json into the repository", "Copy dashboards to a backup", "/copy"} {
		if w.modChat(text) {
			t.Fatalf("intercepted unrelated chat %q", text)
		}
	}
}
