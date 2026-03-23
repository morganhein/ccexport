package export

import (
	"bytes"
	"testing"
	"time"

	"github.com/morganhein/ccexport/internal/conversation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func buildTestConversation() *conversation.Conversation {
	now := time.Date(2026, 3, 20, 10, 0, 0, 0, time.UTC)
	return &conversation.Conversation{
		SessionID: "test-session-123",
		Project:   "my-project",
		StartTime: now,
		EndTime:   now.Add(5 * time.Minute),
		Turns: []conversation.Turn{
			{
				Index:     1,
				Timestamp: now,
				UserMessage: &conversation.UserMessage{UUID: "u1", Content: "help me"},
				Responses: []conversation.Response{
					{
						UUID: "a1", Timestamp: now.Add(time.Second),
						Model: "claude-opus-4-6",
						Texts: []string{"Sure, I can help."},
						ToolCalls: []conversation.ToolCall{
							{
								ID: "tc1", Name: "Bash",
								Input: map[string]any{"command": "ls"},
								Result: &conversation.ToolResult{
									ToolUseID: "tc1", Content: "file1.txt\nfile2.txt", IsError: false,
								},
							},
							{
								ID: "tc2", Name: "Bash",
								Input: map[string]any{"command": "cat missing"},
								Result: &conversation.ToolResult{
									ToolUseID: "tc2", Content: "No such file", IsError: true,
								},
							},
						},
						Artifacts: []conversation.Artifact{
							{
								ID: "art1", Title: "My Script",
								Content: "print('hello')", Type: "code", Language: "python",
							},
						},
					},
				},
			},
		},
		Stats: conversation.Stats{
			TotalTurns:      1,
			TotalToolCalls:  2,
			FailedToolCalls: 1,
			ToolCallsByName: map[string]int{"Bash": 2},
		},
	}
}

func TestMarkdownExport_ContainsHeader(t *testing.T) {
	conv := buildTestConversation()
	var buf bytes.Buffer
	exporter := &MarkdownExporter{}
	err := exporter.Export(conv, &buf)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "# Session: test-session-123")
	assert.Contains(t, output, "my-project")
	assert.Contains(t, output, "| Turns | 1 |")
	assert.Contains(t, output, "2 (1 failed)")
}

func TestMarkdownExport_ToolCallError(t *testing.T) {
	conv := buildTestConversation()
	var buf bytes.Buffer
	exporter := &MarkdownExporter{}
	err := exporter.Export(conv, &buf)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "### Tool: Bash\n")   // successful call
	assert.Contains(t, output, "### Tool: Bash — ERROR") // failed call
}

func TestMarkdownExport_Artifacts(t *testing.T) {
	conv := buildTestConversation()
	var buf bytes.Buffer
	exporter := &MarkdownExporter{}
	err := exporter.Export(conv, &buf)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "### Artifact: My Script")
	assert.Contains(t, output, "```python")
	assert.Contains(t, output, "print('hello')")
}

func TestMarkdownExport_SkipsEmptyResponses(t *testing.T) {
	now := time.Date(2026, 3, 20, 10, 0, 0, 0, time.UTC)
	conv := &conversation.Conversation{
		SessionID: "test",
		StartTime: now,
		EndTime:   now,
		Turns: []conversation.Turn{
			{
				Index: 1, Timestamp: now,
				UserMessage: &conversation.UserMessage{UUID: "u1", Content: "hi"},
				Responses: []conversation.Response{
					{UUID: "empty", Timestamp: now}, // no texts, thinking, tools, or artifacts
					{UUID: "real", Timestamp: now, Texts: []string{"hello"}},
				},
			},
		},
		Stats: conversation.Stats{TotalTurns: 1, ToolCallsByName: map[string]int{}},
	}

	var buf bytes.Buffer
	exporter := &MarkdownExporter{}
	err := exporter.Export(conv, &buf)
	require.NoError(t, err)

	output := buf.String()
	// Should only have one "Assistant" line, not two.
	count := 0
	for i := 0; i < len(output)-9; i++ {
		if output[i:i+9] == "Assistant" {
			count++
		}
	}
	assert.Equal(t, 1, count, "expected exactly 1 Assistant line, got %d", count)
}
