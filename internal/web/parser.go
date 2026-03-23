package web

import (
	"encoding/json"
	"fmt"
	"os"
)

// ParseFile reads a claude.ai conversation JSON file.
// Handles both a single ChatData object and an array of ChatData objects.
func ParseFile(path string) ([]ChatData, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	return ParseData(data)
}

// ParseData parses claude.ai conversation JSON from raw bytes.
// Handles both a single ChatData object and an array of ChatData objects.
func ParseData(data []byte) ([]ChatData, error) {
	// Try array first.
	var chats []ChatData
	if err := json.Unmarshal(data, &chats); err == nil && len(chats) > 0 {
		return chats, nil
	}

	// Try single object.
	var chat ChatData
	if err := json.Unmarshal(data, &chat); err != nil {
		return nil, fmt.Errorf("parse conversation JSON: %w", err)
	}

	if chat.UUID == "" {
		return nil, fmt.Errorf("parsed object has no uuid — not a valid conversation")
	}

	return []ChatData{chat}, nil
}
