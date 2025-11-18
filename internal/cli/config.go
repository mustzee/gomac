package cli

import (
	"fmt"
	"os"

	"github.com/mustzee/gomac/internal/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Configuration management",
	Long:  "Manage API keys and configuration",
}

var initConfigCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.NewConfig()

		fmt.Println("GoMac Configuration Setup")
		fmt.Println("========================")

		// Google OAuth
		fmt.Println("\n1. Google OAuth Setup")
		fmt.Println("   Please follow these steps:")
		fmt.Println("   - Go to https://console.cloud.google.com/")
		fmt.Println("   - Create a new project or select existing")
		fmt.Println("   - Enable Google Calendar, Gmail, and Drive APIs")
		fmt.Println("   - Create OAuth 2.0 credentials")
		fmt.Println("   - Download credentials.json to ~/.gomac/credentials.json")

		// AI API Keys
		fmt.Println("\n2. AI API Keys")
		fmt.Print("Enter Claude API Key (or press Enter to skip): ")
		var claudeKey string
		fmt.Scanln(&claudeKey)
		if claudeKey != "" {
			cfg.ClaudeAPIKey = claudeKey
		}

		fmt.Print("Enter OpenAI API Key (or press Enter to skip): ")
		var openaiKey string
		fmt.Scanln(&openaiKey)
		if openaiKey != "" {
			cfg.OpenAIAPIKey = openaiKey
		}

		fmt.Print("Enter Gemini API Key (or press Enter to skip): ")
		var geminiKey string
		fmt.Scanln(&geminiKey)
		if geminiKey != "" {
			cfg.GeminiAPIKey = geminiKey
		}

		// Save config
		if err := cfg.Save(); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		fmt.Println("\n✓ Configuration saved successfully!")
		fmt.Printf("   Config file: %s\n", cfg.GetConfigPath())

		return nil
	},
}

var showConfigCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		fmt.Println("Current Configuration:")
		fmt.Println("=====================")
		fmt.Printf("Config Path: %s\n", cfg.GetConfigPath())
		fmt.Printf("Claude API Key: %s\n", maskKey(cfg.ClaudeAPIKey))
		fmt.Printf("OpenAI API Key: %s\n", maskKey(cfg.OpenAIAPIKey))
		fmt.Printf("Gemini API Key: %s\n", maskKey(cfg.GeminiAPIKey))
		fmt.Printf("Default AI Provider: %s\n", cfg.DefaultAIProvider)

		return nil
	},
}

var setConfigCmd = &cobra.Command{
	Use:   "set",
	Short: "Set configuration value",
	RunE: func(cmd *cobra.Command, args []string) error {
		key, _ := cmd.Flags().GetString("key")
		value, _ := cmd.Flags().GetString("value")

		cfg, err := config.LoadConfig()
		if err != nil {
			cfg = config.NewConfig()
		}

		switch key {
		case "claude-api-key":
			cfg.ClaudeAPIKey = value
		case "openai-api-key":
			cfg.OpenAIAPIKey = value
		case "gemini-api-key":
			cfg.GeminiAPIKey = value
		case "default-ai-provider":
			cfg.DefaultAIProvider = value
		default:
			return fmt.Errorf("unknown config key: %s", key)
		}

		if err := cfg.Save(); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		fmt.Printf("✓ Configuration updated: %s\n", key)

		return nil
	},
}

var authGoogleCmd = &cobra.Command{
	Use:   "auth-google",
	Short: "Authenticate with Google",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Starting Google OAuth flow...")
		fmt.Println("A browser window will open for authentication.")

		if err := config.AuthenticateGoogle(); err != nil {
			return fmt.Errorf("authentication failed: %w", err)
		}

		fmt.Println("✓ Successfully authenticated with Google!")

		return nil
	},
}

func maskKey(key string) string {
	if key == "" {
		return "(not set)"
	}
	if len(key) <= 8 {
		return "****"
	}
	return key[:4] + "****" + key[len(key)-4:]
}

func init() {
	setConfigCmd.Flags().StringP("key", "k", "", "Configuration key")
	setConfigCmd.Flags().StringP("value", "v", "", "Configuration value")
	setConfigCmd.MarkFlagRequired("key")
	setConfigCmd.MarkFlagRequired("value")

	configCmd.AddCommand(initConfigCmd)
	configCmd.AddCommand(showConfigCmd)
	configCmd.AddCommand(setConfigCmd)
	configCmd.AddCommand(authGoogleCmd)
}
