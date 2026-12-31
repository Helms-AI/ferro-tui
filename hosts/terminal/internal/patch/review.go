package patch

import (
	"errors"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// Hunk exposes a copy of one verified change for display.
type Hunk struct {
	Diff     string
	Included bool
}

type change struct {
	Hunk
	from, to    int
	replacement string
}

type sourceFile struct{ dir, path string }

// Review keeps the complete pre-edit snapshot in memory while the user
// chooses hunks. The target and the replacement bytes are never caller inputs.
type Review struct {
	target  sourceFile
	before  revision
	changes []change
}

// Undo is a one-step restore bound to the exact revision created by Apply.
type Undo struct {
	target   sourceFile
	after    revision
	original string
}

// OpenReview validates the complete proposal before making any hunk selectable.
func OpenReview(dir, diff string) (*Review, error) {
	p, err := parse(diff)
	if err != nil {
		return nil, err
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, errPath
	}
	parent, name, err := openParent(root, p.path)
	if err != nil {
		return nil, err
	}
	defer unix.Close(parent)
	before, err := readRevision(parent, name)
	if err != nil {
		return nil, err
	}
	changes, err := p.changes(before.text)
	if err != nil {
		return nil, err
	}
	r := &Review{target: sourceFile{root, p.path}, before: before, changes: changes}
	if _, err := r.Preview(); err != nil {
		return nil, err
	}
	return r, nil
}

// Path is the project-relative file being reviewed.
func (r *Review) Path() string { return r.target.path }

// Len reports the total number of hunks.
func (r *Review) Len() int { return len(r.changes) }

// Count reports the number of selected hunks.
func (r *Review) Count() int {
	n := 0
	for _, c := range r.changes {
		if c.Included {
			n++
		}
	}
	return n
}

// Hunk returns a zero value for an invalid zero-based index.
func (r *Review) Hunk(index int) Hunk {
	if index < 0 || index >= r.Len() {
		return Hunk{}
	}
	return r.changes[index].Hunk
}

// Toggle reverses a selection and reports whether the index was valid.
func (r *Review) Toggle(index int) bool {
	if index < 0 || index >= r.Len() {
		return false
	}
	c := &r.changes[index]
	c.Included = !c.Included
	return true
}

// Preview constructs the exact result in source order without writing it.
func (r *Review) Preview() (string, error) {
	source := r.before.text
	if r.Count() == 0 {
		return source, nil
	}
	var result strings.Builder
	start := 0
	for _, c := range r.changes {
		if c.Included {
			result.WriteString(source[start:c.from])
			result.WriteString(c.replacement)
			start = c.to
		}
	}
	result.WriteString(source[start:])
	if result.Len() > maxSource || result.String() == source || strings.TrimSpace(result.String()) == "" {
		return "", errors.New("patch must leave a changed, non-empty source file of at most 1 MiB")
	}
	return result.String(), nil
}

// Apply rechecks the whole file before committing the selected changes.
func (r *Review) Apply() (*Undo, error) {
	if r.Count() == 0 {
		return nil, errors.New("select at least one hunk")
	}
	next, err := r.Preview()
	if err != nil {
		return nil, err
	}
	after, err := r.target.commit(r.before, next)
	if err != nil {
		return nil, err
	}
	return &Undo{target: r.target, after: after, original: r.before.text}, nil
}

// Path is the project-relative file eligible for undo.
func (u *Undo) Path() string { return u.target.path }

// Revert restores the prior file only when the applied revision is intact.
func (u *Undo) Revert() error {
	_, err := u.target.commit(u.after, u.original)
	return err
}
