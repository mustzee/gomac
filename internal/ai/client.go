package ai

import (
	"fmt"

	"github.com/mustzee/gomac/internal/config"
)

type Provider string

const (
	ProviderClaude Provider = "claude"
	ProviderOpenAI Provider = "openai"
	ProviderGemini Provider = "gemini"
)

type Client interface {
	Generate(prompt string) (string, error)
	Summarize(text string) (string, error)
	DraftEmail(subject, context string) (string, error)
	ReplyEmail(original, tone string) (string, error)
	AnalyzeCalendar(events string) (string, error)
	ProcessDocument(content string) (string, error)
}

func NewClient(provider string) (Client, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Use default provider if not specified
	if provider == "" {
		provider = cfg.DefaultAIProvider
	}

	switch Provider(provider) {
	case ProviderClaude:
		if cfg.ClaudeAPIKey == "" {
			return nil, fmt.Errorf("Claude API key not configured. Run 'gomac config set --key claude-api-key --value YOUR_KEY'")
		}
		return NewClaudeClient(cfg.ClaudeAPIKey)

	case ProviderOpenAI:
		if cfg.OpenAIAPIKey == "" {
			return nil, fmt.Errorf("OpenAI API key not configured. Run 'gomac config set --key openai-api-key --value YOUR_KEY'")
		}
		return NewOpenAIClient(cfg.OpenAIAPIKey)

	case ProviderGemini:
		if cfg.GeminiAPIKey == "" {
			return nil, fmt.Errorf("Gemini API key not configured. Run 'gomac config set --key gemini-api-key --value YOUR_KEY'")
		}
		return NewGeminiClient(cfg.GeminiAPIKey)

	default:
		return nil, fmt.Errorf("unknown AI provider: %s (supported: claude, openai, gemini)", provider)
	}
}
