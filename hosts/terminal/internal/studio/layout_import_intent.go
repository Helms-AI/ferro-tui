package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	layoutImportStart = regexp.MustCompile(`(?i)^(?:please\s+)?import\s+layout(?:\s+|[:;,!?]|$)`)
	layoutImportAs    = regexp.MustCompile(`(?i)(?:^| )as(?: |$)`)
)

func parseLayoutImport(text string) (path, name string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := layoutImportStart.FindString(text)
	if prefix == "" {
		return "", "", false, nil
	}
	hint := errors.New("Try “Import layout team.json as Morning Review”")
	if clean(text) != text || strings.ContainsAny(text, "?;!,&|") || strings.HasSuffix(prefix, ":") {
		return "", "", true, hint
	}
	path = strings.TrimSpace(text[len(prefix):])
	if path == "" {
		return "", "", true, nil
	}
	if word, rest, _ := strings.Cut(path, " "); strings.EqualFold(word, "from") {
		path = strings.TrimSpace(rest)
	}
	if split := layoutImportAs.FindStringIndex(path); split != nil {
		name = strings.TrimSpace(path[split[1]:])
		path = strings.TrimSpace(path[:split[0]])
		if !validLayoutName(name) || layoutSaveClause.MatchString(name) {
			return "", "", true, hint
		}
	}
	if path == "" || len(path) > 4096 || strings.HasSuffix(path, "/") || templateFrom.MatchString(path) || layoutSaveClause.MatchString(path) {
		return "", "", true, hint
	}
	return path, name, true, nil
}
