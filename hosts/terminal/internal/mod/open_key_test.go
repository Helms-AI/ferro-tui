package mod

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDeclarativeOpenKey(t *testing.T) {
	dashboard, err := Dashboard("Desk", []Component{{Kind: "metric", Binding: "run.test"}})
	if err != nil {
		t.Fatal(err)
	}
	form := Manifest{SchemaVersion: 1, ID: "preview", Name: "Preview", Menu: "Mods", Fields: []Field{{ID: "who", Kind: "text", Label: "Who"}}, Template: "Hello {who}", Commands: []Command{{ID: "show", Label: "Show", Action: "render"}}}
	for _, manifest := range []Manifest{form, dashboard} {
		raw, err := json.Marshal(manifest)
		if err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"1", "9", "0", "a", "Alt+2", "23", "１", "-1"} {
			source := `{"open_key":"` + key + `",` + string(raw[1:])
			m, err := parseManifest(source)
			if key != "1" && key != "9" {
				if err == nil {
					t.Errorf("accepted %q", key)
				}
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			round, err := json.Marshal(m)
			if err != nil || !strings.Contains(string(round), `"open_key":"`+key+`"`) {
				t.Fatal("key did not round trip")
			}
			var draft Draft
			if draft.Push(m) == nil {
				t.Fatal("draft claimed a local key")
			}
		}
	}
}

func TestOpenKeyCannotClaimActionForm(t *testing.T) {
	m := Manifest{SchemaVersion: 1, ID: "check", Name: "Check", Menu: "Mods", Commands: []Command{{ID: "check", Label: "Check", Action: "check"}}}
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	m.OpenKey = "2"
	if Validate(m) == nil {
		t.Fatal("action form claimed a shortcut")
	}
}
