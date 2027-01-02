package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	layoutAgentStart     = regexp.MustCompile(`(?i)^replace\s+agent\b`)
	layoutAgentEdit      = regexp.MustCompile(`(?i)^replace +agent +(.+?) +with +(?:agent +)?(.+)$`)
	errRepairLayoutAgent = errors.New("Try “Repair layout Agent room: Replace agent Claude Code with Codex”")
)

func parseLayoutAgentRepair(text string) (name, from, to string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := layoutRepairStart.FindString(text)
	if prefix == "" {
		return "", "", "", false, nil
	}
	name, edit, _ := strings.Cut(text[len(strings.TrimSuffix(prefix, ":")):], ":")
	edit = strings.TrimSpace(edit)
	// The Mod repair route handles the remaining layout repair requests.
	if !layoutAgentStart.MatchString(edit) {
		return "", "", "", false, nil
	}
	name = strings.TrimSpace(name)
	agents := layoutAgentEdit.FindStringSubmatch(edit)
	if agents == nil || !strings.HasSuffix(prefix, " ") || clean(text) != text || !validLayoutName(name) || layoutSaveClause.MatchString(name) {
		return "", "", "", true, errRepairLayoutAgent
	}
	from, to = questionAgentID(agents[1]), questionAgentID(agents[2])
	if from == "" || to == "" {
		return "", "", "", true, errRepairLayoutAgent
	}
	return name, from, to, true, nil
}
