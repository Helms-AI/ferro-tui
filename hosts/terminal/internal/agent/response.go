package agent

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

type response struct {
	activity activityStream
	claude   *claudeParagraphs
	emit     func(string)
	bytes    int
	visible  bool
}

func (r *response) append(s string) error {
	s = strings.Map(func(c rune) rune {
		if c != '\n' && c != '\t' && (unicode.IsControl(c) || unicode.Is(unicode.Bidi_Control, c)) {
			return -1
		}
		return c
	}, s)
	if s == "" {
		return nil
	}
	if r.claude != nil {
		s = r.claude.join(s)
	}
	r.bytes += len(s)
	if r.bytes > 1<<20 {
		return errors.New("agent reply exceeded 1 MiB")
	}
	r.visible = r.visible || strings.TrimSpace(s) != ""
	r.activity.change(Responding)
	r.emit(s)
	return nil
}

type message struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type deltaEvent struct {
	Type  string  `json:"type"`
	Delta message `json:"delta"`
}

type event struct {
	Type    string     `json:"type"`
	Item    message    `json:"item"`
	Event   deltaEvent `json:"event"`
	Result  string     `json:"result"`
	Subtype string     `json:"subtype"`
	IsError bool       `json:"is_error"`
}

func (r *response) read(id string, input io.Reader) error {
	if id == "ollama" {
		return r.readText(bufio.NewReader(input))
	}
	if id == "claude" {
		r.claude = &claudeParagraphs{}
	}
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 8192), 1<<20)
	for scanner.Scan() {
		if len(scanner.Bytes()) == 0 {
			continue
		}
		var e event
		if !utf8.Valid(scanner.Bytes()) || json.Unmarshal(scanner.Bytes(), &e) != nil || e.Type == "" {
			return errors.New("invalid event from agent")
		}
		r.activity.observe(e, scanner.Bytes())
		if r.claude != nil && r.visible && claudeBoundary(e) {
			r.claude.pending = true
		}
		if e.IsError || e.Type == "error" || e.Type == "turn.failed" || (e.Type == "result" && e.Subtype != "" && e.Subtype != "success") {
			return errors.New("agent reported an error, check sign-in and selected model")
		}
		var text string
		switch {
		case id == "codex" && e.Type == "item.completed" && e.Item.Type == "agent_message":
			text = e.Item.Text
			if r.visible {
				text = "\n\n" + text
			}
		case id == "claude" && e.Type == "stream_event" && e.Event.Type == "content_block_delta" && e.Event.Delta.Type == "text_delta":
			text = e.Event.Delta.Text
		case id == "claude" && e.Type == "result" && !r.visible:
			// The final result repeats the assembled deltas on current versions.
			text = e.Result
		}
		if err := r.append(text); err != nil {
			return err
		}
	}
	if scanner.Err() != nil {
		return errors.New("interrupted or oversized agent event")
	}
	return nil
}

func (r *response) readText(input *bufio.Reader) error {
	var chunk strings.Builder
	for {
		c, size, err := input.ReadRune()
		if errors.Is(err, io.EOF) {
			return r.append(chunk.String())
		}
		if err != nil || (size == 1 && c == utf8.RuneError) {
			return errors.New("cannot read local model response")
		}
		chunk.WriteRune(c)
		if input.Buffered() == 0 || chunk.Len() >= 4096 {
			if err := r.append(chunk.String()); err != nil {
				return err
			}
			chunk.Reset()
		}
	}
}
