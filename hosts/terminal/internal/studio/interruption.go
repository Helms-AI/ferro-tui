package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"

// Keep transport diagnostics out of Markdown, saved replies and subsequent
// prompts. The footer advertises Ctrl+Y only while restoration is available.
func replyTurn(who, body string, report *requestReport, err error) turn {
	reply := turn{who: who, body: body, report: report, incomplete: report.state != requestComplete}
	switch report.state {
	case requestCanceled:
		reply.recovery = "Canceled"
	case requestFailed:
		reply.recovery = agent.RecoveryFor(err)
	}
	return reply
}
