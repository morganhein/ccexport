package web

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuild_TurnGrouping(t *testing.T) {
	chats, err := ParseFile(filepath.Join("testdata", "conversation.json"))
	require.NoError(t, err)

	conv, err := Build(&chats[0], BuildOptions{IncludeThinking: false})
	require.NoError(t, err)

	// Active branch has 2 human messages → 2 turns.
	assert.Equal(t, 2, len(conv.Turns))
	assert.Equal(t, "Write a hello world in Python", conv.Turns[0].UserMessage.Content)
	assert.Equal(t, "Now make it a function", conv.Turns[1].UserMessage.Content)
}

func TestBuild_ContentBlocks(t *testing.T) {
	chats, err := ParseFile(filepath.Join("testdata", "conversation.json"))
	require.NoError(t, err)

	conv, err := Build(&chats[0], BuildOptions{IncludeThinking: true})
	require.NoError(t, err)

	// First assistant response should have text, thinking, and an artifact.
	resp := conv.Turns[0].Responses[0]
	assert.Contains(t, resp.Texts, "Here's a simple hello world in Python:")
	assert.Contains(t, resp.Thinking, "The user wants a simple Python hello world program.")
	require.Len(t, resp.Artifacts, 1)
	assert.Equal(t, "Hello World", resp.Artifacts[0].Title)
	assert.Equal(t, "python", resp.Artifacts[0].Language)
	assert.Equal(t, `print("Hello, World!")`, resp.Artifacts[0].Content)
}

func TestBuild_ContentBlocks_NoThinking(t *testing.T) {
	chats, err := ParseFile(filepath.Join("testdata", "conversation.json"))
	require.NoError(t, err)

	conv, err := Build(&chats[0], BuildOptions{IncludeThinking: false})
	require.NoError(t, err)

	resp := conv.Turns[0].Responses[0]
	assert.Empty(t, resp.Thinking)
	// Text and artifacts should still be present.
	assert.NotEmpty(t, resp.Texts)
	assert.NotEmpty(t, resp.Artifacts)
}

func TestBuild_Stats(t *testing.T) {
	chats, err := ParseFile(filepath.Join("testdata", "conversation.json"))
	require.NoError(t, err)

	conv, err := Build(&chats[0], BuildOptions{IncludeThinking: false})
	require.NoError(t, err)

	assert.Equal(t, 2, conv.Stats.TotalTurns)
	assert.Equal(t, 2, conv.Stats.TotalToolCalls) // 2 artifacts
	assert.Equal(t, 2, conv.Stats.ToolCallsByName["Artifact"])
	assert.Equal(t, "conv-001", conv.SessionID)
	assert.Equal(t, "Test Conversation", conv.Project)
}

func TestBuild_Model(t *testing.T) {
	chats, err := ParseFile(filepath.Join("testdata", "conversation.json"))
	require.NoError(t, err)

	conv, err := Build(&chats[0], BuildOptions{})
	require.NoError(t, err)

	// Model should be set on all assistant responses.
	for _, turn := range conv.Turns {
		for _, resp := range turn.Responses {
			assert.Equal(t, "claude-sonnet-4-5-20250514", resp.Model)
		}
	}
}

func TestBuild_NullModel(t *testing.T) {
	chats, err := ParseFile(filepath.Join("testdata", "conversation_minimal.json"))
	require.NoError(t, err)

	conv, err := Build(&chats[0], BuildOptions{})
	require.NoError(t, err)

	// Model should be empty when null in source.
	assert.Equal(t, "", conv.Turns[0].Responses[0].Model)
}

func TestBuild_BranchExclusion(t *testing.T) {
	chats, err := ParseFile(filepath.Join("testdata", "conversation.json"))
	require.NoError(t, err)

	conv, err := Build(&chats[0], BuildOptions{})
	require.NoError(t, err)

	// Abandoned branch messages should not appear anywhere.
	convJSON, _ := json.Marshal(conv)
	assert.NotContains(t, string(convJSON), "abandoned branch")
}
