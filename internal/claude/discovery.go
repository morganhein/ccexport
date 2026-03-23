package claude

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// SessionFiles holds the paths for a session and its sub-agents.
type SessionFiles struct {
	SessionPath string
	ProjectDir  string       // encoded project directory name
	AgentFiles  []AgentFile
}

// AgentFile represents a discovered sub-agent JSONL file.
type AgentFile struct {
	Path    string
	AgentID string
	Meta    *AgentMeta // populated from .meta.json if available
}

// DefaultClaudePath returns the default Claude config directory path.
func DefaultClaudePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".claude")
}

// FindSession locates the JSONL file for a given session ID by searching
// all project directories under the Claude config path.
func FindSession(claudeDir, sessionID string) (*SessionFiles, error) {
	projectsDir := filepath.Join(claudeDir, "projects")

	if _, err := os.Stat(projectsDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("projects directory not found: %s", projectsDir)
	}

	var result *SessionFiles
	targetFile := sessionID + ".jsonl"

	err := filepath.WalkDir(projectsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip inaccessible directories
		}
		if d.IsDir() {
			return nil
		}
		if d.Name() == targetFile {
			rel, _ := filepath.Rel(projectsDir, path)
			parts := strings.SplitN(rel, string(filepath.Separator), 2)
			projectDir := ""
			if len(parts) > 0 {
				projectDir = parts[0]
			}

			result = &SessionFiles{
				SessionPath: path,
				ProjectDir:  projectDir,
			}

			// Find sub-agent files
			agentDir := filepath.Join(filepath.Dir(path), sessionID, "subagents")
			result.AgentFiles = findAgentFiles(agentDir)

			return filepath.SkipAll
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk projects: %w", err)
	}

	if result == nil {
		return nil, fmt.Errorf("session %s not found in %s", sessionID, projectsDir)
	}

	return result, nil
}

// findAgentFiles discovers sub-agent JSONL files and their metadata in a subagents directory.
func findAgentFiles(agentDir string) []AgentFile {
	if _, err := os.Stat(agentDir); os.IsNotExist(err) {
		return nil
	}

	var agents []AgentFile
	entries, err := os.ReadDir(agentDir)
	if err != nil {
		return nil
	}

	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, "agent-") || !strings.HasSuffix(name, ".jsonl") {
			continue
		}

		agentID := strings.TrimSuffix(strings.TrimPrefix(name, "agent-"), ".jsonl")
		af := AgentFile{
			Path:    filepath.Join(agentDir, name),
			AgentID: agentID,
		}

		// Try to read .meta.json
		metaPath := filepath.Join(agentDir, "agent-"+agentID+".meta.json")
		if meta, err := ReadAgentMeta(metaPath); err == nil {
			af.Meta = meta
		}

		agents = append(agents, af)
	}

	return agents
}

// DecodeProjectPath converts Claude's encoded project path back to a filesystem path.
// Example: -Users-foo-bar -> /Users/foo/bar
func DecodeProjectPath(encoded string) string {
	if encoded == "" {
		return ""
	}
	return strings.ReplaceAll(encoded, "-", string(filepath.Separator))
}
