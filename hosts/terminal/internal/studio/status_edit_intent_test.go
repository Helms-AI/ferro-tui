package studio

import (
	"strings"
	"testing"
)

func TestParseStatusEdit(t *testing.T) {
	for _, text := range []string{
		"Edit my Status form", "Customize the Status pane form", "Edit the current Status form",
		"Edit Status form", "Customize Status form", "Edit Status pane form", "Customize my current Status pane form",
		"  Please edit the STATUS form.  ", "Please customize current Status form.",
	} {
		if matched, err := parseStatusEdit(text); !matched || err != nil {
			t.Errorf("missed %q: %v", text, err)
		}
	}
}

func TestStatusEditCorrections(t *testing.T) {
	for _, text := range []string{
		"Edit my Status form and publish private", "Customize the Status pane form: private",
		"Edit Status form; private", "Edit the current Status form then send private",
		"Edit my Status form. Delete private", "Edit my Status form\nprivate", "Edit my\nStatus form",
		"Customize Status form or run private", "Edit my Status form called private", "Edit my Status form?",
	} {
		if matched, err := parseStatusEdit(text); !matched || err == nil || !strings.Contains(err.Error(), "Status") || strings.Contains(strings.ToLower(err.Error()), "private") {
			t.Errorf("missing safe correction for %q: %t, %v", text, matched, err)
		}
	}
}

func TestStatusEditOtherRoutes(t *testing.T) {
	for _, text := range []string{
		"How can I edit my Status form?", "Customize the status formatter", "Edit status.go", "Edit the Status form in src/status.tsx",
		"Edit Status form.jsx", "Edit the status form validation in the app", "Edit my saved form Status report",
		"Edit dashboard Status", "Use form Greeting in Status", "Show Status pane choices",
		"Restore built-in Status", "Replace the Status pane with a greeting form", "Customize the Status pane",
		"Edit my Status report form", "Edit the current Status dashboard", "/mod edit status",
	} {
		if matched, err := parseStatusEdit(text); matched || err != nil {
			t.Errorf("intercepted %q: %v", text, err)
		}
	}
}
