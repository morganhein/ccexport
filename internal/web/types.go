// Package web implements parsing for claude.ai web conversation exports.
package web

import "encoding/json"

// ChatData represents a conversation from the claude.ai API.
type ChatData struct {
	UUID                   string        `json:"uuid"`
	Name                   string        `json:"name"`
	CreatedAt              string        `json:"created_at"`
	UpdatedAt              string        `json:"updated_at"`
	Model                  *string       `json:"model"`
	CurrentLeafMessageUUID string        `json:"current_leaf_message_uuid"`
	ChatMessages           []ChatMessage `json:"chat_messages"`
}

// ChatMessage represents a single message in a claude.ai conversation.
type ChatMessage struct {
	UUID              string        `json:"uuid"`
	Index             int           `json:"index"`
	Sender            string        `json:"sender"` // "human" or "assistant"
	CreatedAt         string        `json:"created_at"`
	UpdatedAt         string        `json:"updated_at"`
	Text              string        `json:"text"`
	Content           []ContentItem `json:"content"`
	ParentMessageUUID *string       `json:"parent_message_uuid"`
	Truncated         bool          `json:"truncated"`
}

// ContentItem represents a content block within a message.
type ContentItem struct {
	Type           string          `json:"type"` // "text", "tool_use", "thinking"
	Text           string          `json:"text,omitempty"`
	Name           string          `json:"name,omitempty"`
	Input          json.RawMessage `json:"input,omitempty"`
	DisplayContent *DisplayContent `json:"display_content,omitempty"`
}

// DisplayContent holds the rendered display for tool_use (artifact) blocks.
type DisplayContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ArtifactInput holds the parsed input for a tool_use artifact block.
type ArtifactInput struct {
	ID         string `json:"id"`
	Identifier string `json:"identifier"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	Type       string `json:"type"`
	Language   string `json:"language"`
}
