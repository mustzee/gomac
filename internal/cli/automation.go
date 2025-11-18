package cli

import (
	"fmt"

	"github.com/mustzee/gomac/internal/automation"
	"github.com/spf13/cobra"
)

var autoCmd = &cobra.Command{
	Use:   "auto",
	Short: "Automation workflows",
	Long:  "Run automated workflows combining Google services and AI",
}

var dailyBriefingCmd = &cobra.Command{
	Use:   "daily-briefing",
	Short: "Generate daily briefing with calendar and emails",
	RunE: func(cmd *cobra.Command, args []string) error {
		provider, _ := cmd.Flags().GetString("ai-provider")

		runner := automation.NewRunner(provider)

		briefing, err := runner.DailyBriefing()
		if err != nil {
			return fmt.Errorf("failed to generate daily briefing: %w", err)
		}

		fmt.Println("=== Daily Briefing ===")
		fmt.Println(briefing)

		return nil
	},
}

var smartScheduleCmd = &cobra.Command{
	Use:   "smart-schedule",
	Short: "AI-powered meeting scheduler",
	RunE: func(cmd *cobra.Command, args []string) error {
		task, _ := cmd.Flags().GetString("task")
		duration, _ := cmd.Flags().GetInt("duration")
		provider, _ := cmd.Flags().GetString("ai-provider")

		runner := automation.NewRunner(provider)

		suggestion, err := runner.SmartSchedule(task, duration)
		if err != nil {
			return fmt.Errorf("failed to find schedule slot: %w", err)
		}

		fmt.Println("Suggested time slot:")
		fmt.Println(suggestion)

		return nil
	},
}

var emailDigestCmd = &cobra.Command{
	Use:   "email-digest",
	Short: "Create AI-powered email digest",
	RunE: func(cmd *cobra.Command, args []string) error {
		hours, _ := cmd.Flags().GetInt("hours")
		provider, _ := cmd.Flags().GetString("ai-provider")

		runner := automation.NewRunner(provider)

		digest, err := runner.EmailDigest(hours)
		if err != nil {
			return fmt.Errorf("failed to create email digest: %w", err)
		}

		fmt.Println("=== Email Digest ===")
		fmt.Println(digest)

		return nil
	},
}

var documentProcessCmd = &cobra.Command{
	Use:   "process-docs",
	Short: "Process and summarize documents from Google Drive",
	RunE: func(cmd *cobra.Command, args []string) error {
		query, _ := cmd.Flags().GetString("query")
		provider, _ := cmd.Flags().GetString("ai-provider")

		runner := automation.NewRunner(provider)

		result, err := runner.ProcessDocuments(query)
		if err != nil {
			return fmt.Errorf("failed to process documents: %w", err)
		}

		fmt.Println("=== Document Processing Results ===")
		fmt.Println(result)

		return nil
	},
}

func init() {
	// Daily briefing command
	dailyBriefingCmd.Flags().String("ai-provider", "claude", "AI provider (claude or openai)")

	// Smart schedule command
	smartScheduleCmd.Flags().StringP("task", "t", "", "Task to schedule (required)")
	smartScheduleCmd.Flags().IntP("duration", "d", 60, "Duration in minutes")
	smartScheduleCmd.Flags().String("ai-provider", "claude", "AI provider (claude or openai)")
	smartScheduleCmd.MarkFlagRequired("task")

	// Email digest command
	emailDigestCmd.Flags().Int("hours", 24, "Look back hours for emails")
	emailDigestCmd.Flags().String("ai-provider", "claude", "AI provider (claude or openai)")

	// Document process command
	documentProcessCmd.Flags().StringP("query", "q", "", "Search query for documents")
	documentProcessCmd.Flags().String("ai-provider", "claude", "AI provider (claude or openai)")

	autoCmd.AddCommand(dailyBriefingCmd)
	autoCmd.AddCommand(smartScheduleCmd)
	autoCmd.AddCommand(emailDigestCmd)
	autoCmd.AddCommand(documentProcessCmd)
}
