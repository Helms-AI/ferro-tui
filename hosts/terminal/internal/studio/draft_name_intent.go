package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	draftNameStart  = regexp.MustCompile(`(?i)^(?:please\s+)?(?:(?:re)?name\s+this\s+(?:workflow|form|dashboard|mod)(\s+to)?|(rename\s+it\s+to))(?:\s+|[:;,!?]|$)`)
	draftPart       = regexp.MustCompile(`(?i)^(?:field|button|section|metric|tab|component|command) +`)
	draftNameClause = regexp.MustCompile(`(?i)(?:^| )(?:and|then|also|or)(?: |$)`)
)

func requestedDraftName(text string) (name string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	match := draftNameStart.FindStringSubmatch(text)
	if match == nil {
		return "", false, nil
	}
	prefix := match[0]
	name = strings.TrimSpace(text[len(prefix):])
	// A field or component rename is a separate design instruction.
	if match[1] == "" && match[2] == "" && draftPart.MatchString(name) {
		return "", false, nil
	}
	if !strings.HasSuffix(prefix, " ") || clean(text) != text || len(name) > 64 || !repairModName.MatchString(name) || draftNameClause.MatchString(name) || modID(name) == "mod" {
		return "", true, errors.New("Try “Name this Mod Release gate”")
	}
	return name, true, nil
}
