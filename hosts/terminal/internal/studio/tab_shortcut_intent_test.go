package studio

import "testing"

func TestRequestedTabShortcut(t *testing.T) {
	for _, tc := range []struct{ text, title, key string }{
		{"Set shortcut g for tab Git dashboard", "Git dashboard", "g"},
		{"Set shortcut g for this tab", "", "g"},
		{"Clear shortcut for this tab", "", ""},
		{"Please clear shortcut for tab \"QA and CI\".", "QA and CI", ""},
		{" SET SHORTCUT z FOR TAB Révision. ", "Révision", "z"},
	} {
		if title, key, matched, err := requestedTabShortcut(tc.text); !matched || err != nil || title != tc.title || key != tc.key {
			t.Errorf("%q returned %q %q %v %v", tc.text, title, key, matched, err)
		}
	}
	for _, text := range []string{
		"Set shortcut", "Clear shortcut", "Set shortcut g for tab", "Set shortcut for this tab", "Clear shortcut g for this tab",
		"Set shortcut A for this tab", "Set shortcut 1 for this tab", "Set shortcut gg for this tab", "Set shortcut é for this tab",
		"Set shortcut g for this tab and test", "Clear shortcut for tab QA then run", "Clear shortcut for tab \"QA\" and publish",
		"Clear shortcut for this tab Details", "Set shortcut g for tab \"\"", "Set shortcut g for tab A\nB",
	} {
		if title, key, matched, err := requestedTabShortcut(text); !matched || err == nil || title != "" || key != "" {
			t.Errorf("unsafe shortcut for %q", text)
		}
	}
	for _, text := range []string{"Move tab QA left", "Set shortcuts", "How do I set shortcut g for this tab?", "Add a link to Paused Mods"} {
		if title, key, matched, err := requestedTabShortcut(text); matched || err != nil || title != "" || key != "" {
			t.Errorf("claimed %q", text)
		}
	}
}
