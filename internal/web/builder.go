package web

import (
	"encoding/json"
	"time"

	"github.com/morganhein/ccexport/internal/claude"
	"github.com/morganhein/ccexport/internal/conversation"
)

// BuildOptions controls what gets included in the built conversation.
type BuildOptions struct {
	IncludeThinking bool
}

// Build converts a ChatData into the shared Conversation model.
func Build(chat *ChatData, opts BuildOptions) (*conversation.Conversation, error) {
	messages := ResolveCurrentBranch(chat)
	if len(messages) == 0 {
		return &conversation.Conversation{Stats: conversation.Stats{ToolCallsByName: map[string]int{}}}, nil
	}

	model := ""
	if chat.Model != nil {
		model = *chat.Model
	}

	conv := &conversation.Conversation{
		SessionID: chat.UUID,
		Project:   chat.Name,
		Stats:     conversation.Stats{ToolCallsByName: map[string]int{}},
	}

	// Parse timestamps for start/end.
	if t, err := time.Parse(time.RFC3339Nano, chat.CreatedAt); err == nil {
		conv.StartTime = t
	}
	if t, err := time.Parse(time.RFC3339Nano, chat.UpdatedAt); err == nil {
		conv.EndTime = t
	}

	var turns []conversation.Turn
	var current *conversation.Turn
	turnIndex := 0

	for _, msg := range messages {
		msgTime, _ := time.Parse(time.RFC3339Nano, msg.CreatedAt)

		if msg.Sender == "human" {
			if current != nil {
				turns = append(turns, *current)
			}
			turnIndex++
			current = &conversation.Turn{
				Index:     turnIndex,
				Timestamp: msgTime,
				UserMessage: &conversation.UserMessage{
					UUID:    msg.UUID,
					Content: msg.Text,
				},
			}
			continue
		}

		if msg.Sender == "assistant" {
			if current == nil {
				turnIndex++
				current = &conversation.Turn{
					Index:     turnIndex,
					Timestamp: msgTime,
				}
			}

			resp := buildWebResponse(msg, model, opts)
			current.Responses = append(current.Responses, resp)
		}
	}

	if current != nil {
		turns = append(turns, *current)
	}

	conv.Turns = turns
	conv.Stats = computeWebStats(conv)

	return conv, nil
}

func buildWebResponse(msg ChatMessage, model string, opts BuildOptions) conversation.Response {
	msgTime, _ := time.Parse(time.RFC3339Nano, msg.CreatedAt)

	resp := conversation.Response{
		UUID:      msg.UUID,
		Timestamp: msgTime,
		Model:     model,
	}

	for _, item := range msg.Content {
		switch item.Type {
		case "text":
			if item.Text != "" {
				resp.Texts = append(resp.Texts, item.Text)
			}
		case "thinking":
			if opts.IncludeThinking && item.Text != "" {
				resp.Thinking = append(resp.Thinking, item.Text)
			}
		case "tool_use":
			artifact := parseArtifact(item)
			if artifact != nil {
				resp.Artifacts = append(resp.Artifacts, *artifact)
			}
		}
	}

	return resp
}

func parseArtifact(item ContentItem) *conversation.Artifact {
	if len(item.Input) == 0 {
		return nil
	}

	var input ArtifactInput
	if err := json.Unmarshal(item.Input, &input); err != nil {
		return nil
	}

	return &conversation.Artifact{
		ID:       input.ID,
		Title:    input.Title,
		Content:  input.Content,
		Type:     input.Type,
		Language: input.Language,
	}
}

func computeWebStats(conv *conversation.Conversation) conversation.Stats {
	s := conversation.Stats{
		TotalTurns:      len(conv.Turns),
		ToolCallsByName: map[string]int{},
		TotalUsage:      claude.Usage{},
	}

	if len(conv.Turns) > 0 {
		first := conv.Turns[0].Timestamp
		last := conv.Turns[len(conv.Turns)-1].Timestamp
		if lastResps := conv.Turns[len(conv.Turns)-1].Responses; len(lastResps) > 0 {
			last = lastResps[len(lastResps)-1].Timestamp
		}
		s.DurationSec = last.Sub(first).Seconds()
	}

	for _, turn := range conv.Turns {
		for _, resp := range turn.Responses {
			// Count artifacts as a pseudo-tool for the histogram.
			for range resp.Artifacts {
				s.TotalToolCalls++
				s.ToolCallsByName["Artifact"]++
			}
		}
	}

	return s
}
