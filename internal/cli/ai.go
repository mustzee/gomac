package cli

import (
	"fmt"
	"os"

	"github.com/mustzee/gomac/internal/ai"
	"github.com/spf13/cobra"
)

var aiCmd = &cobra.Command{
	Use:   "ai",
	Short: "AI-powered automation",
	Long:  "Use AI (Claude or OpenAI) for various tasks",
}

var summarizeCmd = &cobra.Command{
	Use:   "summarize",
	Short: "Summarize text or document",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, _ := cmd.Flags().GetString("input")
		file, _ := cmd.Flags().GetString("file")
		provider, _ := cmd.Flags().GetString("provider")

		var text string
		if file != "" {
			content, err := os.ReadFile(file)
			if err != nil {
				return fmt.Errorf("failed to read file: %w", err)
			}
			text = string(content)
		} else if input != "" {
			text = input
		} else {
			return fmt.Errorf("either --input or --file must be provided")
		}

		client, err := ai.NewClient(provider)
		if err != nil {
			return fmt.Errorf("failed to create AI client: %w", err)
		}

		summary, err := client.Summarize(text)
		if err != nil {
			return fmt.Errorf("failed to summarize: %w", err)
		}

		fmt.Println("Summary:")
		fmt.Println(summary)

		return nil
	},
}

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate content with AI",
	RunE: func(cmd *cobra.Command, args []string) error {
		prompt, _ := cmd.Flags().GetString("prompt")
		provider, _ := cmd.Flags().GetString("provider")

		if prompt == "" {
			return fmt.Errorf("--prompt is required")
		}

		client, err := ai.NewClient(provider)
		if err != nil {
			return fmt.Errorf("failed to create AI client: %w", err)
		}

		response, err := client.Generate(prompt)
		if err != nil {
			return fmt.Errorf("failed to generate: %w", err)
		}

		fmt.Println(response)

		return nil
	},
}

var emailAssistCmd = &cobra.Command{
	Use:   "email-assist",
	Short: "AI-assisted email management",
	RunE: func(cmd *cobra.Command, args []string) error {
		action, _ := cmd.Flags().GetString("action")
		provider, _ := cmd.Flags().GetString("provider")

		client, err := ai.NewClient(provider)
		if err != nil {
			return fmt.Errorf("failed to create AI client: %w", err)
		}

		switch action {
		case "draft":
			subject, _ := cmd.Flags().GetString("subject")
			context, _ := cmd.Flags().GetString("context")

			draft, err := client.DraftEmail(subject, context)
			if err != nil {
				return fmt.Errorf("failed to draft email: %w", err)
			}

			fmt.Println("Email Draft:")
			fmt.Println(draft)

		case "reply":
			original, _ := cmd.Flags().GetString("original")
			tone, _ := cmd.Flags().GetString("tone")

			reply, err := client.ReplyEmail(original, tone)
			if err != nil {
				return fmt.Errorf("failed to generate reply: %w", err)
			}

			fmt.Println("Email Reply:")
			fmt.Println(reply)

		default:
			return fmt.Errorf("unknown action: %s", action)
		}

		return nil
	},
}

func init() {
	// Summarize command
	summarizeCmd.Flags().StringP("input", "i", "", "Text to summarize")
	summarizeCmd.Flags().StringP("file", "f", "", "File to summarize")
	summarizeCmd.Flags().StringP("provider", "p", "claude", "AI provider (claude or openai)")

	// Generate command
	generateCmd.Flags().StringP("prompt", "p", "", "Generation prompt (required)")
	generateCmd.Flags().String("provider", "claude", "AI provider (claude or openai)")
	generateCmd.MarkFlagRequired("prompt")

	// Email assist command
	emailAssistCmd.Flags().StringP("action", "a", "draft", "Action: draft or reply")
	emailAssistCmd.Flags().String("subject", "", "Email subject (for draft)")
	emailAssistCmd.Flags().String("context", "", "Email context (for draft)")
	emailAssistCmd.Flags().String("original", "", "Original email (for reply)")
	emailAssistCmd.Flags().String("tone", "professional", "Reply tone (for reply)")
	emailAssistCmd.Flags().String("provider", "claude", "AI provider (claude or openai)")

	aiCmd.AddCommand(summarizeCmd)
	aiCmd.AddCommand(generateCmd)
	aiCmd.AddCommand(emailAssistCmd)
}
