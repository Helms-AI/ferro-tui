package patch

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxDiff   = 256 << 10
	maxSource = 1 << 20
)

var (
	component = regexp.MustCompile(`^[a-zA-Z0-9_-][a-zA-Z0-9._-]*$`)
	indexLine = regexp.MustCompile(`^index [0-9a-f]{4,64}\.\.[0-9a-f]{4,64}( 100(644|755))?$`)
	hunkLine  = regexp.MustCompile(`^@@ -([0-9]{1,7})(,([0-9]{1,7}))? \+([0-9]{1,7})(,([0-9]{1,7}))? @@( .*)?$`)
	errFormat = errors.New("expected one unified diff with exact line counts and context")
	errPath   = errors.New("choose one existing .ferro file under this project without hidden paths or links")
	errStale  = errors.New("source changed or context does not match, request a fresh diff")
)

type proposal struct {
	path  string
	lines []string
}

func parse(diff string) (proposal, error) {
	if len(diff) == 0 || len(diff) > maxDiff || !utf8.ValidString(diff) {
		return proposal{}, errors.New("expected a UTF-8 diff of at most 256 KiB")
	}
	for _, c := range diff {
		if (unicode.IsControl(c) && c != '\n' && c != '\t') || unicode.Is(unicode.Bidi_Control, c) {
			return proposal{}, errFormat
		}
	}
	lines := strings.Split(strings.TrimSuffix(diff, "\n"), "\n")
	var header string
	if strings.HasPrefix(lines[0], "diff --git ") {
		header, lines = lines[0], lines[1:]
		if len(lines) > 0 && indexLine.MatchString(lines[0]) {
			lines = lines[1:]
		}
	}
	if len(lines) < 4 || !strings.HasPrefix(lines[0], "--- a/") {
		return proposal{}, errFormat
	}
	path := strings.TrimPrefix(lines[0], "--- a/")
	if len(path) > 1024 || !strings.HasSuffix(path, ".ferro") || lines[1] != "+++ b/"+path {
		return proposal{}, errPath
	}
	for _, part := range strings.Split(path, "/") {
		if !component.MatchString(part) {
			return proposal{}, errPath
		}
	}
	if header != "" && header != "diff --git a/"+path+" b/"+path {
		return proposal{}, errFormat
	}
	return proposal{path: path, lines: lines[2:]}, nil
}

// Unified diff ranges are one-based except for empty ranges, whose start
// denotes the number of lines preceding an insertion or deletion.
func lineRange(start, count string) (int, int) {
	offset, _ := strconv.Atoi(start) // hunkLine admits at most seven decimal digits
	n := 1
	if count != "" {
		n, _ = strconv.Atoi(count)
	}
	if n > 0 {
		offset--
	}
	return offset, n
}

// Resolve every hunk against the same original bytes. Unified diff destinations
// describe the complete proposal, even when a reviewer later excludes a hunk.
func (p proposal) changes(source string) ([]change, error) {
	if !utf8.ValidString(source) || strings.ContainsAny(source, "\x00\r") || !strings.HasSuffix(source, "\n") {
		return nil, errors.New("source must be UTF-8 text with LF line endings")
	}
	var changes []change
	cursor, offset, delta := 0, 0, 0
	advance := func() (string, bool) {
		row, _, ok := strings.Cut(source[offset:], "\n")
		if ok {
			offset += len(row) + 1
			cursor++
		}
		return row, ok
	}
	for i := 0; i < len(p.lines); {
		header := i
		match := hunkLine.FindStringSubmatch(p.lines[i])
		if match == nil {
			return nil, errFormat
		}
		i++
		start, removed := lineRange(match[1], match[3])
		dest, added := lineRange(match[4], match[6])
		if removed == 0 || start < cursor || dest != start+delta {
			return nil, errFormat
		}
		for cursor < start {
			if _, ok := advance(); !ok {
				return nil, errStale
			}
		}
		delta += added - removed
		from := offset
		var replacement strings.Builder
		for removed != 0 || added != 0 {
			if i == len(p.lines) || len(p.lines[i]) == 0 {
				return nil, errFormat
			}
			op, text := p.lines[i][0], p.lines[i][1:]
			i++
			if op != ' ' && op != '-' && op != '+' {
				return nil, errFormat
			}
			if op != '+' {
				line, ok := advance()
				if removed == 0 || !ok || line != text {
					return nil, errStale
				}
				removed--
			}
			if op != '-' {
				if added == 0 {
					return nil, errFormat
				}
				replacement.WriteString(text)
				replacement.WriteByte('\n')
				added--
			}
		}
		if replacement.String() == source[from:offset] {
			return nil, errFormat
		}
		changes = append(changes, change{
			Hunk: Hunk{Diff: strings.Join(p.lines[header:i], "\n"), Included: true},
			from: from, to: offset, replacement: replacement.String(),
		})
	}
	return changes, nil
}
