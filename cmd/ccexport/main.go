package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/morganhein/ccexport/internal/claude"
	"github.com/morganhein/ccexport/internal/config"
	"github.com/morganhein/ccexport/internal/conversation"
	"github.com/morganhein/ccexport/internal/export"
	"github.com/morganhein/ccexport/internal/web"
	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:                   "ccexport",
		Usage:                  "Export Claude conversations to parsable formats",
		ArgsUsage:              "<session-id | conversation-uuid | file.json>",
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
				Name:  "source",
				Value: "auto",
				Usage: "Source type: auto, code, web",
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
		Commands: []*cli.Command{
			{
				Name:  "auth",
				Usage: "Configure claude.ai session key for web conversation export",
				Action: runAuth,
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(c *cli.Context) error {
	if c.NArg() < 1 {
		return fmt.Errorf("argument required. Usage: ccexport <session-id | conversation-uuid | file.json>")
	}
	arg := c.Args().First()

	source := c.String("source")
	if source == "auto" {
		source = detectSource(arg)
	}

	var conv *conversation.Conversation
	var err error

	switch source {
	case "code":
		conv, err = buildFromCode(c, arg)
	case "web":
		conv, err = buildFromWeb(c, arg)
	default:
		return fmt.Errorf("unknown source: %q (supported: auto, code, web)", source)
	}

	if err != nil {
		return err
	}

	return writeOutput(c, conv)
}

// detectSource determines whether the argument is a Claude Code session ID,
// a web conversation file, or a web conversation UUID to fetch.
func detectSource(arg string) string {
	// If the file exists and ends with .json, treat as web export file.
	if strings.HasSuffix(arg, ".json") {
		if _, err := os.Stat(arg); err == nil {
			return "web"
		}
	}
	// Default to code (Claude Code session ID).
	return "code"
}

func buildFromCode(c *cli.Context, sessionID string) (*conversation.Conversation, error) {
	claudeDir := c.String("claude-dir")
	if claudeDir == "" {
		claudeDir = claude.DefaultClaudePath()
	}
	if claudeDir == "" {
		return nil, fmt.Errorf("could not determine Claude directory; use --claude-dir")
	}

	session, err := claude.FindSession(claudeDir, sessionID)
	if err != nil {
		return nil, fmt.Errorf("find session: %w", err)
	}

	entries, err := claude.ParseFile(session.SessionPath)
	if err != nil {
		return nil, fmt.Errorf("parse session: %w", err)
	}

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
			LoadSubAgents:   false,
		}

		conv, err := conversation.Build(agentEntries, opts, nil)
		if err != nil {
			return nil, err
		}

		if af.Meta != nil {
			conv.Project = fmt.Sprintf("%s: %s", af.Meta.AgentType, af.Meta.Description)
		}

		return conv, nil
	}

	opts := conversation.BuildOptions{
		IncludeThinking: !c.Bool("no-thinking"),
		LoadSubAgents:   !c.Bool("no-agents"),
		ClaudeDir:       claudeDir,
		SessionID:       sessionID,
	}

	conv, err := conversation.Build(entries, opts, loadSubAgent)
	if err != nil {
		return nil, fmt.Errorf("build conversation: %w", err)
	}

	conv.Project = claude.DecodeProjectPath(session.ProjectDir)
	return conv, nil
}

func buildFromWeb(c *cli.Context, arg string) (*conversation.Conversation, error) {
	opts := web.BuildOptions{
		IncludeThinking: !c.Bool("no-thinking"),
	}

	// If arg is a file path, parse from file.
	if strings.HasSuffix(arg, ".json") {
		if _, err := os.Stat(arg); err == nil {
			chats, err := web.ParseFile(arg)
			if err != nil {
				return nil, fmt.Errorf("parse web conversation file: %w", err)
			}
			if len(chats) == 0 {
				return nil, fmt.Errorf("no conversations found in %s", arg)
			}
			return web.Build(&chats[0], opts)
		}
	}

	// Otherwise, fetch from the claude.ai API.
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	if !cfg.HasWebAuth() {
		return nil, fmt.Errorf("claude.ai auth not configured — run 'ccexport auth' first")
	}

	client := web.NewClient(cfg.SessionKey, cfg.OrgID)
	chat, err := client.FetchConversation(arg)
	if err != nil {
		return nil, fmt.Errorf("fetch conversation: %w", err)
	}

	return web.Build(chat, opts)
}

func writeOutput(c *cli.Context, conv *conversation.Conversation) error {
	exporter, err := export.ForFormat(c.String("format"))
	if err != nil {
		return err
	}

	if md, ok := exporter.(*export.MarkdownExporter); ok {
		md.AgentsInline = c.Bool("agents-inline")
	}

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

func runAuth(c *cli.Context) error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter your claude.ai session key (from browser cookies, starts with sk-ant-sid01-): ")
	sessionKey, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("read session key: %w", err)
	}
	sessionKey = strings.TrimSpace(sessionKey)

	if sessionKey == "" {
		return fmt.Errorf("session key cannot be empty")
	}

	// Auto-discover org ID.
	fmt.Println("Fetching organizations...")
	client := web.NewClient(sessionKey, "")
	orgs, err := client.FetchOrganizations()
	if err != nil {
		return fmt.Errorf("fetch organizations: %w", err)
	}

	if len(orgs) == 0 {
		return fmt.Errorf("no organizations found — session key may be invalid")
	}

	orgID := orgs[0].UUID
	fmt.Printf("Using organization: %s (%s)\n", orgs[0].Name, orgID)

	cfg := config.Config{
		SessionKey: sessionKey,
		OrgID:      orgID,
	}

	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("save config: %w", err)
	}

	fmt.Println("Configuration saved. You can now export web conversations with:")
	fmt.Println("  ccexport --source web <conversation-uuid>")
	return nil
}
