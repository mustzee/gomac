package ai

import (
	"context"
	"fmt"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type GeminiClient struct {
	client *genai.Client
	model  *genai.GenerativeModel
	ctx    context.Context
}

func NewGeminiClient(apiKey string) (*GeminiClient, error) {
	ctx := context.Background()

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	model := client.GenerativeModel("gemini-pro")

	// Configure model settings
	model.SetTemperature(0.7)
	model.SetTopP(0.95)
	model.SetTopK(40)
	model.SetMaxOutputTokens(8192)

	return &GeminiClient{
		client: client,
		model:  model,
		ctx:    ctx,
	}, nil
}

func (g *GeminiClient) Generate(prompt string) (string, error) {
	resp, err := g.model.GenerateContent(g.ctx, genai.Text(prompt))
	if err != nil {
		return "", fmt.Errorf("failed to generate: %w", err)
	}

	if len(resp.Candidates) == 0 {
		return "", fmt.Errorf("no candidates in response")
	}

	if resp.Candidates[0].Content == nil {
		return "", fmt.Errorf("no content in response")
	}

	var result string
	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			result += string(txt)
		}
	}

	return result, nil
}

func (g *GeminiClient) Summarize(text string) (string, error) {
	prompt := fmt.Sprintf("Please provide a concise summary of the following text:\n\n%s", text)
	return g.Generate(prompt)
}

func (g *GeminiClient) DraftEmail(subject, context string) (string, error) {
	prompt := fmt.Sprintf(`Please draft a professional email with the following details:
Subject: %s
Context: %s

Please write a complete email including a greeting, body, and closing.`, subject, context)

	return g.Generate(prompt)
}

func (g *GeminiClient) ReplyEmail(original, tone string) (string, error) {
	prompt := fmt.Sprintf(`Please draft a %s reply to the following email:

%s

Provide only the reply body, without including the original email.`, tone, original)

	return g.Generate(prompt)
}

func (g *GeminiClient) AnalyzeCalendar(events string) (string, error) {
	prompt := fmt.Sprintf(`Please analyze the following calendar events and provide insights about:
1. Schedule density and busy periods
2. Meeting patterns
3. Suggested optimizations
4. Time management recommendations

Calendar Events:
%s`, events)

	return g.Generate(prompt)
}

func (g *GeminiClient) ProcessDocument(content string) (string, error) {
	prompt := fmt.Sprintf(`Please analyze the following document and provide:
1. A brief summary
2. Key points and highlights
3. Any actionable items or tasks mentioned

Document:
%s`, content)

	return g.Generate(prompt)
}

// Close closes the Gemini client
func (g *GeminiClient) Close() error {
	return g.client.Close()
}
