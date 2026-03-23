package claude

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

// ParseFile reads a JSONL file and returns all history entries.
// Malformed lines are skipped gracefully.
func ParseFile(path string) ([]RawEntry, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	var entries []RawEntry
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1024*1024), 10*1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var entry RawEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			continue
		}
		entries = append(entries, entry)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan file: %w", err)
	}

	return entries, nil
}

// ReadAgentMeta reads a sub-agent's .meta.json file.
func ReadAgentMeta(path string) (*AgentMeta, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var meta AgentMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return nil, fmt.Errorf("parse agent meta: %w", err)
	}

	return &meta, nil
}
