package mod_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardCustomization(t *testing.T) {
	const text = `{"kind":"text","value":"Ready","tone":"muted"}`
	tab := func(key, child string) string {
		return `{"kind":"tabs","children":[{"kind":"group","label":"Summary","tone":"accent","shortcut":"` + key + `","children":[` + child + `]}]}`
	}
	const heading = `{"kind":"group","label":"Health","tone":"default","children":[` + text + `]}`
	for name, tc := range map[string]struct {
		body  string
		valid bool
	}{
		"nested":                   {tab("a", tab("z", heading)), true},
		"uppercase":                {tab("A", text), false},
		"multibyte":                {tab("é", text), false},
		"number":                   {tab("9", text), false},
		"chord":                    {tab("ab", text), false},
		"duplicate nested":         {tab("a", tab("a", text)), false},
		"duplicate sibling strips": {tab("a", text) + "," + tab("a", text), false},
		"root shortcut":            {`{"kind":"group","label":"Test","shortcut":"a","children":[` + text + `]}`, false},
		"button shortcut":          {`{"kind":"button","action":"test","shortcut":"t"}`, false},
		"button tone":              {`{"kind":"button","action":"test","tone":"muted"}`, false},
		"missing heading":          {`{"kind":"group","tone":"accent","children":[` + text + `]}`, false},
		"unknown tone":             {`{"kind":"text","value":"Ready","tone":"green"}`, false},
	} {
		t.Run(name, func(t *testing.T) {
			var view []mod.Component
			if err := json.Unmarshal([]byte("["+tc.body+"]"), &view); err != nil {
				t.Fatal(err)
			}
			m, err := mod.Dashboard("Summary", view)
			if !tc.valid {
				if err == nil {
					t.Fatal("invalid dashboard customization accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(m.View)
			if err != nil {
				t.Fatal(err)
			}
			for _, attribute := range []string{`"shortcut":"a"`, `"shortcut":"z"`, `"tone":"accent"`, `"tone":"muted"`, `"tone":"default"`} {
				if !strings.Contains(string(encoded), attribute) {
					t.Errorf("lost %s", attribute)
				}
			}
			if len(m.Commands) != 1 || m.Commands[0].Action != "render" {
				t.Fatal("customization created a command")
			}
		})
	}
}
