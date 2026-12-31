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

func (p proposal) render(source string) (string, error) {
	if !utf8.ValidString(source) || strings.ContainsAny(source, "\x00\r") || !strings.HasSuffix(source, "\n") {
		return "", errors.New("source must be UTF-8 text with LF line endings")
	}
	old := strings.Split(strings.TrimSuffix(source, "\n"), "\n")
	var next []string
	cursor := 0
	for i := 0; i < len(p.lines); {
		match := hunkLine.FindStringSubmatch(p.lines[i])
		if match == nil {
			return "", errFormat
		}
		i++
		start, removed := lineRange(match[1], match[3])
		dest, added := lineRange(match[4], match[6])
		if removed == 0 || start < cursor || start+removed > len(old) || dest != len(next)+start-cursor {
			return "", errFormat
		}
		next = append(next, old[cursor:start]...)
		cursor = start
		changed := false
		for removed != 0 || added != 0 {
			if i == len(p.lines) || len(p.lines[i]) == 0 {
				return "", errFormat
			}
			op, text := p.lines[i][0], p.lines[i][1:]
			i++
			if op != ' ' && op != '-' && op != '+' {
				return "", errFormat
			}
			if op != '+' {
				if removed == 0 || old[cursor] != text {
					return "", errStale
				}
				cursor++
				removed--
			}
			if op != '-' {
				if added == 0 {
					return "", errFormat
				}
				next = append(next, text)
				added--
			}
			changed = changed || op != ' '
		}
		if !changed {
			return "", errFormat
		}
	}
	result := strings.Join(append(next, old[cursor:]...), "\n") + "\n"
	if len(result) > maxSource || result == source || strings.TrimSpace(result) == "" {
		return "", errors.New("patch must leave a changed, non-empty source file of at most 1 MiB")
	}
	return result, nil
}
