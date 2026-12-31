package studio

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
)

const (
	citationMenu = "Cited locations"
	citationView = "Cited source"
)

type projectLocation struct {
	path         string
	line, column int
}

func (l projectLocation) label() string {
	name := fmt.Sprintf("%s:%d", l.path, l.line)
	if l.column > 0 {
		name += fmt.Sprintf(":%d", l.column)
	}
	return name
}

type citationHit struct {
	projectLocation
	x, end, y int
}
type sourceLinks struct {
	choices []projectLocation
	preview paneState
	stamp   sourceStamp
	page    int
}

// Recognize complete project-relative tokens only. A URL or a parent path
// must never turn into an actionable link to its trailing filename.
var sourceMention = regexp.MustCompile("(?m)(?:^|[\\s(\\[<*~\\x60\"'])((?:\\./)?(?:[\\pL\\pN_-][\\pL\\pN._-]*/)*[\\pL\\pN_-][\\pL\\pN._-]*\\.ferro)(?::|#L)([1-9][0-9]{0,8})(?::([1-9][0-9]{0,8}))?")

func sourceMentions(body string) []citationHit {
	if !strings.Contains(body, ".ferro") {
		return nil
	}
	var found []citationHit
	for _, index := range sourceMention.FindAllStringSubmatchIndex(body, 128) {
		end := index[1]
		if end < len(body) && !strings.ContainsRune(" \t\n\r,.;:!?*~)]}>\"'`", rune(body[end])) {
			continue
		}
		path := strings.TrimPrefix(body[index[2]:index[3]], "./")
		number, _ := strconv.Atoi(body[index[4]:index[5]])
		column := 0
		if index[6] >= 0 {
			column, _ = strconv.Atoi(body[index[6]:index[7]])
		}
		found = append(found, citationHit{projectLocation{path, number, column}, index[2], end, 0})
	}
	return found
}

// Resolve byte offsets once per rendered reply. Hit testing uses terminal
// cells so emoji or wide glyphs before a location do not shift the target.
func annotateCitations(rows []formattedRow, body string) {
	allowed := sourceMentions(body)
	if len(allowed) == 0 {
		return
	}
	for i := range rows {
		row := &rows[i]
		var rendered strings.Builder
		for _, s := range row.parts {
			rendered.WriteString(s.text)
		}
		text := rendered.String()
		for _, hit := range sourceMentions(text) {
			if !slices.ContainsFunc(allowed, func(original citationHit) bool { return original.projectLocation == hit.projectLocation }) {
				continue
			}
			start, end := hit.x, hit.end
			hit.x = width(text[:start])
			hit.end = hit.x + width(text[start:end])
			row.refs = append(row.refs, hit)
			var marked spans
			pos := 0
			for _, part := range row.parts {
				stop := pos + len(part.text)
				a, b := max(pos, start), min(stop, end)
				if a >= b {
					marked = append(marked, part)
				} else {
					if pos < a {
						marked = append(marked, span{part.text[:a-pos], part.ink})
					}
					marked = append(marked, span{part.text[a-pos : b-pos], part.ink | link})
					if b < stop {
						marked = append(marked, span{part.text[b-pos:], part.ink})
					}
				}
				pos = stop
			}
			row.parts = marked
		}
	}
}

func (s *paneState) mapCitations(r rect, rows []formattedRow, start int) {
	s.citations = s.citations[:0]
	for y, row := range rows[start:min(len(rows), start+r.h)] {
		for _, hit := range row.refs {
			hit.x += r.x + 2
			hit.end += r.x + 2
			hit.y = r.y + y
			s.citations = append(s.citations, hit)
		}
	}
}

func (w *workspace) openReferences(id, arg string) bool {
	history := w.history
	if id != "" {
		if thread := w.parallel.threads[id]; thread != nil {
			history = thread.history
		} else {
			history = nil
		}
	}
	var choices []projectLocation
	seen := make(map[projectLocation]bool)
	for _, t := range slices.Backward(history) {
		if t.who == "You" || t.incomplete {
			continue
		}
		body := t.body
		if id == "" {
			body = w.summarizeOperations(body)
		}
		for _, ref := range sourceMentions(body) {
			l := ref.projectLocation
			if seen[l] || !slices.Contains(w.files, l.path) {
				continue
			}
			if arg != "" && (arg == l.label() || arg == fmt.Sprintf("%s:%d", l.path, l.line)) {
				return w.previewLocation(l)
			}
			seen[l] = true
			choices = append(choices, l)
		}
	}
	if len(choices) == 0 || arg != "" {
		w.notice = "No cited location found · /open lists matches"
		return false
	}
	w.menuAt(citationMenu)
	w.links.choices = choices
	w.notice = ""
	return true
}

func (w *workspace) previewLocation(l projectLocation) bool {
	if _, err := w.diagnosticSource(l.path); err != nil {
		w.notice = err.Error()
		return false
	}
	w.refreshSources()
	stamp, ok := w.runs.sources[l.path]
	if !ok {
		w.notice = "Cited source unavailable"
		return false
	}
	body, err := w.readSource(l.path)
	if err != nil || !utf8.ValidString(body) {
		w.notice = "Cannot read cited source"
		return false
	}
	count := strings.Count(body, "\n") + 1
	if strings.HasSuffix(body, "\n") || stamp.size > 65536 {
		count--
	}
	if l.line < 1 || l.line > count {
		w.notice = "Cited line outside source preview"
		return false
	}
	w.menuAt(citationView)
	w.links = sourceLinks{stamp: stamp, preview: paneState{pinned: l.path, path: l.path, text: body, line: l.line, column: max(1, l.column), reveal: true}}
	w.notice = ""
	return true
}

func (w *workspace) drawCitedSource(p painter, r rect) {
	p.fill(r, p.Canvas)
	s := &w.links.preview
	p.line(r, 0, fit("Cited source · "+projectLocation{s.path, s.line, s.column}.label(), r.w-4), p.Text, p.Rail, true)
	r.y += 2
	r.h -= 2
	w.links.page = max(1, r.h-1)
	w.drawSource(p, r, s)
}

func (w *workspace) citedKey(key tcell.Key) {
	s := &w.links.preview
	switch key {
	case tcell.KeyUp:
		s.scroll = max(0, s.scroll-1)
	case tcell.KeyDown:
		s.scroll++
	case tcell.KeyPgUp:
		s.scroll = max(0, s.scroll-w.links.page)
	case tcell.KeyPgDn:
		s.scroll += w.links.page
	case tcell.KeyEnter:
		if _, err := w.diagnosticSource(s.path); err != nil {
			w.notice = err.Error()
			return
		}
		w.refreshSources()
		if w.runs.sources[s.path] != w.links.stamp {
			w.notice = "Source changed · reopen the citation"
			return
		}
		if err := w.openDiagnostic(s.path, s.line, s.column); err != nil {
			w.notice = err.Error()
		}
	}
}
