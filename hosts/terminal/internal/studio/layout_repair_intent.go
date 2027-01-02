package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	layoutRepairStart = regexp.MustCompile(`(?i)^(?:please\s+)?repair\s+(?:saved\s+)?layout(?:\s+|[:;,!?]|$)`)
	layoutRepairEdit  = regexp.MustCompile(`(?i)^replace +mod +(\S+) +with +(?:mod +)?(\S+)$`)
	errRepairLayout   = errors.New("Use exact IDs · try “Repair layout Agent room: Replace Mod old-id with new-id”")
)

func parseLayoutRepair(text string) (name, from, to string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := layoutRepairStart.FindString(text)
	if prefix == "" {
		return "", "", "", false, nil
	}
	name, edit, ok := strings.Cut(text[len(prefix):], ":")
	name = strings.TrimSpace(name)
	if !ok || !strings.HasSuffix(prefix, " ") || clean(text) != text || !validLayoutName(name) || layoutSaveClause.MatchString(name) {
		return "", "", "", true, errRepairLayout
	}
	ids := layoutRepairEdit.FindStringSubmatch(strings.TrimSpace(edit))
	if ids == nil || !modRef.MatchString(ids[1]) || !modRef.MatchString(ids[2]) {
		return "", "", "", true, errRepairLayout
	}
	return name, ids[1], ids[2], true, nil
}
