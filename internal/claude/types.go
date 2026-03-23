// Package claude implements Claude Code conversation history parsing.
package claude

import "time"

// RawEntry represents a single line from a Claude Code .jsonl history file.
type RawEntry struct {
	Type        string       `json:"type"`       // "user", "assistant", "progress", etc.
	UUID        string       `json:"uuid"`
	ParentUUID  *string      `json:"parentUuid"`
	SessionID   string       `json:"sessionId"`
	Timestamp   time.Time    `json:"timestamp"`
	Message     *RawMessage  `json:"message,omitempty"`
	IsMeta      bool         `json:"isMeta"`
	IsSidechain bool         `json:"isSidechain"`
	CWD         string       `json:"cwd,omitempty"`
	GitBranch   string       `json:"gitBranch,omitempty"`
	Version     string       `json:"version,omitempty"`
}

// RawMessage wraps the role and content of a message.
type RawMessage struct {
	Role       string `json:"role"`              // "user" or "assistant"
	Content    any    `json:"content"`            // string OR []ContentBlock
	Model      string `json:"model,omitempty"`
	StopReason string `json:"stop_reason,omitempty"`
	Usage      *Usage `json:"usage,omitempty"`
}

// Usage tracks token consumption from the API response.
type Usage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
}

// AgentMeta holds metadata from a sub-agent's .meta.json file.
type AgentMeta struct {
	AgentType   string `json:"agentType"`
	Description string `json:"description"`
}
