package web

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveCurrentBranch(t *testing.T) {
	parent := "msg-001"
	parentBranch := "msg-001"

	chat := &ChatData{
		CurrentLeafMessageUUID: "msg-004",
		ChatMessages: []ChatMessage{
			{UUID: "msg-001", Index: 0, Sender: "human", ParentMessageUUID: nil},
			{UUID: "msg-002", Index: 1, Sender: "assistant", ParentMessageUUID: &parent},
			{UUID: "msg-003", Index: 2, Sender: "human", ParentMessageUUID: strPtr("msg-002")},
			{UUID: "msg-004", Index: 3, Sender: "assistant", ParentMessageUUID: strPtr("msg-003")},
			// Branch off msg-001 — should be excluded.
			{UUID: "msg-branch-001", Index: 4, Sender: "human", ParentMessageUUID: &parentBranch},
			{UUID: "msg-branch-002", Index: 5, Sender: "assistant", ParentMessageUUID: strPtr("msg-branch-001")},
		},
	}

	branch := ResolveCurrentBranch(chat)
	require.Len(t, branch, 4)
	assert.Equal(t, "msg-001", branch[0].UUID)
	assert.Equal(t, "msg-002", branch[1].UUID)
	assert.Equal(t, "msg-003", branch[2].UUID)
	assert.Equal(t, "msg-004", branch[3].UUID)
}

func TestResolveCurrentBranch_NoBranches(t *testing.T) {
	chat := &ChatData{
		CurrentLeafMessageUUID: "msg-002",
		ChatMessages: []ChatMessage{
			{UUID: "msg-001", Index: 0, Sender: "human", ParentMessageUUID: nil},
			{UUID: "msg-002", Index: 1, Sender: "assistant", ParentMessageUUID: strPtr("msg-001")},
		},
	}

	branch := ResolveCurrentBranch(chat)
	require.Len(t, branch, 2)
	assert.Equal(t, "msg-001", branch[0].UUID)
	assert.Equal(t, "msg-002", branch[1].UUID)
}

func TestResolveCurrentBranch_NoLeaf(t *testing.T) {
	chat := &ChatData{
		CurrentLeafMessageUUID: "",
		ChatMessages: []ChatMessage{
			{UUID: "msg-002", Index: 1, Sender: "assistant"},
			{UUID: "msg-001", Index: 0, Sender: "human"},
		},
	}

	branch := ResolveCurrentBranch(chat)
	require.Len(t, branch, 2)
	// Should be sorted by index.
	assert.Equal(t, "msg-001", branch[0].UUID)
	assert.Equal(t, "msg-002", branch[1].UUID)
}

func TestResolveCurrentBranch_Empty(t *testing.T) {
	chat := &ChatData{ChatMessages: nil}
	branch := ResolveCurrentBranch(chat)
	assert.Nil(t, branch)
}

func strPtr(s string) *string {
	return &s
}
