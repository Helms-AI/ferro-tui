package runner

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"time"
)

// Progress replaces the previous snapshot. Only complete lines are published
// while the program runs, so a write split inside a credential stays private.
type Progress struct{ Text string }

// Observer runs synchronously at most once every 80 ms.
type Observer func(Progress)

// Outcome distinguishes an interrupted task from a failing check.
func (r Result) Outcome() string {
	switch {
	case errors.Is(r.interrupted, context.Canceled):
		return "Canceled"
	case errors.Is(r.interrupted, context.DeadlineExceeded):
		return "Timed out"
	case r.Failed:
		return "Failed"
	default:
		return "Completed"
	}
}

type snapshot struct {
	length int
	text   string
}

// Standard output and standard error drain independently. Take a copy under
// the short writer lock, then redact the whole prefix outside that lock.
func (s *snapshot) read(t *transcript) bool {
	t.mu.Lock()
	data := t.buf.Bytes()
	end := bytes.LastIndexByte(data, '\n') + 1
	if end == s.length {
		t.mu.Unlock()
		return false
	}
	data = bytes.Clone(data[:end])
	t.mu.Unlock()
	s.length = end
	text, complete := logText(data)
	if !complete {
		return false
	}
	s.text = clean(text)
	return true
}

func runObserved(cmd *exec.Cmd, out, stderr *transcript, observe Observer) error {
	if observe == nil {
		return cmd.Run()
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Run() }()
	tick := time.NewTicker(80 * time.Millisecond)
	defer tick.Stop()
	var stdout, errout snapshot
	var previous string
	for {
		select {
		case err := <-done:
			return err
		case <-tick.C:
			changed := stdout.read(out)
			if !errout.read(stderr) && !changed {
				continue
			}
			text := clean(join(stdout.text, errout.text))
			if text != "" && text != previous {
				observe(Progress{Text: text})
				previous = text
			}
		}
	}
}
