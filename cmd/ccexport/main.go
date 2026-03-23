package main

import (
	"fmt"
	"io"
	"os"

	"github.com/morganhein/ccexport/internal/claude"
	"github.com/morganhein/ccexport/internal/conversation"
	"github.com/morganhein/ccexport/internal/export"
	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:                   "ccexport",
		Usage:                  "Export Claude Code conversations to parsable formats",
		ArgsUsage:              "<session-id>",
		UseShortOptionHandling: true,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "format",
				Aliases: []string{"f"},
				Value:   "json",
				Usage:   "Output format: json, markdown",
			},
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Output file path (default: stdout)",
			},
			&cli.StringFlag{
				Name:  "claude-dir",
				Usage: "Path to .claude directory",
			},
			&cli.BoolFlag{
				Name:  "no-thinking",
				Usage: "Exclude thinking blocks from output",
			},
			&cli.BoolFlag{
				Name:  "no-agents",
				Usage: "Skip loading sub-agent conversations",
			},
			&cli.BoolFlag{
				Name:  "agents-inline",
				Usage: "Render sub-agents inline at spawn point (markdown only)",
			},
		},
		Action: run,
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(c *cli.Context) error {
	if c.NArg() < 1 {
		return fmt.Errorf("session ID required. Usage: ccexport <session-id>")
	}
	sessionID := c.Args().First()

	claudeDir := c.String("claude-dir")
	if claudeDir == "" {
		claudeDir = claude.DefaultClaudePath()
	}
	if claudeDir == "" {
		return fmt.Errorf("could not determine Claude directory; use --claude-dir")
	}

	// Find the session files.
	session, err := claude.FindSession(claudeDir, sessionID)
	if err != nil {
		return fmt.Errorf("find session: %w", err)
	}

	// Parse the main conversation.
	entries, err := claude.ParseFile(session.SessionPath)
	if err != nil {
		return fmt.Errorf("parse session: %w", err)
	}

	// Build agent lookup for sub-agent loading.
	agentIndex := map[string]claude.AgentFile{}
	for _, af := range session.AgentFiles {
		agentIndex[af.AgentID] = af
	}

	loadSubAgent := func(agentID string) (*conversation.Conversation, error) {
		af, ok := agentIndex[agentID]
		if !ok {
			return nil, fmt.Errorf("agent %s not found", agentID)
		}

		agentEntries, err := claude.ParseFile(af.Path)
		if err != nil {
			return nil, fmt.Errorf("parse agent %s: %w", agentID, err)
		}

		opts := conversation.BuildOptions{
			IncludeThinking: !c.Bool("no-thinking"),
			LoadSubAgents:   false, // don't recurse further for now
		}

		conv, err := conversation.Build(agentEntries, opts, nil)
		if err != nil {
			return nil, err
		}

		// Add agent metadata if available.
		if af.Meta != nil {
			conv.Project = fmt.Sprintf("%s: %s", af.Meta.AgentType, af.Meta.Description)
		}

		return conv, nil
	}

	// Build the conversation tree.
	opts := conversation.BuildOptions{
		IncludeThinking: !c.Bool("no-thinking"),
		LoadSubAgents:   !c.Bool("no-agents"),
		ClaudeDir:       claudeDir,
		SessionID:       sessionID,
	}

	conv, err := conversation.Build(entries, opts, loadSubAgent)
	if err != nil {
		return fmt.Errorf("build conversation: %w", err)
	}

	// Set project from discovery.
	conv.Project = claude.DecodeProjectPath(session.ProjectDir)

	// Get the exporter.
	exporter, err := export.ForFormat(c.String("format"))
	if err != nil {
		return err
	}

	// Set markdown-specific options.
	if md, ok := exporter.(*export.MarkdownExporter); ok {
		md.AgentsInline = c.Bool("agents-inline")
	}

	// Determine output destination.
	var w io.Writer = os.Stdout
	if outputPath := c.String("output"); outputPath != "" {
		f, err := os.Create(outputPath)
		if err != nil {
			return fmt.Errorf("create output file: %w", err)
		}
		defer f.Close()
		w = f
	}

	return exporter.Export(conv, w)
}
