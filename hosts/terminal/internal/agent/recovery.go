package agent

import (
	"context"
	"errors"
)

// RecoveryHint is a locally authored message suitable for a turn's status.
type RecoveryHint string

// RecoveryFor keeps the failure class but drops diagnostic wrappers. A
// custom stream may include paths or credentials in its error message.
func RecoveryFor(err error) RecoveryHint {
	if err == nil {
		return "No reply · retry"
	}
	if errors.Is(err, context.Canceled) {
		return "Canceled"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return RecoveryHint(timedOut.Error())
	}
	var category failure
	if errors.As(err, &category) {
		return RecoveryHint(category.Error())
	}
	switch err.Error() {
	case "invalid model name", "select an installed local Ollama model":
		return "Choose a valid model in F5"
	case "invalid reasoning effort":
		return "Choose an effort in F5"
	case "select an installed agent", "unsupported agent":
		return "Choose an installed agent in F5"
	case "start Ollama and install the selected model first":
		return "Start Ollama and install the selected model"
	case "enter a non-empty prompt up to 1 MiB":
		return "Use a nonempty prompt up to 1 MiB"
	case "agent reply exceeded 1 MiB", "agent event stream exceeded 16 MiB":
		return "Response too large · request a shorter reply"
	case "invalid event from agent", "interrupted or oversized agent event", "bad stream", "cannot read local model response":
		return "Received a bad stream · retry"
	case "agent returned no answer":
		return "No reply · retry"
	default:
		return RecoveryHint(unknownFailure.Error())
	}
}
