package studio

import (
	"reflect"
	"strings"
	"testing"
)

func TestDecodeLayoutDocument(t *testing.T) {
	n := node{Pane: "panel", Title: "Review", Items: []item{{Label: "Check", Action: "check"}, {Label: "Test", Action: "test"}, {Label: "Build", Action: "build"}, {Label: "Branch", Binding: "git.branch"}, {Label: "Note", Value: "Review 世界"}}}
	for _, other := range []node{{Pane: "mod", Mod: "release-kit"}, {Pane: "agent", Agent: "claude"}, {Pane: "tools"}, {Pane: "chat"}, {Pane: "review"}, {Pane: "status"}} {
		prior := n
		n = node{Split: "row", Ratio: 65, A: &prior, B: &other}
	}
	b, err := encodeLayoutDocument("Release Review", n)
	if err != nil {
		t.Fatal(err)
	}
	b = append(b, strings.Repeat(" ", layoutDocumentMaxBytes-len(b))...)
	got, err := decodeLayoutDocument(b)
	if err != nil || !reflect.DeepEqual(got, layoutDocument{Version: 1, Name: "Release Review", Layout: n}) {
		t.Fatal("valid maximum depth and size did not round-trip", err)
	}
	if _, err := decodeLayoutDocument(append(b, ' ')); err == nil {
		t.Fatal("oversized input accepted")
	}
}

func TestDecodeLayoutDocumentRejects(t *testing.T) {
	const valid = `{"layout_version":1,"name":"Team","layout":{"pane":"chat"}}`
	wrap := func(inner string) string { return strings.Replace(valid, `{"pane":"chat"}`, inner, 1) }
	panel := func(row string) string { return wrap(`{"pane":"panel","title":"Team","items":[` + row + `]}`) }
	for name, raw := range map[string]string{
		"version":           strings.Replace(valid, ":1", ":2", 1),
		"missing version":   strings.Replace(valid, `"layout_version":1,`, "", 1),
		"name":              strings.Replace(valid, "Team", "../private", 1),
		"duplicate":         strings.Replace(valid, `"name"`, `"name":"private","name"`, 1),
		"case":              strings.Replace(valid, `"name"`, `"Name"`, 1),
		"escaped duplicate": wrap(`{"pane":"status","p\u0061ne":"chat"}`),
		"alias":             wrap(`{"pane":"chat","Pane":"status"}`),
		"unknown":           wrap(`{"pane":"chat","private":true}`),
		"trailing":          valid + " {}",
		"malformed":         valid[:len(valid)-1],
		"too deep":          wrap(strings.Repeat("[", 1300) + strings.Repeat("]", 1300)),
		"null":              wrap(`{"pane":"chat","a":null}`),
		"bad split":         wrap(`{"split":"row","ratio":70,"a":{"pane":"chat"}}`),
		"agent path":        wrap(`{"pane":"agent","agent":"private/path"}`),
		"mod path":          wrap(`{"pane":"mod","mod":"private/path"}`),
		"bad bytes":         panel(`{"label":"` + "\xff" + `"}`),
		"duplicate action":  panel(`{"label":"Test","action":"private","action":"test"}`),
		"row case":          panel(`{"Label":"Test"}`),
		"unknown row":       panel(`{"label":"Test","private":"value"}`),
		"private":           panel(`{"label":"Test","action":"private.command"}`),
		"unsupported":       panel(`{"label":"Test","action":"capture"}`),
		"ambiguous":         panel(`{"label":"Test","action":"test","value":"private"}`),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := decodeLayoutDocument([]byte(raw))
			if err == nil || !reflect.DeepEqual(got, layoutDocument{}) || strings.Contains(err.Error(), "private") {
				t.Fatal("expected rejection with no partial document or user data", err)
			}
		})
	}
}
