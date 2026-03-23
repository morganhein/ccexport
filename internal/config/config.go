// Package config handles loading ccexport configuration from file and environment.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config holds the ccexport configuration.
type Config struct {
	SessionKey string `json:"session_key"`
	OrgID      string `json:"org_id"`
}

// Load reads config from ~/.config/ccexport/config.json, with env var overrides.
// Returns a zero Config (not an error) if the config file doesn't exist.
func Load() (Config, error) {
	var cfg Config

	path, err := configPath()
	if err != nil {
		return cfg, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// No config file — use env vars only.
		} else {
			return cfg, fmt.Errorf("read config: %w", err)
		}
	} else {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return cfg, fmt.Errorf("parse config: %w", err)
		}
	}

	// Env vars override file values.
	if v := os.Getenv("CCEXPORT_SESSION_KEY"); v != "" {
		cfg.SessionKey = v
	}
	if v := os.Getenv("CCEXPORT_ORG_ID"); v != "" {
		cfg.OrgID = v
	}

	return cfg, nil
}

// Save writes the config to ~/.config/ccexport/config.json.
func Save(cfg Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}

	return nil
}

// HasWebAuth returns true if session key and org ID are configured.
func (c Config) HasWebAuth() bool {
	return c.SessionKey != "" && c.OrgID != ""
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home dir: %w", err)
	}
	return filepath.Join(home, ".config", "ccexport", "config.json"), nil
}
