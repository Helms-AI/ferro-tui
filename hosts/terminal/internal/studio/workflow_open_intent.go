package studio

import "regexp"

// Require “saved” for forms so opening an application form stays in Chat.
var workflowOpenStart = regexp.MustCompile(`(?i)^(?:please\s+)?open\s+(?:my\s+)?(?:(?:saved\s+)?workflow|saved\s+form)(?:\s+|[:;,!?]|$)`)

func parseWorkflowOpen(text string) (name string, matched bool, err error) {
	return namedModRequest(text, workflowOpenStart, "Open workflow Release gate")
}
