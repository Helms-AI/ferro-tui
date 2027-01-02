package mod

import "fmt"

// JSONLocationError reports a one-based line and a zero-based byte offset in the decoded source.
type JSONLocationError struct {
	Line, Offset int
	cause        error
	hint         string
	exact        bool
}

func (e *JSONLocationError) Error() string { return fmt.Sprintf("line %d · %s", e.Line, e.cause) }
func (e *JSONLocationError) Unwrap() error { return e.cause }

// Hint returns a short host-owned message without source text.
func (e *JSONLocationError) Hint() string { return e.hint }

// Exact reports whether the decoder identified a specific error position.
func (e *JSONLocationError) Exact() bool { return e.exact }
