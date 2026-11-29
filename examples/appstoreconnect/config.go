package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config holds the CLI configuration.
type Config struct {
	DefaultProfile string                   `yaml:"default_profile"`
	Profiles       map[string]ConfigProfile `yaml:"profiles"`
	Defaults       ConfigDefaults           `yaml:"defaults"`
}

// ConfigProfile holds authentication credentials for a profile.
type ConfigProfile struct {
	KeyID      string `yaml:"key_id"`
	IssuerID   string `yaml:"issuer_id"`
	KeyPath    string `yaml:"key_path"`
	KeyContent string `yaml:"key_content,omitempty"`
}

// ConfigDefaults holds default settings.
type ConfigDefaults struct {
	OutputFormat string `yaml:"output_format"`
	PageSize     int    `yaml:"page_size"`
}

// DefaultConfigPath returns the default config file path.
func DefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".appstoreconnect", "config.yaml")
}

// LoadConfig loads configuration from file, environment, and flags.
func LoadConfig(configPath, profileName string) (*Config, *ConfigProfile, error) {
	cfg := &Config{
		Profiles: make(map[string]ConfigProfile),
		Defaults: ConfigDefaults{
			OutputFormat: "table",
			PageSize:     100,
		},
	}

	// Load from file if exists
	if configPath == "" {
		configPath = DefaultConfigPath()
	}

	if data, err := os.ReadFile(configPath); err == nil {
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, nil, fmt.Errorf("parse config: %w", err)
		}
	}

	// Determine which profile to use
	if profileName == "" {
		profileName = os.Getenv("ASC_PROFILE")
	}
	if profileName == "" {
		profileName = cfg.DefaultProfile
	}

	// Build effective profile from config + env
	profile := &ConfigProfile{}

	// Determine effective profile name for keychain lookup
	keychainProfileName := profileName
	if keychainProfileName == "" {
		keychainProfileName = "default"
	}

	// Try loading from keychain first (default behavior)
	if creds, err := LoadFromKeychain(keychainProfileName); err == nil {
		profile.KeyID = creds.KeyID
		profile.IssuerID = creds.IssuerID
		profile.KeyContent = string(creds.PrivateKey)
	} else if p, ok := cfg.Profiles[profileName]; ok {
		// Fall back to config file values if keychain not found
		*profile = p
	}

	// Override with environment variables (highest priority)
	if v := os.Getenv("ASC_KEY_ID"); v != "" {
		profile.KeyID = v
	}
	if v := os.Getenv("ASC_ISSUER_ID"); v != "" {
		profile.IssuerID = v
	}
	if v := os.Getenv("ASC_KEY_PATH"); v != "" {
		profile.KeyPath = v
	}
	if v := os.Getenv("ASC_KEY_CONTENT"); v != "" {
		profile.KeyContent = v
	}

	return cfg, profile, nil
}

// GetPrivateKey loads the private key from file or content.
func (p *ConfigProfile) GetPrivateKey() ([]byte, error) {
	// First try key content (base64 encoded, for CI)
	if p.KeyContent != "" {
		decoded, err := base64.StdEncoding.DecodeString(p.KeyContent)
		if err != nil {
			// Maybe it's not base64 encoded, try raw
			return []byte(p.KeyContent), nil
		}
		return decoded, nil
	}

	// Then try key path
	if p.KeyPath == "" {
		return nil, fmt.Errorf("no private key configured: set ASC_KEY_PATH or ASC_KEY_CONTENT")
	}

	// Expand ~ in path
	keyPath := p.KeyPath
	if strings.HasPrefix(keyPath, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("expand home dir: %w", err)
		}
		keyPath = filepath.Join(home, keyPath[2:])
	}

	data, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("read private key: %w", err)
	}

	return data, nil
}

// Validate checks that required credentials are present.
func (p *ConfigProfile) Validate() error {
	if p.KeyID == "" {
		return fmt.Errorf("not authenticated: run 'asc auth login' to set up credentials")
	}
	if p.IssuerID == "" {
		return fmt.Errorf("issuer_id missing: run 'asc auth login' to set up credentials")
	}
	if p.KeyPath == "" && p.KeyContent == "" {
		return fmt.Errorf("private key missing: run 'asc auth login' to set up credentials")
	}
	return nil
}

// SaveConfig saves the configuration to a file.
func SaveConfig(cfg *Config, path string) error {
	if path == "" {
		path = DefaultConfigPath()
	}

	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}

	return nil
}
