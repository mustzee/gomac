package ai

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

type ClaudeClient struct {
	client *anthropic.Client
	model  string
}

func NewClaudeClient(apiKey string) (*ClaudeClient, error) {
	client := anthropic.NewClient(
		option.WithAPIKey(apiKey),
	)

	return &ClaudeClient{
		client: client,
		model:  "claude-3-5-sonnet-20241022",
	}, nil
}

func (c *ClaudeClient) Generate(prompt string) (string, error) {
	message, err := c.client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.F(c.model),
		MaxTokens: anthropic.Int(4096),
		Messages: anthropic.F([]anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		}),
	})

	if err != nil {
		return "", fmt.Errorf("failed to generate: %w", err)
	}

	if len(message.Content) == 0 {
		return "", fmt.Errorf("no content in response")
	}

	return message.Content[0].Text, nil
}

func (c *ClaudeClient) Summarize(text string) (string, error) {
	prompt := fmt.Sprintf("Please provide a concise summary of the following text:\n\n%s", text)
	return c.Generate(prompt)
}

func (c *ClaudeClient) DraftEmail(subject, context string) (string, error) {
	prompt := fmt.Sprintf(`Please draft a professional email with the following details:
Subject: %s
Context: %s

Please write a complete email including a greeting, body, and closing.`, subject, context)

	return c.Generate(prompt)
}

func (c *ClaudeClient) ReplyEmail(original, tone string) (string, error) {
	prompt := fmt.Sprintf(`Please draft a %s reply to the following email:

%s

Provide only the reply body, without including the original email.`, tone, original)

	return c.Generate(prompt)
}

func (c *ClaudeClient) AnalyzeCalendar(events string) (string, error) {
	prompt := fmt.Sprintf(`Please analyze the following calendar events and provide insights about:
1. Schedule density and busy periods
2. Meeting patterns
3. Suggested optimizations
4. Time management recommendations

Calendar Events:
%s`, events)

	return c.Generate(prompt)
}

func (c *ClaudeClient) ProcessDocument(content string) (string, error) {
	prompt := fmt.Sprintf(`Please analyze the following document and provide:
1. A brief summary
2. Key points and highlights
3. Any actionable items or tasks mentioned

Document:
%s`, content)

	return c.Generate(prompt)
}
