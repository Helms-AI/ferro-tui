package studio

import "regexp"

var recoverModStart = regexp.MustCompile(`(?i)^(?:please\s+)?recover\s+mod(?:\s+|[:;,!?]|$)`)

// Recovery targets a single saved Mod. Keep incomplete requests in Chat
// for correction without disclosing names or instructions to an agent.
func parseRecoverMod(text string) (name string, matched bool, err error) {
	return namedModRequest(text, recoverModStart, "Recover Mod Pulse")
}
