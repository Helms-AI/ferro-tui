package studio

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

const (
	savedChats      = "Saved chats"
	maxSessionBytes = 4 << 20
)

type savedExchange struct {
	Prompt string `json:"prompt"`
	Reply  string `json:"reply"`
}
type conversationFile struct {
	Schema    int             `json:"schema"`
	Scope     string          `json:"scope"`
	Provider  string          `json:"provider"`
	Exchanges []savedExchange `json:"exchanges"`
}

func (w *workspace) sessionScope() string {
	project := filepath.Clean(w.dir)
	if absolute, err := filepath.Abs(project); err == nil {
		project = absolute
	}
	if canonical, err := filepath.EvalSymlinks(project); err == nil {
		project = canonical
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(project+"\x00"+w.provider().ID)))
}

// Sessions are never loaded at startup or discovered in a project checkout.
func (w *workspace) sessionRoot(create bool) (*os.Root, error) {
	if create {
		if err := os.MkdirAll(w.config, 0700); err != nil {
			return nil, err
		}
	}
	dir, err := os.OpenRoot(w.config)
	if err != nil {
		return nil, err
	}
	for _, part := range []string{"conversations", w.sessionScope()} {
		if create {
			if err = dir.Mkdir(part, 0700); err != nil && !errors.Is(err, fs.ErrExist) {
				dir.Close()
				return nil, err
			}
		}
		info, err := dir.Lstat(part)
		if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
			dir.Close()
			if err != nil {
				return nil, err
			}
			return nil, errors.New("use private, unlinked chat folders")
		}
		next, err := dir.OpenRoot(part)
		dir.Close()
		if err != nil {
			return nil, err
		}
		dir = next
	}
	return dir, nil
}

func (w *workspace) sessionNames() ([]string, error) {
	dir, err := w.sessionRoot(false)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	entries, err := fs.ReadDir(dir.FS(), ".")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), ".json")
		if ok && entry.Type().IsRegular() && identifier.MatchString(name) {
			names = append(names, name)
		}
	}
	return names, nil
}

func (w *workspace) saveConversation(name string) {
	if w.busy != "" || w.provider().ID == "" {
		w.notice = "Finish the turn and select an agent first"
		return
	}
	if name == "" {
		w.field("Save Chat as", w.saveConversation)
		return
	}
	if !identifier.MatchString(name) {
		w.notice = "Use 1–40 letters, numbers, dots, dashes or underscores"
		return
	}
	doc := conversationFile{Schema: 1, Scope: w.sessionScope(), Provider: w.provider().ID}
	for i := 1; i < len(w.history); i++ {
		q, a := w.history[i-1], w.history[i]
		if q.who == "You" && a.who == w.provider().Name && !q.incomplete && !a.incomplete {
			doc.Exchanges = append(doc.Exchanges, savedExchange{q.body, a.body})
		}
	}
	if len(doc.Exchanges) == 0 {
		w.notice = "Complete a Chat turn before saving"
		return
	}
	data, err := json.Marshal(doc)
	if err != nil || len(data) > maxSessionBytes {
		w.notice = "Conversation exceeds 4 MiB"
		return
	}
	var prior fs.FileInfo
	dir, err := w.sessionRoot(false)
	if err == nil {
		prior, err = dir.Lstat(name + ".json")
		dir.Close()
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) || prior != nil && (!prior.Mode().IsRegular() || prior.Mode().Perm()&0077 != 0) {
		w.notice = "Cannot read the private Chat folder"
		return
	}
	label := "Save"
	if prior != nil {
		label = "Replace saved Chat"
	}
	w.ask(fmt.Sprintf("%s %q for %s on this device?\n\n%d completed exchanges will be stored as plain text. Replies may contain private information. Attachments, local results and approvals are excluded.", label, name, w.agentName(), len(doc.Exchanges)), func() {
		if doc.Scope != w.sessionScope() {
			w.notice = "Chat changed · save again"
			return
		}
		if err := w.writeConversation(name, data, prior); err != nil {
			w.notice = "Cannot save Chat · " + err.Error()
			return
		}
		w.menuAt("")
		w.notice = "Saved · /resume " + name
	})
}
func (w *workspace) writeConversation(name string, data []byte, prior fs.FileInfo) error {
	dir, err := w.sessionRoot(true)
	if err != nil {
		return err
	}
	defer dir.Close()
	dest := name + ".json"
	tmp := "." + rand.Text()
	f, err := dir.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer dir.Remove(tmp)
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	handle, err := dir.Open(".")
	if err != nil {
		return err
	}
	defer handle.Close()
	fd := int(handle.Fd())
	if prior == nil {
		return unix.Linkat(fd, tmp, fd, dest, 0)
	}
	if err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return errors.New("Chat folder busy · try again")
	}
	defer unix.Flock(fd, unix.LOCK_UN)
	if info, err := dir.Lstat(dest); err != nil || !os.SameFile(info, prior) || info.Mode() != prior.Mode() || info.Size() != prior.Size() || !info.ModTime().Equal(prior.ModTime()) {
		return errors.New("saved Chat changed")
	}
	return unix.Renameat(fd, tmp, fd, dest)
}

func (w *workspace) readConversation(name string) ([]turn, error) {
	invalid := errors.New("invalid or unavailable saved Chat")
	if !identifier.MatchString(name) {
		return nil, invalid
	}
	dir, err := w.sessionRoot(false)
	if err != nil {
		return nil, invalid
	}
	defer dir.Close()
	key := name + ".json"
	info, err := dir.Lstat(key)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > maxSessionBytes {
		return nil, invalid
	}
	f, err := dir.Open(key)
	if err != nil {
		return nil, invalid
	}
	defer f.Close()
	next, err := f.Stat()
	if err != nil || !os.SameFile(info, next) {
		return nil, invalid
	}
	data, err := io.ReadAll(io.LimitReader(f, maxSessionBytes+1))
	if err != nil || len(data) > maxSessionBytes || !utf8.Valid(data) {
		return nil, invalid
	}
	var doc conversationFile
	if json.Unmarshal(data, &doc) != nil || doc.Schema != 1 || doc.Provider != w.provider().ID || doc.Scope != w.sessionScope() || len(doc.Exchanges) == 0 || len(doc.Exchanges) > 15 {
		return nil, invalid
	}
	var turns []turn
	for _, x := range doc.Exchanges {
		if strings.TrimSpace(x.Prompt) == "" || strings.TrimSpace(x.Reply) == "" || utf8.RuneCountInString(x.Prompt) > inputLimit+64 || len(x.Reply) > 1<<20 {
			return nil, invalid
		}
		turns = append(turns, turn{who: "You", body: x.Prompt}, turn{who: w.provider().Name, body: x.Reply})
	}
	return turns, nil
}

func (w *workspace) resumeConversation(name string) {
	if w.provider().ID == "" || w.busy != "" {
		w.notice = "Finish the turn and select an agent first"
		return
	}
	if name == "" {
		names, err := w.sessionNames()
		if err != nil {
			w.notice = "Cannot open the private Chat folder"
			return
		}
		if len(names) == 0 {
			w.notice = "No saved chats here · /save-chat to save"
			return
		}
		w.chat.savedNames = names
		w.menuAt(savedChats)
		return
	}
	history, err := w.readConversation(name)
	if err != nil {
		w.notice = err.Error()
		return
	}
	scope := w.sessionScope()
	w.ask(fmt.Sprintf("Resume %q with %s?\n\nReplace the current conversation, draft, queue and pending review with %d saved exchanges. Recent messages become context on your next send. No action runs on resume.", name, w.agentName(), len(history)/2), func() {
		if scope != w.sessionScope() || w.busy != "" {
			w.notice = "Chat changed · try again"
			return
		}
		w.clear()
		w.history = history
		w.chat.requireReview = true
		w.active().local().scroll = 0
		w.notice = "Resumed " + name + " · edits require review"
	})
}
