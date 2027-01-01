package studio

import (
	"errors"
	"regexp"
	"strings"
)

var layoutExportStart = regexp.MustCompile(`(?i)^(?:please\s+)?export\s+layout(?:\s+|[:;,!?]|$)`)

func parseLayoutExport(text string) (name, path string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := layoutExportStart.FindString(text)
	if prefix == "" {
		return "", "", false, nil
	}
	hint := errors.New("Try “Export layout Morning Review to team.json”")
	args := strings.TrimSpace(text[len(prefix):])
	if !strings.HasSuffix(prefix, " ") || clean(text) != text || layoutSaveClause.MatchString(args) || strings.ContainsAny(args, "?;!,&|") {
		return "", "", true, hint
	}
	name = args
	// A single delimiter keeps both the layout name and destination unambiguous.
	if split := templateTo.FindStringIndex(args); split != nil {
		name = strings.TrimSpace(args[:split[0]])
		path = strings.TrimSpace(args[split[1]:])
		if path == "" || len(path) > 4096 || strings.HasSuffix(path, "/") || templateTo.MatchString(path) {
			return "", "", true, hint
		}
	}
	if !validLayoutName(name) {
		return "", "", true, hint
	}
	return name, path, true, nil
}
