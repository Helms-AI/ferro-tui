package mod_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestSaveJSONLocation(t *testing.T) {
	c, _ := catalog(t)
	if err := c.Create(t.TempDir(), sample("greet")); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	const unicodePrefix = "{\r\n  \"title\": \"café 🛠\",\r\n  \"name\": "
	for _, tc := range []struct {
		name, source, hint string
		line, offset       int
	}{
		{"unicode syntax", unicodePrefix + "!}", "Check JSON", 3, len(unicodePrefix)},
		{"unfinished", unicodePrefix, "Missing value", 3, len(unicodePrefix)},
		{"empty", "", "Missing value", 1, 0},
		{"type", unicodePrefix + "42}", "Wrong type", 3, len(unicodePrefix) + 1},
		{"unknown", `{"private":1}`, "Unknown field", 1, len(`{"private":1}`)},
		{"duplicate", `{"name":"A","NAME":"B"}`, "Duplicate field", 1, len(`{"name":"A","NAME"`)},
		{"trailing", `{} {}`, "Extra content", 1, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := c.Save(e.Path, e.Digest, tc.source)
			var loc *mod.JSONLocationError
			if !errors.As(err, &loc) {
				t.Fatalf("missing location: %v", err)
			}
			if loc.Line != tc.line || loc.Offset != tc.offset || loc.Hint() != tc.hint {
				t.Fatalf("line %d byte %d hint %q", loc.Line, loc.Offset, loc.Hint())
			}
			exact := tc.name == "unicode syntax" || tc.name == "unfinished" || tc.name == "type"
			if loc.Exact() != exact {
				t.Fatalf("unexpected jump availability: %v", loc.Exact())
			}
			cause := errors.Unwrap(loc)
			if cause == nil || err.Error() != fmt.Sprintf("line %d · %s", tc.line, cause.Error()) {
				t.Fatalf("lost diagnostic or cause: %v", err)
			}
			switch tc.name {
			case "unicode syntax":
				var syntax *json.SyntaxError
				if !errors.As(err, &syntax) {
					t.Fatal("missing JSON syntax cause")
				}
			case "unfinished":
				if !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Fatal("missing unexpected EOF cause")
				}
			case "empty":
				if !errors.Is(err, io.EOF) {
					t.Fatal("missing EOF cause")
				}
			case "type":
				var wrongType *json.UnmarshalTypeError
				if !errors.As(err, &wrongType) {
					t.Fatal("missing JSON type cause")
				}
			case "unknown":
				if !strings.Contains(cause.Error(), "private") || strings.Contains(loc.Hint(), "private") {
					t.Fatal("raw field must stay in decoder error only")
				}
			}
			if !e.Current() {
				t.Fatal("failed save changed source")
			}
		})
	}
	var loc *mod.JSONLocationError
	if err := c.Save(e.Path, e.Digest, "{}"); err == nil || errors.As(err, &loc) {
		t.Fatal("schema validation did not stay distinct", err)
	}
}
