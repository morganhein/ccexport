package export

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/morganhein/ccexport/internal/conversation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJSONExport_RoundTrip(t *testing.T) {
	now := time.Date(2026, 3, 20, 10, 0, 0, 0, time.UTC)

	original := &conversation.Conversation{
		SessionID: "test-session",
		Project:   "test-project",
		StartTime: now,
		EndTime:   now.Add(5 * time.Minute),
		Turns: []conversation.Turn{
			{
				Index:     1,
				Timestamp: now,
				UserMessage: &conversation.UserMessage{
					UUID:    "u1",
					Content: "hello",
				},
				Responses: []conversation.Response{
					{
						UUID:      "a1",
						Timestamp: now.Add(time.Second),
						Model:     "claude-sonnet-4-5-20250514",
						Texts:     []string{"Hi there!"},
					},
				},
			},
		},
		Stats: conversation.Stats{
			TotalTurns:      1,
			ToolCallsByName: map[string]int{},
		},
	}

	var buf bytes.Buffer
	exporter := &JSONExporter{}
	err := exporter.Export(original, &buf)
	require.NoError(t, err)

	var decoded conversation.Conversation
	err = json.Unmarshal(buf.Bytes(), &decoded)
	require.NoError(t, err)

	assert.Equal(t, original.SessionID, decoded.SessionID)
	assert.Equal(t, original.Project, decoded.Project)
	require.Len(t, decoded.Turns, 1)
	assert.Equal(t, "hello", decoded.Turns[0].UserMessage.Content)
	assert.Equal(t, "Hi there!", decoded.Turns[0].Responses[0].Texts[0])
}
