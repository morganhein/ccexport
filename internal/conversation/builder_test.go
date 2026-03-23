package conversation

import (
	"testing"
	"time"

	"github.com/morganhein/ccexport/internal/claude"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuild_ToolCallMatching(t *testing.T) {
	now := time.Now()
	later := now.Add(5 * time.Second)

	entries := []claude.RawEntry{
		{
			Type: "user", UUID: "u1", Timestamp: now,
			Message: &claude.RawMessage{Role: "user", Content: "do something"},
		},
		{
			Type: "assistant", UUID: "a1", Timestamp: now.Add(time.Second),
			Message: &claude.RawMessage{
				Role: "assistant",
				Content: []any{
					map[string]any{"type": "text", "text": "I'll read that file."},
					map[string]any{"type": "tool_use", "id": "toolu_001", "name": "Read", "input": map[string]any{"file_path": "/tmp/test"}},
				},
			},
		},
		{
			Type: "user", UUID: "u2", Timestamp: later,
			Message: &claude.RawMessage{
				Role: "user",
				Content: []any{
					map[string]any{
						"type":        "tool_result",
						"tool_use_id": "toolu_001",
						"content":     "file contents here",
						"is_error":    false,
					},
				},
			},
		},
	}

	conv, err := Build(entries, BuildOptions{IncludeThinking: true}, nil)
	require.NoError(t, err)

	require.Len(t, conv.Turns, 1)
	require.Len(t, conv.Turns[0].Responses, 1)
	require.Len(t, conv.Turns[0].Responses[0].ToolCalls, 1)

	tc := conv.Turns[0].Responses[0].ToolCalls[0]
	assert.Equal(t, "toolu_001", tc.ID)
	assert.Equal(t, "Read", tc.Name)
	require.NotNil(t, tc.Result)
	assert.Equal(t, "file contents here", tc.Result.Content)
	assert.False(t, tc.Result.IsError)
}

func TestBuild_EmptyEntries(t *testing.T) {
	conv, err := Build(nil, BuildOptions{}, nil)
	require.NoError(t, err)
	assert.Empty(t, conv.Turns)
	assert.NotNil(t, conv.Stats.ToolCallsByName)
}

func TestBuild_MetaEntriesSkipped(t *testing.T) {
	now := time.Now()
	entries := []claude.RawEntry{
		{Type: "user", UUID: "u1", Timestamp: now, IsMeta: true,
			Message: &claude.RawMessage{Role: "user", Content: "metadata"}},
		{Type: "progress", UUID: "p1", Timestamp: now},
		{Type: "user", UUID: "u2", Timestamp: now,
			Message: &claude.RawMessage{Role: "user", Content: "real message"}},
		{Type: "assistant", UUID: "a1", Timestamp: now.Add(time.Second),
			Message: &claude.RawMessage{Role: "assistant", Content: "response"}},
	}

	conv, err := Build(entries, BuildOptions{}, nil)
	require.NoError(t, err)
	require.Len(t, conv.Turns, 1)
	assert.Equal(t, "real message", conv.Turns[0].UserMessage.Content)
}

func TestBuild_TokenAggregation(t *testing.T) {
	now := time.Now()
	entries := []claude.RawEntry{
		{Type: "user", UUID: "u1", Timestamp: now,
			Message: &claude.RawMessage{Role: "user", Content: "hello"}},
		{Type: "assistant", UUID: "a1", Timestamp: now.Add(time.Second),
			Message: &claude.RawMessage{
				Role:    "assistant",
				Content: "response 1",
				Usage:   &claude.Usage{InputTokens: 100, OutputTokens: 50},
			}},
		{Type: "assistant", UUID: "a2", Timestamp: now.Add(2 * time.Second),
			Message: &claude.RawMessage{
				Role:    "assistant",
				Content: "response 2",
				Usage:   &claude.Usage{InputTokens: 200, OutputTokens: 75},
			}},
	}

	conv, err := Build(entries, BuildOptions{}, nil)
	require.NoError(t, err)

	assert.Equal(t, 300, conv.Stats.TotalUsage.InputTokens)
	assert.Equal(t, 125, conv.Stats.TotalUsage.OutputTokens)
}

func TestBuild_ErrorToolCall(t *testing.T) {
	now := time.Now()
	entries := []claude.RawEntry{
		{Type: "user", UUID: "u1", Timestamp: now,
			Message: &claude.RawMessage{Role: "user", Content: "run something"}},
		{Type: "assistant", UUID: "a1", Timestamp: now.Add(time.Second),
			Message: &claude.RawMessage{
				Role: "assistant",
				Content: []any{
					map[string]any{"type": "tool_use", "id": "toolu_err", "name": "Bash", "input": map[string]any{"command": "false"}},
				},
			}},
		{Type: "user", UUID: "u2", Timestamp: now.Add(2 * time.Second),
			Message: &claude.RawMessage{
				Role: "user",
				Content: []any{
					map[string]any{"type": "tool_result", "tool_use_id": "toolu_err", "content": "exit code 1", "is_error": true},
				},
			}},
	}

	conv, err := Build(entries, BuildOptions{}, nil)
	require.NoError(t, err)

	assert.Equal(t, 1, conv.Stats.FailedToolCalls)
	tc := conv.Turns[0].Responses[0].ToolCalls[0]
	require.NotNil(t, tc.Result)
	assert.True(t, tc.Result.IsError)
}
