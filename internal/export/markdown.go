package export

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/morganhein/ccexport/internal/conversation"
)

// MarkdownExporter writes conversations as Markdown optimized for AI consumption.
type MarkdownExporter struct {
	AgentsInline bool // render sub-agents inline instead of at end
}

func (e *MarkdownExporter) Export(conv *conversation.Conversation, w io.Writer) error {
	b := &strings.Builder{}

	e.writeHeader(b, conv)
	e.writeStats(b, conv)

	// Collect sub-agents for end-of-document rendering.
	var subAgents []subAgentRef

	for _, turn := range conv.Turns {
		e.writeTurn(b, &turn, &subAgents)
	}

	if !e.AgentsInline && len(subAgents) > 0 {
		e.writeSubAgentSections(b, subAgents)
	}

	_, err := io.WriteString(w, b.String())
	return err
}

type subAgentRef struct {
	agentID string
	conv    *conversation.Conversation
	name    string // tool call name/description
}

func (e *MarkdownExporter) writeHeader(b *strings.Builder, conv *conversation.Conversation) {
	fmt.Fprintf(b, "# Session: %s\n\n", conv.SessionID)

	b.WriteString("| Field | Value |\n")
	b.WriteString("|-------|-------|\n")

	if conv.Project != "" {
		fmt.Fprintf(b, "| Project | %s |\n", conv.Project)
	}
	if conv.CWD != "" {
		fmt.Fprintf(b, "| Working Directory | `%s` |\n", conv.CWD)
	}

	duration := conv.EndTime.Sub(conv.StartTime).Round(time.Second)
	fmt.Fprintf(b, "| Time | %s - %s (%s) |\n",
		conv.StartTime.Format("2006-01-02 15:04:05"),
		conv.EndTime.Format("15:04:05"),
		duration)

	if conv.GitBranch != "" {
		fmt.Fprintf(b, "| Branch | `%s` |\n", conv.GitBranch)
	}

	s := conv.Stats
	fmt.Fprintf(b, "| Turns | %d |\n", s.TotalTurns)

	if s.FailedToolCalls > 0 {
		fmt.Fprintf(b, "| Tool Calls | %d (%d failed) |\n", s.TotalToolCalls, s.FailedToolCalls)
	} else {
		fmt.Fprintf(b, "| Tool Calls | %d |\n", s.TotalToolCalls)
	}

	if s.SubAgentCount > 0 {
		fmt.Fprintf(b, "| Sub-agents | %d |\n", s.SubAgentCount)
	}

	fmt.Fprintf(b, "| Tokens | %d in / %d out |\n",
		s.TotalUsage.InputTokens, s.TotalUsage.OutputTokens)

	b.WriteString("\n")
}

func (e *MarkdownExporter) writeStats(b *strings.Builder, conv *conversation.Conversation) {
	if len(conv.Stats.ToolCallsByName) == 0 {
		return
	}

	b.WriteString("## Tool Usage\n\n")
	b.WriteString("| Tool | Count |\n")
	b.WriteString("|------|-------|\n")

	// Sort by count descending.
	type toolCount struct {
		name  string
		count int
	}
	var sorted []toolCount
	for name, count := range conv.Stats.ToolCallsByName {
		sorted = append(sorted, toolCount{name, count})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].count > sorted[j].count
	})

	for _, tc := range sorted {
		fmt.Fprintf(b, "| %s | %d |\n", tc.name, tc.count)
	}
	b.WriteString("\n")
}

func (e *MarkdownExporter) writeTurn(b *strings.Builder, turn *conversation.Turn, subAgents *[]subAgentRef) {
	b.WriteString("---\n\n")
	fmt.Fprintf(b, "## Turn %d\n\n", turn.Index)

	if turn.UserMessage != nil {
		ts := turn.Timestamp.Format("15:04:05")
		fmt.Fprintf(b, "**User** (%s):\n", ts)
		// Indent user message as blockquote.
		lines := strings.Split(turn.UserMessage.Content, "\n")
		for _, line := range lines {
			fmt.Fprintf(b, "> %s\n", line)
		}
		b.WriteString("\n")
	}

	for _, resp := range turn.Responses {
		e.writeResponse(b, &resp, subAgents)
	}
}

func (e *MarkdownExporter) writeResponse(b *strings.Builder, resp *conversation.Response, subAgents *[]subAgentRef) {
	// Skip empty responses (e.g. thinking-only when thinking is excluded).
	if len(resp.Texts) == 0 && len(resp.Thinking) == 0 && len(resp.ToolCalls) == 0 && len(resp.Artifacts) == 0 {
		return
	}

	ts := resp.Timestamp.Format("15:04:05")
	model := resp.Model
	if model != "" {
		fmt.Fprintf(b, "**Assistant** (%s) [%s]:\n", ts, model)
	} else {
		fmt.Fprintf(b, "**Assistant** (%s):\n", ts)
	}

	for _, text := range resp.Texts {
		b.WriteString(text)
		b.WriteString("\n\n")
	}

	if len(resp.Thinking) > 0 {
		b.WriteString("<details><summary>Thinking</summary>\n\n")
		for _, t := range resp.Thinking {
			b.WriteString(t)
			b.WriteString("\n\n")
		}
		b.WriteString("</details>\n\n")
	}

	for _, tc := range resp.ToolCalls {
		e.writeToolCall(b, &tc, subAgents)
	}

	for _, art := range resp.Artifacts {
		e.writeArtifact(b, &art)
	}
}

func (e *MarkdownExporter) writeToolCall(b *strings.Builder, tc *conversation.ToolCall, subAgents *[]subAgentRef) {
	heading := fmt.Sprintf("### Tool: %s", tc.Name)
	if tc.Result != nil && tc.Result.IsError {
		heading += " — ERROR"
	}
	b.WriteString(heading)
	b.WriteString("\n\n")

	// Write input as JSON.
	if tc.Input != nil {
		inputJSON, err := json.MarshalIndent(tc.Input, "", "  ")
		if err == nil {
			b.WriteString("**Input:**\n```json\n")
			b.Write(inputJSON)
			b.WriteString("\n```\n\n")
		}
	}

	if tc.Result != nil {
		durationStr := ""
		if tc.Result.DurationMs > 0 {
			durationStr = fmt.Sprintf(" (%dms)", tc.Result.DurationMs)
		}

		if tc.Result.IsError {
			fmt.Fprintf(b, "**Result**%s **ERROR**:\n", durationStr)
		} else {
			fmt.Fprintf(b, "**Result**%s:\n", durationStr)
		}

		content := tc.Result.Content
		if len(content) > 2000 {
			content = content[:2000] + "\n... (truncated)"
		}
		fmt.Fprintf(b, "```\n%s\n```\n\n", content)
	}

	// Handle sub-agent.
	if tc.SubAgent != nil {
		if e.AgentsInline {
			b.WriteString("> **Sub-agent conversation inline:**\n\n")
			sub := &MarkdownExporter{AgentsInline: e.AgentsInline}
			sub.Export(tc.SubAgent, b)
		} else {
			agentID := tc.SubAgent.SessionID
			ref := subAgentRef{
				agentID: agentID,
				conv:    tc.SubAgent,
				name:    tc.Name,
			}
			*subAgents = append(*subAgents, ref)
			fmt.Fprintf(b, "*See [Sub-agent: %s](#sub-agent-%s) below.*\n\n", agentID, agentID)
		}
	}
}

func (e *MarkdownExporter) writeArtifact(b *strings.Builder, art *conversation.Artifact) {
	fmt.Fprintf(b, "### Artifact: %s\n\n", art.Title)
	lang := art.Language
	if lang == "" {
		lang = art.Type
	}
	fmt.Fprintf(b, "```%s\n%s\n```\n\n", lang, art.Content)
}

func (e *MarkdownExporter) writeSubAgentSections(b *strings.Builder, refs []subAgentRef) {
	b.WriteString("---\n\n# Sub-agent Conversations\n\n")

	for _, ref := range refs {
		fmt.Fprintf(b, "## Sub-agent: %s\n\n", ref.agentID)

		sub := &MarkdownExporter{AgentsInline: true} // nested agents always inline
		sub.Export(ref.conv, b)
		b.WriteString("\n")
	}
}

// strings.Builder implements io.Writer so we can use Export recursively.
