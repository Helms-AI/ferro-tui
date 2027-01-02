package studio

import (
	"strings"
	"testing"
)

func TestParseReplyTable(t *testing.T) {
	for text, want := range map[string]string{
		"Turn this table into a searchable Mod called Services":                        "Services",
		"Make the last table searchable":                                               "Chat table",
		"Turn this table into a searchable Mod":                                        "Chat table",
		"  Please TURN the last table into a searchable Mod named \"CI and QA: v2\". ": "CI and QA: v2",
		"Make this table searchable called Équipe QA":                                  "Équipe QA",
	} {
		if title, matched, err := parseReplyTable(text); !matched || err != nil || title != want {
			t.Errorf("%q returned %q %v %v", text, title, matched, err)
		}
	}
}
func TestParseReplyTableCorrection(t *testing.T) {
	for _, text := range []string{
		"Turn this table into a searchable Mod called", "Make the last table searchable named",
		"Turn this table into a searchable Mod called \"Private", "Make this table searchable called \" \"",
		"Make this table searchable and publish", "Turn this table into a searchable Mod called Private then run",
		"Make this table searchable called \"Private\" and send", "Turn this table into a searchable Mod named Private\nrun",
		"Make the last table searchable called " + strings.Repeat("x", 81),
	} {
		if title, matched, err := parseReplyTable(text); !matched || err == nil || title != "" || strings.Contains(err.Error(), "Private") {
			t.Errorf("unsafe correction for %q", text)
		}
	}
}
func TestParseReplyTableLeavesChatAlone(t *testing.T) {
	for _, text := range []string{
		"Turn this table into a chart", "Turn this table into a searchable index", "Make the last table smaller",
		"How do I make this table searchable?", "Build a searchable table Services", "Make a table searchable",
		"Ask agents: Make the last table searchable", "Search tables on Delivery", "Make this table searchableItems",
	} {
		if title, matched, err := parseReplyTable(text); matched || err != nil || title != "" {
			t.Errorf("claimed %q", text)
		}
	}
}
