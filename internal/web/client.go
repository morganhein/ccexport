package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Client fetches conversations from the claude.ai API.
type Client struct {
	SessionKey string
	OrgID      string
	BaseURL    string // defaults to "https://claude.ai" if empty
	HTTPClient *http.Client
}

// NewClient creates a client with the given credentials.
func NewClient(sessionKey, orgID string) *Client {
	return &Client{
		SessionKey: sessionKey,
		OrgID:      orgID,
		HTTPClient: http.DefaultClient,
	}
}

func (c *Client) baseURL() string {
	if c.BaseURL != "" {
		return c.BaseURL
	}
	return "https://claude.ai"
}

// FetchConversation retrieves a single conversation by ID from the claude.ai API.
func (c *Client) FetchConversation(conversationID string) (*ChatData, error) {
	url := fmt.Sprintf("%s/api/organizations/%s/chat_conversations/%s?tree=True&rendering_mode=messages&render_all_tools=true",
		c.baseURL(), c.OrgID, conversationID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Cookie", "sessionKey="+c.SessionKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch conversation: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	switch resp.StatusCode {
	case http.StatusOK:
		// success
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, fmt.Errorf("authentication failed (HTTP %d) — session key may be expired; run 'ccexport auth' to reconfigure", resp.StatusCode)
	case http.StatusNotFound:
		return nil, fmt.Errorf("conversation %s not found (HTTP 404) — check the conversation UUID and org ID", conversationID)
	default:
		return nil, fmt.Errorf("unexpected response (HTTP %d): %s", resp.StatusCode, truncate(string(body), 200))
	}

	var chat ChatData
	if err := json.Unmarshal(body, &chat); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	return &chat, nil
}

// FetchOrganizations retrieves the list of organizations for the authenticated user.
func (c *Client) FetchOrganizations() ([]Organization, error) {
	url := c.baseURL() + "/api/organizations"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Cookie", "sessionKey="+c.SessionKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch organizations: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch organizations (HTTP %d) — session key may be invalid", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var orgs []Organization
	if err := json.Unmarshal(body, &orgs); err != nil {
		return nil, fmt.Errorf("parse organizations: %w", err)
	}

	return orgs, nil
}

// Organization represents a claude.ai organization.
type Organization struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
