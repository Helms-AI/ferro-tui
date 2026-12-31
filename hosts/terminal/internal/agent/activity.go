package agent

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
)

// Activity is a closed vocabulary of public work phases. No command, result,
// path, argument, or internal model text crosses this channel.
type Activity uint8

const (
	Working Activity = iota
	Reading
	Searching
	UsingTool
	Responding
)

// ActivityObserver runs serially on the same goroutine as the answer listener.
type ActivityObserver func(Activity)

type activityStream struct {
	phase       Activity
	details     Details
	onActivity  ActivityObserver
	onDetails   DetailsObserver
	seenTools   map[string]bool
	active      []runningTool
	finalReport bool
	messageID   string // Correlation only. Never included in Details.
}

type runningTool struct {
	id    string
	phase Activity
}

func (s *activityStream) change(next Activity) {
	if s.phase != next {
		s.phase = next
		if s.onActivity != nil {
			s.onActivity(next)
		}
	}
}

// A provider may report the same tool both as a content delta and in a
// completed message. Keep its correlation ID inside this invocation only.
func (s *activityStream) start(phase Activity, id string) {
	if id != "" && len(id) <= 256 {
		if s.seenTools[id] {
			return
		}
		if s.seenTools == nil {
			s.seenTools = make(map[string]bool)
		}
		if len(s.seenTools) < 4096 {
			s.seenTools[id] = true
		}
		if len(s.active) < 64 {
			s.active = append(s.active, runningTool{id: id, phase: phase})
		}
	}
	s.change(phase)
	s.details.ToolCalls++
	s.publish()
}

// A single request may run multiple tools in parallel. When one finishes,
// show the most recently started tool that is still running.
func (s *activityStream) finish(id string) {
	if id == "" {
		s.active = nil
	} else {
		s.active = slices.DeleteFunc(s.active, func(tool runningTool) bool { return tool.id == id })
	}
	if n := len(s.active); n > 0 {
		s.change(s.active[n-1].phase)
	} else {
		s.change(Working)
	}
}

func claudeActivity(name string) Activity {
	switch name {
	case "Read":
		return Reading
	case "Glob", "Grep":
		return Searching
	default:
		return UsingTool
	}
}

// Only classify a small set of unambiguous leading words. Never execute or
// display a provider command or any of its arguments.
func commandActivity(command string) Activity {
	fields := strings.Fields(command)
	if len(fields) == 0 {
		return UsingTool
	}
	name := filepath.Base(fields[0])
	if (name == "sh" || name == "bash" || name == "zsh") && len(fields) > 2 && (fields[1] == "-lc" || fields[1] == "-c") {
		name = filepath.Base(strings.Trim(fields[2], "'\""))
	}
	switch name {
	case "rg", "grep", "find", "git-grep", "fd":
		return Searching
	case "cat", "head", "tail", "sed", "ls", "nl", "wc":
		return Reading
	}
	return UsingTool
}

type toolBlock struct {
	ToolUseID string `json:"tool_use_id"`
	ID        string `json:"id"`
	Type      string `json:"type"`
	Name      string `json:"name"`
}

type toolMetadata struct {
	Item struct {
		ID      string `json:"id"`
		Command string `json:"command"`
	} `json:"item"`
	Event struct {
		ContentBlock toolBlock `json:"content_block"`
	} `json:"event"`
	ToolName string `json:"tool_name"`

	Message struct {
		Content []toolBlock `json:"content"`
	} `json:"message"`
}

func (s *activityStream) observe(e event, raw []byte) {
	if s.onDetails == nil && s.onActivity == nil {
		return
	}
	switch s.details.ProviderID {
	case "codex":
		switch e.Type {
		case "item.started":
			var meta toolMetadata
			if json.Unmarshal(raw, &meta) != nil {
				meta = toolMetadata{}
			}
			switch e.Item.Type {
			case "command_execution":
				s.start(commandActivity(meta.Item.Command), meta.Item.ID)
			case "web_search":
				s.start(Searching, meta.Item.ID)
			case "mcp_tool_call", "dynamic_tool_call":
				s.start(UsingTool, meta.Item.ID)
			}
		case "item.completed":
			switch e.Item.Type {
			case "command_execution", "mcp_tool_call", "dynamic_tool_call", "web_search":
				var meta toolMetadata
				if json.Unmarshal(raw, &meta) == nil {
					s.finish(meta.Item.ID)
				} else {
					s.finish("")
				}
			}
		case "turn.completed", "turn.started", "thread.started":
			s.readDetails(raw)
		}
	case "claude":
		switch e.Type {
		case "system":
			if e.Subtype == "init" {
				s.readDetails(raw)
			}
		case "result", "rate_limit_event":
			if e.Type == "result" {
				s.finalReport = true
			}
			s.readDetails(raw)
		case "stream_event":
			if e.Event.Type == "message_start" || e.Event.Type == "message_delta" {
				s.readMessage(e, raw)
				return
			}
			var meta toolMetadata
			if e.Event.Type != "content_block_start" || json.Unmarshal(raw, &meta) != nil {
				return
			}
			if b := meta.Event.ContentBlock; b.Type == "tool_use" {
				s.start(claudeActivity(b.Name), b.ID)
			}
		case "tool_progress":
			var meta toolMetadata
			if json.Unmarshal(raw, &meta) == nil {
				s.change(claudeActivity(meta.ToolName))
			}
		case "assistant", "user":
			if e.Type == "assistant" {
				s.readMessage(e, raw)
			}
			var msg toolMetadata
			if json.Unmarshal(raw, &msg) == nil {
				for _, b := range msg.Message.Content {
					if e.Type == "assistant" && b.Type == "tool_use" {
						s.start(claudeActivity(b.Name), b.ID)
					}
					if e.Type == "user" && b.Type == "tool_result" {
						s.finish(b.ToolUseID)
					}
				}
			}
		}
	}
}
