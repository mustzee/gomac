package ai

import (
	"context"
	"fmt"

	openai "github.com/sashabaranov/go-openai"
)

type OpenAIClient struct {
	client *openai.Client
	model  string
}

func NewOpenAIClient(apiKey string) (*OpenAIClient, error) {
	client := openai.NewClient(apiKey)

	return &OpenAIClient{
		client: client,
		model:  openai.GPT4,
	}, nil
}

func (o *OpenAIClient) Generate(prompt string) (string, error) {
	resp, err := o.client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: o.model,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
			MaxTokens: 4096,
		},
	)

	if err != nil {
		return "", fmt.Errorf("failed to generate: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return resp.Choices[0].Message.Content, nil
}

func (o *OpenAIClient) Summarize(text string) (string, error) {
	prompt := fmt.Sprintf("Please provide a concise summary of the following text:\n\n%s", text)
	return o.Generate(prompt)
}

func (o *OpenAIClient) DraftEmail(subject, context string) (string, error) {
	prompt := fmt.Sprintf(`Please draft a professional email with the following details:
Subject: %s
Context: %s

Please write a complete email including a greeting, body, and closing.`, subject, context)

	return o.Generate(prompt)
}

func (o *OpenAIClient) ReplyEmail(original, tone string) (string, error) {
	prompt := fmt.Sprintf(`Please draft a %s reply to the following email:

%s

Provide only the reply body, without including the original email.`, tone, original)

	return o.Generate(prompt)
}

func (o *OpenAIClient) AnalyzeCalendar(events string) (string, error) {
	prompt := fmt.Sprintf(`Please analyze the following calendar events and provide insights about:
1. Schedule density and busy periods
2. Meeting patterns
3. Suggested optimizations
4. Time management recommendations

Calendar Events:
%s`, events)

	return o.Generate(prompt)
}

func (o *OpenAIClient) ProcessDocument(content string) (string, error) {
	prompt := fmt.Sprintf(`Please analyze the following document and provide:
1. A brief summary
2. Key points and highlights
3. Any actionable items or tasks mentioned

Document:
%s`, content)

	return o.Generate(prompt)
}
