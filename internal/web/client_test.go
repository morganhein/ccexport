package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFetchConversation(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("testdata", "conversation_minimal.json"))
	require.NoError(t, err)

	var capturedPath string
	var capturedCookie string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		capturedCookie = r.Header.Get("Cookie")
		w.Header().Set("Content-Type", "application/json")
		w.Write(fixture)
	}))
	defer server.Close()

	client := &Client{
		SessionKey: "sk-ant-sid01-test",
		OrgID:      "org-123",
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}

	chat, err := client.FetchConversation("conv-minimal")
	require.NoError(t, err)

	assert.Equal(t, "conv-minimal", chat.UUID)
	assert.Equal(t, "Minimal Chat", chat.Name)
	assert.Contains(t, capturedPath, "/api/organizations/org-123/chat_conversations/conv-minimal")
	assert.Equal(t, "sessionKey=sk-ant-sid01-test", capturedCookie)
}

func TestFetchConversation_AuthError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error": "unauthorized"}`))
	}))
	defer server.Close()

	client := &Client{
		SessionKey: "expired-key",
		OrgID:      "org-123",
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}

	_, err := client.FetchConversation("conv-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "authentication failed")
}

func TestFetchConversation_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error": "not found"}`))
	}))
	defer server.Close()

	client := &Client{
		SessionKey: "sk-ant-sid01-test",
		OrgID:      "org-123",
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}

	_, err := client.FetchConversation("nonexistent")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}
