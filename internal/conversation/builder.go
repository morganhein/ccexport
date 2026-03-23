package conversation

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/morganhein/ccexport/internal/claude"
)

// BuildOptions controls what gets included in the built conversation.
type BuildOptions struct {
	IncludeThinking bool
	LoadSubAgents   bool
	ClaudeDir       string // needed to find sub-agent files
	SessionID       string // needed to locate sub-agent directory
}

// AgentLoader resolves a sub-agent ID to its built Conversation.
// This indirection avoids a circular dependency with the claude package.
type AgentLoader func(agentID string) (*Conversation, error)

// Build transforms raw JSONL entries into a structured Conversation.
func Build(entries []claude.RawEntry, opts BuildOptions, loader AgentLoader) (*Conversation, error) {
	filtered := filterEntries(entries)
	if len(filtered) == 0 {
		return &Conversation{Stats: Stats{ToolCallsByName: map[string]int{}}}, nil
	}

	conv := &Conversation{
		SessionID: filtered[0].SessionID,
		CWD:       filtered[0].CWD,
		GitBranch: filtered[0].GitBranch,
		StartTime: filtered[0].Timestamp,
		EndTime:   filtered[len(filtered)-1].Timestamp,
		Stats:     Stats{ToolCallsByName: map[string]int{}},
	}

	turns := groupTurns(filtered, opts)
	if opts.LoadSubAgents && loader != nil {
		linkSubAgents(turns, loader)
	}
	conv.Turns = turns
	conv.Stats = computeStats(conv)

	return conv, nil
}

// filterEntries keeps only user and assistant entries, skipping meta and progress.
func filterEntries(entries []claude.RawEntry) []claude.RawEntry {
	var result []claude.RawEntry
	for _, e := range entries {
		if e.IsMeta {
			continue
		}
		if e.Type != "user" && e.Type != "assistant" {
			continue
		}
		if e.Message == nil {
			continue
		}
		result = append(result, e)
	}
	return result
}

// groupTurns organizes entries into turns. A new turn starts when a user
// entry has text content (not just tool_results from the previous round).
func groupTurns(entries []claude.RawEntry, opts BuildOptions) []Turn {
	var turns []Turn
	var current *Turn
	turnIndex := 0

	// Collect all tool_use IDs with their timestamps for duration calculation.
	// Also collect tool_results from user messages for matching.
	toolUseTimestamps := map[string]time.Time{}
	toolResults := map[string]ToolResult{}

	// First pass: extract all tool_results from user entries.
	for _, e := range entries {
		if e.Type == "user" {
			results := extractToolResults(e)
			for _, r := range results {
				r.DurationMs = 0 // set below
				toolResults[r.ToolUseID] = r
			}
		}
	}

	// Second pass: build turns.
	for _, e := range entries {
		if e.Type == "user" {
			userText := extractUserText(e)
			hasText := userText != ""

			if hasText {
				// Start a new turn.
				if current != nil {
					turns = append(turns, *current)
				}
				turnIndex++
				current = &Turn{
					Index:     turnIndex,
					Timestamp: e.Timestamp,
					UserMessage: &UserMessage{
						UUID:    e.UUID,
						Content: userText,
					},
				}
			}
			// If no text, this is a tool_result-only user entry — stays in current turn.
			continue
		}

		if e.Type == "assistant" {
			if current == nil {
				// Assistant message before any user message (e.g. system prompt response).
				turnIndex++
				current = &Turn{
					Index:     turnIndex,
					Timestamp: e.Timestamp,
				}
			}

			resp := buildResponse(e, opts)

			// Record tool_use timestamps and match results.
			for i, tc := range resp.ToolCalls {
				toolUseTimestamps[tc.ID] = e.Timestamp
				if r, ok := toolResults[tc.ID]; ok {
					// Calculate duration from tool_use timestamp to when result arrived.
					if ts, ok2 := toolUseTimestamps[tc.ID]; ok2 {
						for _, e2 := range entries {
							if e2.Type == "user" {
								results := extractToolResults(e2)
								for _, r2 := range results {
									if r2.ToolUseID == tc.ID {
										r.DurationMs = e2.Timestamp.Sub(ts).Milliseconds()
									}
								}
							}
						}
					}
					resp.ToolCalls[i].Result = &r
				}
			}

			current.Responses = append(current.Responses, resp)
		}
	}

	if current != nil {
		turns = append(turns, *current)
	}

	return turns
}

// buildResponse creates a Response from an assistant entry.
func buildResponse(e claude.RawEntry, opts BuildOptions) Response {
	resp := Response{
		UUID:      e.UUID,
		Timestamp: e.Timestamp,
	}

	if e.Message == nil {
		return resp
	}

	resp.Model = e.Message.Model
	resp.StopReason = e.Message.StopReason
	resp.Usage = e.Message.Usage

	switch c := e.Message.Content.(type) {
	case string:
		if c != "" {
			resp.Texts = append(resp.Texts, c)
		}
	case []any:
		for _, block := range c {
			m, ok := block.(map[string]any)
			if !ok {
				continue
			}
			blockType, _ := m["type"].(string)

			switch blockType {
			case "text":
				if t, ok := m["text"].(string); ok && t != "" {
					resp.Texts = append(resp.Texts, t)
				}
			case "thinking":
				if opts.IncludeThinking {
					if t, ok := m["thinking"].(string); ok && t != "" {
						resp.Thinking = append(resp.Thinking, t)
					}
				}
			case "tool_use":
				tc := ToolCall{
					ID:   getString(m, "id"),
					Name: getString(m, "name"),
				}
				if input, ok := m["input"]; ok {
					tc.Input = input
				}
				resp.ToolCalls = append(resp.ToolCalls, tc)
			}
		}
	}

	return resp
}

// extractUserText pulls the text content from a user entry.
// Returns empty string if the content is only tool_results.
func extractUserText(e claude.RawEntry) string {
	if e.Message == nil {
		return ""
	}

	switch c := e.Message.Content.(type) {
	case string:
		return c
	case []any:
		var texts []string
		hasOnlyToolResults := true
		for _, block := range c {
			m, ok := block.(map[string]any)
			if !ok {
				continue
			}
			blockType, _ := m["type"].(string)
			if blockType == "text" {
				if t, ok := m["text"].(string); ok && t != "" {
					texts = append(texts, t)
					hasOnlyToolResults = false
				}
			} else if blockType != "tool_result" {
				hasOnlyToolResults = false
			}
		}
		if hasOnlyToolResults {
			return ""
		}
		return strings.Join(texts, "\n")
	default:
		return fmt.Sprintf("%v", c)
	}
}

// extractToolResults pulls tool_result blocks from a user entry's content.
func extractToolResults(e claude.RawEntry) []ToolResult {
	if e.Message == nil {
		return nil
	}

	blocks, ok := e.Message.Content.([]any)
	if !ok {
		return nil
	}

	var results []ToolResult
	for _, block := range blocks {
		m, ok := block.(map[string]any)
		if !ok {
			continue
		}
		if getString(m, "type") != "tool_result" {
			continue
		}

		r := ToolResult{
			ToolUseID: getString(m, "tool_use_id"),
			Content:   flattenToolResultContent(m["content"]),
			IsError:   getBool(m, "is_error"),
		}
		results = append(results, r)
	}

	return results
}

// flattenToolResultContent converts tool_result content (string or []text blocks) to a single string.
func flattenToolResultContent(content any) string {
	switch c := content.(type) {
	case string:
		return c
	case []any:
		var parts []string
		for _, item := range c {
			if m, ok := item.(map[string]any); ok {
				if t, ok := m["text"].(string); ok {
					parts = append(parts, t)
				}
			}
		}
		return strings.Join(parts, "\n")
	default:
		if content == nil {
			return ""
		}
		return fmt.Sprintf("%v", content)
	}
}

var agentIDPattern = regexp.MustCompile(`agentId: ([a-f0-9]+)`)

// linkSubAgents finds Agent tool calls and loads their sub-conversations.
func linkSubAgents(turns []Turn, loader AgentLoader) {
	for i := range turns {
		for j := range turns[i].Responses {
			for k := range turns[i].Responses[j].ToolCalls {
				tc := &turns[i].Responses[j].ToolCalls[k]
				if tc.Name != "Agent" || tc.Result == nil {
					continue
				}

				// Extract agentId from the result content.
				matches := agentIDPattern.FindStringSubmatch(tc.Result.Content)
				if len(matches) < 2 {
					continue
				}
				agentID := matches[1]

				subConv, err := loader(agentID)
				if err != nil {
					continue // agent file may not exist
				}
				tc.SubAgent = subConv
			}
		}
	}
}

// computeStats aggregates metrics from the conversation.
func computeStats(conv *Conversation) Stats {
	s := Stats{
		TotalTurns:      len(conv.Turns),
		ToolCallsByName: map[string]int{},
	}

	if len(conv.Turns) > 0 {
		first := conv.Turns[0].Timestamp
		last := conv.Turns[len(conv.Turns)-1].Timestamp
		if len(conv.Turns[len(conv.Turns)-1].Responses) > 0 {
			lastResp := conv.Turns[len(conv.Turns)-1].Responses
			last = lastResp[len(lastResp)-1].Timestamp
		}
		s.DurationSec = last.Sub(first).Seconds()
	}

	for _, turn := range conv.Turns {
		for _, resp := range turn.Responses {
			if resp.Usage != nil {
				s.TotalUsage.InputTokens += resp.Usage.InputTokens
				s.TotalUsage.OutputTokens += resp.Usage.OutputTokens
				s.TotalUsage.CacheCreationInputTokens += resp.Usage.CacheCreationInputTokens
				s.TotalUsage.CacheReadInputTokens += resp.Usage.CacheReadInputTokens
			}

			for _, tc := range resp.ToolCalls {
				s.TotalToolCalls++
				s.ToolCallsByName[tc.Name]++

				if tc.Result != nil && tc.Result.IsError {
					s.FailedToolCalls++
				}
				if tc.SubAgent != nil {
					s.SubAgentCount++
				}
			}
		}
	}

	return s
}

func getString(m map[string]any, key string) string {
	v, _ := m[key].(string)
	return v
}

func getBool(m map[string]any, key string) bool {
	v, _ := m[key].(bool)
	return v
}
