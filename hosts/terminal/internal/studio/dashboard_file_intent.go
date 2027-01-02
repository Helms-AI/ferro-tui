package studio

import (
	"regexp"
	"strings"
)

type templateRequestSpec struct {
	Source, Path, Problem string
	Pack                  bool
}

var (
	openTemplatesStart   = regexp.MustCompile(`(?i)^(?:please\s+)?open\s+dashboard\s+templates(?:\s+|:|$)`)
	choosePackSources    = regexp.MustCompile(`(?i)^(?:please +)?export +a +dashboard +pack$`)
	missingPackSource    = regexp.MustCompile(`(?i)^(?:please\s+)?export\s+a\s+dashboard\s+pack\s+to(?:\s+|:|$)`)
	exportPackStart      = regexp.MustCompile(`(?i)^(?:please\s+)?export\s+a\s+dashboard\s+pack\s+for(?:\s+|:|$)`)
	exportDashboardStart = regexp.MustCompile(`(?i)^(?:please\s+)?export\s+dashboard(?:\s+|:|$)`)
	templateFrom         = regexp.MustCompile(`(?i)(?:^| )from(?: |$)`)
	templateTo           = regexp.MustCompile(`(?i)(?:^| )to(?: |$)`)
)

// Parse only the local file request. Leave path expansion and validation to
// the editable field, and never guess between multiple possible delimiters.
func parseTemplateRequest(text string) (templateRequestSpec, bool) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	const packHint = "Try “Export a dashboard pack for Pulse to team.json”"
	if choosePackSources.MatchString(text) {
		return templateRequestSpec{Pack: true}, true
	}
	if missingPackSource.MatchString(text) {
		return templateRequestSpec{Pack: true, Problem: packHint}, true
	}
	prefix := openTemplatesStart.FindString(text)
	open := prefix != ""
	pack := false
	delimiter := templateFrom
	hint := "Try “Open dashboard templates from team.json”"
	if !open {
		delimiter = templateTo
		prefix = exportPackStart.FindString(text)
		pack = prefix != ""
		if pack {
			hint = packHint
		} else {
			prefix = exportDashboardStart.FindString(text)
			if prefix == "" {
				return templateRequestSpec{}, false
			}
			hint = "Try “Export dashboard Pulse to team.json”"
		}
	}
	problem := templateRequestSpec{Problem: hint, Pack: pack}
	args := strings.TrimSpace(text[len(prefix):])
	if strings.HasSuffix(prefix, ":") || strings.HasPrefix(args, ":") || clean(text) != text ||
		dashboardCopyContinuation.MatchString(args) || strings.Contains(args, "&&") || strings.Contains(args, "|") {
		return problem, true
	}
	source, path := args, ""
	if split := delimiter.FindStringIndex(args); split != nil {
		source = strings.TrimSpace(args[:split[0]])
		path = strings.TrimSpace(args[split[1]:])
		if path == "" || len(path) > 4096 || strings.HasSuffix(path, "/") || delimiter.MatchString(path) {
			return problem, true
		}
	}
	if open != (source == "") {
		return problem, true
	}
	return templateRequestSpec{Source: source, Path: path, Pack: pack}, true
}
