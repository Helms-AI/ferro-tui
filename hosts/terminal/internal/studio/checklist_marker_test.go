package studio

import (
	"bytes"
	"testing"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

func TestChecklistMarker(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{"- [ ] Review API", "☐ "}, {"* [x] **Verify**", "✓ "}, {"1. [X] 日本語\r\n\r\n2. Next", "✓ "},
		{"- [ ] [Review](https://example.org)\n  - [x] Nested", "☐ "},
		{"- [x] Done\n  continuation", "✓ "},
		{"- [x](https://example.org) more", ""}, {"- [x] reference\n\n[x]: https://example.org", ""},
		{"- \\[x] escaped", ""}, {"- &#91;x] entity", ""}, {"- `[x] code`", ""}, {"- [x]no space", ""}, {"- [x]\tTab", ""},
		{"- ### [x] heading", ""}, {"- > [x] quote", ""}, {"- ~~~\n  [x] code\n  ~~~", ""},
		{"- Intro\n\n  [x] later", ""}, {"- [-] partial", ""}, {"-", ""},
	} {
		t.Run(tc.body, func(t *testing.T) {
			source := []byte(tc.body)
			root := replyParser.Parse(text.NewReader(source))
			list := root.FirstChild()
			if list == nil || list.Kind() != ast.KindList {
				t.Fatal("missing list fixture")
			}
			item := list.FirstChild()
			for range 2 {
				got, ok := checklistMarker(item, source)
				if got != tc.want || ok != (tc.want != "") {
					t.Fatalf("got %q %t expected %q", got, ok, tc.want)
				}
			}
			if !bytes.Equal(source, []byte(tc.body)) {
				t.Fatal("source changed")
			}
			if got, ok := checklistMarker(list, source); ok || got != "" {
				t.Fatal("non-item accepted")
			}
		})
	}
}
