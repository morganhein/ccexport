// Package conversation provides the rich intermediate model for exported conversations.
package conversation

import (
	"time"

	"github.com/morganhein/ccexport/internal/claude"
)

// Conversation is the top-level export structure.
type Conversation struct {
	SessionID string    `json:"session_id"`
	Project   string    `json:"project,omitempty"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	GitBranch string    `json:"git_branch,omitempty"`
	CWD       string    `json:"cwd,omitempty"`
	Turns     []Turn    `json:"turns"`
	Stats     Stats     `json:"stats"`
}

// Turn represents one user→assistant exchange, potentially with multiple
// assistant responses and tool call rounds.
type Turn struct {
	Index       int          `json:"index"`
	Timestamp   time.Time    `json:"timestamp"`
	UserMessage *UserMessage `json:"user_message,omitempty"`
	Responses   []Response   `json:"responses"`
}

// UserMessage is the human input that initiates a turn.
type UserMessage struct {
	UUID    string `json:"uuid"`
	Content string `json:"content"`
}

// Response is a single assistant message.
type Response struct {
	UUID       string        `json:"uuid"`
	Timestamp  time.Time     `json:"timestamp"`
	Model      string        `json:"model,omitempty"`
	Texts      []string      `json:"texts,omitempty"`
	Thinking   []string      `json:"thinking,omitempty"`
	ToolCalls  []ToolCall    `json:"tool_calls,omitempty"`
	Artifacts  []Artifact    `json:"artifacts,omitempty"`
	Usage      *claude.Usage `json:"usage,omitempty"`
	StopReason string        `json:"stop_reason,omitempty"`
}

// Artifact represents a claude.ai artifact (code, document, etc.).
type Artifact struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Content  string `json:"content"`
	Type     string `json:"type"`
	Language string `json:"language,omitempty"`
}

// ToolCall represents a tool invocation and its result.
type ToolCall struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Input    any           `json:"input"`
	Result   *ToolResult   `json:"result,omitempty"`
	SubAgent *Conversation `json:"sub_agent,omitempty"`
}

// ToolResult captures the outcome of a tool invocation.
type ToolResult struct {
	ToolUseID  string `json:"tool_use_id"`
	Content    string `json:"content"`
	IsError    bool   `json:"is_error"`
	DurationMs int64  `json:"duration_ms,omitempty"`
}

// Stats provides conversation-level aggregates.
type Stats struct {
	TotalTurns      int            `json:"total_turns"`
	TotalToolCalls  int            `json:"total_tool_calls"`
	FailedToolCalls int            `json:"failed_tool_calls"`
	SubAgentCount   int            `json:"sub_agent_count"`
	TotalUsage      claude.Usage   `json:"total_usage"`
	ToolCallsByName map[string]int `json:"tool_calls_by_name"`
	DurationSec     float64        `json:"duration_sec"`
}
