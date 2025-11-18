package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	ClaudeAPIKey      string `json:"claude_api_key"`
	OpenAIAPIKey      string `json:"openai_api_key"`
	GeminiAPIKey      string `json:"gemini_api_key"`
	DefaultAIProvider string `json:"default_ai_provider"`
}

func NewConfig() *Config {
	return &Config{
		DefaultAIProvider: "claude",
	}
}

func (c *Config) GetConfigPath() string {
	homeDir, _ := os.UserHomeDir()
	return filepath.Join(homeDir, ".gomac", "config.json")
}

func (c *Config) Save() error {
	configPath := c.GetConfigPath()
	configDir := filepath.Dir(configPath)

	// Create config directory if it doesn't exist
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

func LoadConfig() (*Config, error) {
	cfg := NewConfig()
	configPath := cfg.GetConfigPath()

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil // Return default config if file doesn't exist
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return cfg, nil
}

func AuthenticateGoogle() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("unable to get home directory: %w", err)
	}

	configDir := filepath.Join(homeDir, ".gomac")
	credPath := filepath.Join(configDir, "credentials.json")

	if _, err := os.Stat(credPath); os.IsNotExist(err) {
		return fmt.Errorf("credentials.json not found at %s\nPlease download it from Google Cloud Console and place it there", credPath)
	}

	fmt.Println("Google authentication setup complete!")
	fmt.Println("You will be prompted to authenticate when you first use Google services.")

	return nil
}
