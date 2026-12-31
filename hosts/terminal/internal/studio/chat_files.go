package studio

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Positions use composer rune offsets. Keep incomplete references visible so
// Enter can report them instead of silently sending a partial question.
type fileRef struct {
	start, end     int
	name, selector string
}

func hasFileRefs(text string) bool { return len(fileRefs([]rune(text))) != 0 }

func fileRefs(text []rune) []fileRef {
	var refs []fileRef
	for i := 0; i < len(text); i++ {
		if text[i] != '@' || i > 0 && !unicode.IsSpace(text[i-1]) || i+1 < len(text) && text[i+1] == '@' {
			continue
		}
		from, end := i+1, i+1
		quoted := from < len(text) && text[from] == '"'
		if quoted {
			end++
			for end < len(text) && text[end] != '\n' {
				c := text[end]
				end++
				if c == '"' {
					break
				}
				if c == '\\' && end < len(text) {
					end++
				}
			}
		}
		quoteEnd := end - from
		for end < len(text) && !unicode.IsSpace(text[end]) {
			end++
		}
		// A trailing colon starts a range. Never treat a malformed range as
		// consent to attach the complete file.
		raw := strings.TrimRight(string(text[from:end]), ",.;!?)]}")
		ref := fileRef{start: i, end: from + utf8.RuneCountInString(raw), name: raw}
		if quoted {
			if quoteEnd <= ref.end-from {
				quotedPath := string(text[from : from+quoteEnd])
				ref.name, _ = strconv.Unquote(quotedPath)
				ref.selector = raw[len(quotedPath):]
			} else {
				ref.name = ""
			}
		} else if cut := strings.LastIndex(raw, ".ferro:"); cut >= 0 {
			cut += len(".ferro")
			ref.name, ref.selector = raw[:cut], raw[cut:]
		}
		// Tab completion inserts a space. A range typed immediately
		// afterwards still restricts this attachment, even on paste.
		if ref.selector == "" && ref.end == end {
			next := end
			for next < len(text) && (text[next] == ' ' || text[next] == '\t') {
				next++
			}
			if next < len(text) && text[next] == ':' {
				end = next + 1
				for end < len(text) && !unicode.IsSpace(text[end]) {
					end++
				}
				ref.selector = strings.TrimRight(string(text[next:end]), ",.;!?)]}")
				ref.end = next + utf8.RuneCountInString(ref.selector)
			}
		}
		refs = append(refs, ref)
		i = end - 1
	}
	return refs
}

func fileMention(path string) string {
	if strings.ContainsAny(path, "\"\\") || strings.IndexFunc(path, unicode.IsSpace) >= 0 || strings.HasPrefix(path, "@") || strings.Contains(path, ".ferro:") {
		return "@" + strconv.Quote(path)
	}
	return "@" + path
}

// A zero interval represents the whole file. A range is one-based, inclusive,
// and counts physical lines, without inventing a line after a final newline.
type fileSelection struct {
	name        string
	first, last int
}

func (r fileRef) selection() (fileSelection, bool) {
	sel := fileSelection{name: r.name}
	if r.selector == "" {
		return sel, true
	}
	raw, ok := strings.CutPrefix(r.selector, ":")
	if !ok {
		return sel, false
	}
	from, to, span := strings.Cut(raw, "-")
	if !span {
		to = from
	}
	first, e1 := strconv.ParseUint(from, 10, 32)
	last, e2 := strconv.ParseUint(to, 10, 32)
	if e1 != nil || e2 != nil || first == 0 || first > last || last > 65536 {
		return sel, false
	}
	sel.first, sel.last = int(first), int(last)
	return sel, true
}

func (s fileSelection) label() string {
	switch {
	case s.first == 0:
		return s.name
	case s.first == s.last:
		return fmt.Sprintf("%s:%d", s.name, s.first)
	default:
		return fmt.Sprintf("%s:%d-%d", s.name, s.first, s.last)
	}
}

func (s fileSelection) excerpt(body string) (string, bool) {
	if s.first == 0 {
		return body, true
	}
	line, start, end := 0, 0, 0
	for row := range strings.Lines(body) {
		line++
		if line == s.first {
			start = end
		}
		end += len(row)
		if line == s.last {
			return strings.Clone(body[start:end]), true
		}
	}
	return "", false
}

type chatFile struct {
	fileSelection
	body  string
	stamp sourceStamp
}

func appendChatFiles(b *strings.Builder, files []chatFile) {
	for _, file := range files {
		fmt.Fprintf(b, "\nAttached %s (data):\n%s\n", file.label(), file.body)
	}
}

func (w *workspace) selectChatFile(name string, selected *map[string]sourceStamp) bool {
	w.refreshSources()
	stamp, ok := w.runs.sources[name]
	if !ok || stamp.size > 65536 {
		w.notice = "Choose a current .ferro file up to 64 KiB"
		return false
	}
	if *selected == nil {
		*selected = make(map[string]sourceStamp)
	}
	(*selected)[name] = stamp
	return true
}

func fileStamps(files []chatFile) map[string]sourceStamp {
	stamps := make(map[string]sourceStamp, len(files))
	for _, file := range files {
		stamps[file.name] = file.stamp
	}
	return stamps
}

func (w *workspace) rememberFiles(files []chatFile) { w.chat.files = fileStamps(files) }

func visibleSource(r rune) bool {
	return unicode.Is(unicode.Bidi_Control, r) || unicode.IsControl(r) && r != '\t' && r != '\n' && r != '\r'
}

// The allowlist and size ceiling apply to the entire source, even for excerpts.
func (w *workspace) readChatFile(name string) (chatFile, bool) {
	stamp, ok := w.runs.sources[name]
	if !ok || !filepath.IsLocal(name) || !strings.HasSuffix(name, ".ferro") || clean(name) != name || !utf8.ValidString(name) {
		w.notice = "Choose a project .ferro file · " + clean(name)
		return chatFile{}, false
	}
	if stamp.size > 65536 {
		w.notice = "File over 64 KiB · " + name
		return chatFile{}, false
	}
	if _, err := w.diagnosticSource(name); err != nil {
		w.notice = "Cannot attach file · " + name
		return chatFile{}, false
	}
	body, err := w.readSource(name)
	if err != nil || int64(len(body)) != stamp.size || !utf8.ValidString(body) || strings.IndexFunc(body, visibleSource) >= 0 {
		w.notice = "Cannot attach as text · " + name
		return chatFile{}, false
	}
	return chatFile{fileSelection{name: name}, body, stamp}, true
}

func (w *workspace) resolveFiles(text string, selected map[string]sourceStamp) ([]chatFile, bool) {
	refs := fileRefs([]rune(text))
	if len(refs) == 0 {
		return nil, true
	}
	w.refreshSources()
	seen := make(map[fileSelection]bool)
	sources := make(map[string]chatFile)
	var files []chatFile
	size := 0
	for _, ref := range refs {
		sel, ok := ref.selection()
		if !ok {
			w.notice = "Use a line or range · @file.ferro:2-5"
			return nil, false
		}
		if seen[sel] {
			continue
		}
		seen[sel] = true
		if stamp, ok := selected[sel.name]; ok && stamp != w.runs.sources[sel.name] {
			w.changedFile(sel.name, selected)
			return nil, false
		}
		source, ok := sources[sel.name]
		if !ok {
			source, ok = w.readChatFile(sel.name)
			if !ok {
				return nil, false
			}
			sources[sel.name] = source
		}
		body, ok := sel.excerpt(source.body)
		if !ok {
			w.notice = "Range outside file · " + sel.label()
			return nil, false
		}
		size += len(body)
		if size > 1<<20 {
			w.notice = "Request over 1 MiB · Remove files"
			return nil, false
		}
		files = append(files, chatFile{sel, body, source.stamp})
	}
	return files, true
}

func (w *workspace) changedFile(name string, selected map[string]sourceStamp) {
	delete(selected, name)
	w.notice = "File changed · Review again · " + name
}

func (w *workspace) currentFiles(files []chatFile, selected map[string]sourceStamp) bool {
	if len(files) == 0 {
		return true
	}
	w.refreshSources()
	sources := make(map[string]chatFile)
	for _, file := range files {
		source, ok := sources[file.name]
		if !ok {
			source, ok = w.readChatFile(file.name)
			sources[file.name] = source
		}
		current, valid := file.excerpt(source.body)
		if !ok || !valid || source.stamp != file.stamp || current != file.body {
			w.changedFile(file.name, selected)
			return false
		}
	}
	return true
}

func (w *workspace) reviewFiles(text, prompt string, files []chatFile) {
	w.rememberFiles(files)
	provider, draft := w.provider(), w.draft.text()
	w.reviewRequest(provider.Name, prompt, files, w.chat.files, func() {
		if !w.currentAttachment() {
			return
		}
		if w.busy != "" || w.provider() != provider || w.draft.text() != draft || w.promptWithFiles(text, files) != prompt {
			w.notice = "Chat changed · Review again"
			return
		}
		w.sendReviewed(text, prompt, files)
	})
}

func (w *workspace) reviewRequest(recipients, prompt string, files []chatFile, selected map[string]sourceStamp, send func()) {
	if len(prompt) > 1<<20 {
		w.notice = "Request over 1 MiB · Remove context"
		return
	}
	var preview strings.Builder
	preview.WriteString("To " + recipients + "\n")
	for _, file := range files {
		fmt.Fprintf(&preview, "+ %s · %d bytes\n", file.label(), len(file.body))
	}
	preview.WriteString("\n" + prompt)
	w.ask(preview.String(), func() {
		if w.currentFiles(files, selected) {
			send()
		}
	})
	w.approval = sendApproval
}
