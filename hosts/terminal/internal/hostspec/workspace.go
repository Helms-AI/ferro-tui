// Package hostspec shares the compiled Ferro manifest across host consumers.
package hostspec

import _ "embed"

//go:embed workspace.json
var source string

// Workspace returns a private copy of the generated JSON.
func Workspace() []byte { return []byte(source) }
