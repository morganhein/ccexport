package web

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseFile(t *testing.T) {
	path := filepath.Join("testdata", "conversation.json")
	chats, err := ParseFile(path)
	require.NoError(t, err)
	require.Len(t, chats, 1)

	chat := chats[0]
	assert.Equal(t, "conv-001", chat.UUID)
	assert.Equal(t, "Test Conversation", chat.Name)
	assert.Equal(t, "msg-004", chat.CurrentLeafMessageUUID)
	assert.Len(t, chat.ChatMessages, 6) // 4 active + 2 branch
	assert.NotNil(t, chat.Model)
	assert.Equal(t, "claude-sonnet-4-5-20250514", *chat.Model)
}

func TestParseFile_Minimal(t *testing.T) {
	path := filepath.Join("testdata", "conversation_minimal.json")
	chats, err := ParseFile(path)
	require.NoError(t, err)
	require.Len(t, chats, 1)

	chat := chats[0]
	assert.Equal(t, "conv-minimal", chat.UUID)
	assert.Nil(t, chat.Model)
	assert.Len(t, chat.ChatMessages, 2)
}

func TestParseData_Array(t *testing.T) {
	data := []byte(`[{"uuid": "c1", "name": "First", "chat_messages": []}, {"uuid": "c2", "name": "Second", "chat_messages": []}]`)
	chats, err := ParseData(data)
	require.NoError(t, err)
	assert.Len(t, chats, 2)
	assert.Equal(t, "c1", chats[0].UUID)
	assert.Equal(t, "c2", chats[1].UUID)
}

func TestParseData_SingleObject(t *testing.T) {
	data := []byte(`{"uuid": "c1", "name": "Only", "chat_messages": []}`)
	chats, err := ParseData(data)
	require.NoError(t, err)
	assert.Len(t, chats, 1)
	assert.Equal(t, "c1", chats[0].UUID)
}

func TestParseFile_InvalidJSON(t *testing.T) {
	f, err := os.CreateTemp("", "bad-*.json")
	require.NoError(t, err)
	defer os.Remove(f.Name())

	_, err = f.WriteString("not valid json {{{")
	require.NoError(t, err)
	f.Close()

	_, err = ParseFile(f.Name())
	assert.Error(t, err)
}

func TestParseFile_NotFound(t *testing.T) {
	_, err := ParseFile("testdata/nonexistent.json")
	assert.Error(t, err)
}
