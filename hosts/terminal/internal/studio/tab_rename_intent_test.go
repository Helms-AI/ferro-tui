package studio

import "testing"

func TestRequestedTabRename(t *testing.T) {
	for _, tc := range []struct{ text, title, next string }{
		{"Rename tab Git dashboard to Git", "Git dashboard", "Git"},
		{"Rename this tab to CI", "", "CI"},
		{"Please rename tab \"Road to QA\" to \"CI and CD\".", "Road to QA", "CI and CD"},
		{" RENAME THIS TAB TO \"Path to Release\". ", "", "Path to Release"},
		{"Rename tab Révision to Go-to-market", "Révision", "Go-to-market"},
	} {
		if title, next, matched, err := requestedTabRename(tc.text); !matched || err != nil || title != tc.title || next != tc.next {
			t.Errorf("%q returned %q %q %v %v", tc.text, title, next, matched, err)
		}
	}
	for _, text := range []string{
		"Rename tab", "Rename this tab", "Rename tab to CI", "Rename this tab QA to CI", "Rename tab Git to",
		"Rename tab Git to QA to CI", "Rename this tab to QA to CI", "Rename tab Git to to CI", "Rename tab to to CI",
		"Rename this tab to Git and run tests", "Rename tab QA then run to CI", "Rename tab Git to \"QA\" and publish",
		"Rename tab \"\" to Git", "Rename this tab to \" \"", "Rename tab Git to \"Broken", "Rename this tab to A\nB",
	} {
		if title, next, matched, err := requestedTabRename(text); !matched || err == nil || title != "" || next != "" {
			t.Errorf("unsafe rename for %q", text)
		}
	}
	for _, text := range []string{"Move tab QA left", "Rename tabs", "How do I rename this tab to CI?", "Rename this dashboard to Git", "Rename it to Git"} {
		if title, next, matched, err := requestedTabRename(text); matched || err != nil || title != "" || next != "" {
			t.Errorf("claimed %q", text)
		}
	}
}
