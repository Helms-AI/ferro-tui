package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardInstructionClassifier(t *testing.T) {
	var w workspace
	w.mods.entries = []mod.Entry{
		{Manifest: mod.Manifest{ID: "project-alpha", Name: "Alpha", Title: "Pulse", SchemaVersion: 2}},
		{Manifest: mod.Manifest{ID: "qa", Name: "Build and Test", SchemaVersion: 2}, Disabled: true},
	}
	w.notice = "unchanged"
	w.draft.set("private draft")
	for _, tc := range []struct{ text, name, instruction string }{
		{"Edit dashboard Alpha", "Alpha", ""},
		{"Edit dashboard Alpha: Make this dashboard more compact", "Alpha", "Make this dashboard more compact"},
		{" Please edit dashboard ALPHA. ", "ALPHA", ""},
		{"Edit dashboard project-alpha.", "project-alpha", ""},
		{"Please edit dashboard project-alpha : Add run.test.", "project-alpha", "Add run.test"},
		{"Edit dashboard Build and Test", "Build and Test", ""},
		{"Edit dashboard Unknown: Add headline: Hello", "Unknown", "Add headline: Hello"},
		{"Edit dashboard Missing:", "Missing", ""},
	} {
		name, instruction, matched := w.dashboardInstruction(tc.text)
		if !matched || name != tc.name || instruction != tc.instruction {
			t.Errorf("%q got %q %q matched=%v", tc.text, name, instruction, matched)
		}
	}
	for _, text := range []string{"Edit dashboard", "Edit dashboard Unknown", "Edit dashboard Pulse", "Edit dashboard Alpha in the app source", "Edit dashboard.tsx: add a button", "How do I edit dashboard Alpha?", "Edit dashboards", "/mod edit Alpha", "Edit my saved dashboard Alpha"} {
		if name, instruction, matched := w.dashboardInstruction(text); matched || name != "" || instruction != "" {
			t.Errorf("intercepted %q", text)
		}
	}
	if w.mods.index.first != nil || w.menu != "" || w.notice != "unchanged" || w.draft.text() != "private draft" || w.mods.builder.original != nil {
		t.Fatal("classification changed workspace state")
	}
}

func TestDashboardInstructionLiteralNames(t *testing.T) {
	var w workspace
	for _, name := range []string{"Quality", "Quality.", "Quality: Add Git operation", "Review: Beta"} {
		w.mods.entries = append(w.mods.entries, mod.Entry{Manifest: mod.Manifest{ID: modID(name), Name: name, SchemaVersion: 2}})
	}
	for _, tc := range []struct{ text, name, change string }{
		{"Quality.", "Quality.", ""},
		{"Quality: Add Git operation", "Quality: Add Git operation", ""},
		{"Quality: Add Git operation.", "Quality: Add Git operation", ""},
		{"Review: Beta: Add Git operation", "Review: Beta", "Add Git operation"},
		{"Quality.: Add run.test", "Quality.", "Add run.test"},
	} {
		name, change, ok := w.dashboardInstruction("Edit dashboard " + tc.text)
		if !ok || name != tc.name || change != tc.change {
			t.Errorf("%q routed to %q with %q", tc.text, name, change)
		}
	}
}
