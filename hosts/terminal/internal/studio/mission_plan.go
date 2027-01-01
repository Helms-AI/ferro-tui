package studio

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

var missionStart = regexp.MustCompile(`(?i)^(?:please,? +)?plan +(?:a +)?mission(?:\s+using\s+workflow\b| +with\b| *:|$)`)
var missionHeader = regexp.MustCompile(`(?i)^(?:please,? +)?plan +(?:a +)?mission(?: +with +(.+))?$`)

const workflowObjective = "Use the attached workflow brief as the mission objective."

const missionBrief = `Plan only. Do not execute tasks or edit files.
Return one Markdown checklist in dependency order. Use 3–12 unique, single-line tasks, each starting with "- [ ] " and a plain title of at most 80 bytes. Include verification and a clear stop condition. No nested lists or code fences.

Objective
`

// Reuse recipient parsing and the normal comparison editor. The objective
// is never reparsed as a named workflow, task or other context selector.
func parseMission(text string) (comparisonQuestion, bool, error) {
	text = strings.TrimSpace(text)
	if !missionStart.MatchString(text) {
		return comparisonQuestion{}, false, nil
	}
	hint := errors.New("Try “Plan a mission with Codex and Claude Code: Add offline search”")
	header, goal, ok := strings.Cut(text, ":")
	var q comparisonQuestion
	if marker := workflowQuestionMarker.FindStringIndex(header); marker != nil {
		source, valid := workflowSelector(header, marker[1])
		if !valid || ok && strings.TrimSpace(goal) == "" {
			return comparisonQuestion{}, true, errors.New("Try “Plan a mission using workflow Release plan”")
		}
		q.source = source
		header = header[:marker[0]]
		if !ok {
			goal = workflowObjective
			ok = true
		}
	}
	parts := missionHeader.FindStringSubmatch(strings.TrimSpace(header))
	goal = strings.TrimSpace(goal)
	if !ok || parts == nil || goal == "" || clean(header) != header {
		return comparisonQuestion{}, true, hint
	}
	if utf8.RuneCountInString(goal)+len(missionBrief) > inputLimit {
		return comparisonQuestion{}, true, errors.New("Shorten the mission objective to fit the planning prompt")
	}
	if parts[1] != "" {
		names, _, matched, err := parseAgentQuestion("Ask " + parts[1] + ": plan")
		if !matched || err != nil {
			return comparisonQuestion{}, true, hint
		}
		q.names = names
	}
	q.question = missionBrief + goal
	return q, true, nil
}
