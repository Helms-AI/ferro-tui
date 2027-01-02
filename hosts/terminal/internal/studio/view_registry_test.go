package studio

import (
	"encoding/json"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestViewRegistryRetainsBindings(t *testing.T) {
	old, raw := spec, compiled
	defer func() { spec, compiled = old, raw }()
	m := spec
	m.Views = []string{"Tools", "Chat"}
	var err error
	compiled, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	spec = contract()
	tabs := headerTabs(80)
	if len(tabs) != 3 || tabs[0].key != tcell.KeyF2 || tabs[0].name != "Chat" || tabs[1].key != tcell.KeyF4 || tabs[1].name != "Tools" || tabs[2].key != tcell.KeyF5 {
		t.Fatal(tabs)
	}
	w := workspace{prefs: defaults(), layout: preset("Chat"), name: "Chat"}
	w.key(tcell.NewEventKey(tcell.KeyF3, 0, 0))
	if w.name != "Chat" {
		t.Fatal("unavailable shortcut changed layout")
	}
	w.key(tcell.NewEventKey(tcell.KeyF4, 0, 0))
	if w.name != "Tools" {
		t.Fatal(w.name)
	}
	w.show("source")
	if w.active().Pane != "source" || w.name != "" {
		t.Fatal("missing view must fall back to pane")
	}
}

func TestViewRegistryRejectsAmbiguousCatalogs(t *testing.T) {
	for _, names := range [][]string{nil, {"Tools"}, {"Chat", "Chat"}, {"Chat", "Unknown"}} {
		if validViews(names) {
			t.Fatalf("accepted %v", names)
		}
	}
	a := preset("Chat")
	a.A.Pane = "files"
	if preset("Chat").A.Pane != "chat" {
		t.Fatal("preset retained edits")
	}
}
