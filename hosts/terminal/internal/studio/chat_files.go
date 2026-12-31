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
	start, end int
	name       string
}

func hasFileRefs(text string) bool { return len(fileRefs([]rune(text))) != 0 }

func fileRefs(text []rune) []fileRef {
	var refs []fileRef
	for i := 0; i < len(text); i++ {
		if text[i] != '@' || i > 0 && !unicode.IsSpace(text[i-1]) || i+1 < len(text) && text[i+1] == '@' {
			continue
		}
		from, end := i+1, i+1
		if from < len(text) && text[from] == '"' {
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
		for end < len(text) && !unicode.IsSpace(text[end]) {
			end++
		}
		raw := strings.TrimRight(string(text[from:end]), ",.:;!?)]}")
		ref := fileRef{start: i, end: from + len([]rune(raw)), name: raw}
		if strings.HasPrefix(raw, "\"") {
			ref.name, _ = strconv.Unquote(raw)
		}
		refs = append(refs, ref)
		i = end - 1
	}
	return refs
}

func fileMention(path string) string {
	if strings.ContainsAny(path, "\"\\") || strings.IndexFunc(path, unicode.IsSpace) >= 0 || strings.HasPrefix(path, "@") {
		return "@" + strconv.Quote(path)
	}
	return "@" + path
}

type chatFile struct {
	name, body string
	stamp      sourceStamp
}

func appendChatFiles(b *strings.Builder, files []chatFile) {
	for _, file := range files {
		fmt.Fprintf(b, "\nAttached %s (data):\n%s\n", file.name, file.body)
	}
}

func (w *workspace) selectChatFile(name string) bool {
	w.refreshSources()
	stamp, ok := w.runs.sources[name]
	if !ok || stamp.size > 65536 {
		w.notice = "Choose a current .ferro file up to 64 KiB"
		return false
	}
	if w.chat.files == nil {
		w.chat.files = make(map[string]sourceStamp)
	}
	w.chat.files[name] = stamp
	return true
}

func (w *workspace) rememberFiles(files []chatFile) {
	w.chat.files = make(map[string]sourceStamp, len(files))
	for _, file := range files {
		w.chat.files[file.name] = file.stamp
	}
}

func visibleSource(r rune) bool {
	return unicode.Is(unicode.Bidi_Control, r) || unicode.IsControl(r) && r != '\t' && r != '\n' && r != '\r'
}

// Use the same allowlist as the project picker. The source pane can display
// a shortened preview, but sharing requires the complete, reviewable file.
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
	return chatFile{name, body, stamp}, true
}

func (w *workspace) resolveFiles(text string, selected map[string]sourceStamp) ([]chatFile, bool) {
	refs := fileRefs([]rune(text))
	if len(refs) == 0 {
		return nil, true
	}
	w.refreshSources()
	seen := make(map[string]bool)
	var files []chatFile
	size := 0
	for _, ref := range refs {
		name := ref.name
		if seen[name] {
			continue
		}
		seen[name] = true
		if stamp, ok := selected[name]; ok && stamp != w.runs.sources[name] {
			w.changedFile(name)
			return nil, false
		}
		file, ok := w.readChatFile(name)
		if !ok {
			return nil, false
		}
		size += len(file.body)
		if size > 1<<20 {
			w.notice = "Request over 1 MiB · Remove files"
			return nil, false
		}
		files = append(files, file)
	}
	return files, true
}

func (w *workspace) changedFile(name string) {
	delete(w.chat.files, name)
	w.notice = "File changed · Review again · " + name
}

func (w *workspace) currentFiles(files []chatFile) bool {
	if len(files) == 0 {
		return true
	}
	w.refreshSources()
	for _, file := range files {
		if current, ok := w.readChatFile(file.name); !ok || current != file {
			w.changedFile(file.name)
			return false
		}
	}
	return true
}

func (w *workspace) reviewFiles(text, prompt string, files []chatFile) {
	w.rememberFiles(files)
	provider, draft := w.provider(), w.draft.text()
	w.reviewRequest(provider.Name, prompt, files, func() {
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

func (w *workspace) reviewRequest(recipients, prompt string, files []chatFile, send func()) {
	if len(prompt) > 1<<20 {
		w.notice = "Request over 1 MiB · Remove context"
		return
	}
	var preview strings.Builder
	preview.WriteString("To " + recipients + "\n")
	for _, file := range files {
		fmt.Fprintf(&preview, "+ %s · %d bytes\n", file.name, len(file.body))
	}
	preview.WriteString("\n" + prompt)
	w.ask(preview.String(), func() {
		if w.currentFiles(files) {
			send()
		}
	})
	w.approval = sendApproval
}
