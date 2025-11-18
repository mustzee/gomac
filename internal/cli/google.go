package cli

import (
	"fmt"

	"github.com/mustzee/gomac/internal/google"
	"github.com/spf13/cobra"
)

var googleCmd = &cobra.Command{
	Use:   "google",
	Short: "Google services integration",
	Long:  "Interact with Google Calendar, Gmail, and Drive",
}

var calendarCmd = &cobra.Command{
	Use:   "calendar",
	Short: "Google Calendar operations",
}

var calendarListCmd = &cobra.Command{
	Use:   "list",
	Short: "List upcoming calendar events",
	RunE: func(cmd *cobra.Command, args []string) error {
		maxResults, _ := cmd.Flags().GetInt64("max")

		svc, err := google.NewCalendarService()
		if err != nil {
			return fmt.Errorf("failed to create calendar service: %w", err)
		}

		events, err := svc.ListUpcomingEvents(maxResults)
		if err != nil {
			return fmt.Errorf("failed to list events: %w", err)
		}

		if len(events) == 0 {
			fmt.Println("No upcoming events found.")
			return nil
		}

		fmt.Printf("Upcoming events:\n")
		for _, event := range events {
			fmt.Printf("  - %s: %s\n", event.Start, event.Summary)
		}

		return nil
	},
}

var calendarCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new calendar event",
	RunE: func(cmd *cobra.Command, args []string) error {
		summary, _ := cmd.Flags().GetString("summary")
		start, _ := cmd.Flags().GetString("start")
		end, _ := cmd.Flags().GetString("end")
		description, _ := cmd.Flags().GetString("description")

		svc, err := google.NewCalendarService()
		if err != nil {
			return fmt.Errorf("failed to create calendar service: %w", err)
		}

		event, err := svc.CreateEvent(summary, description, start, end)
		if err != nil {
			return fmt.Errorf("failed to create event: %w", err)
		}

		fmt.Printf("Event created: %s\n", event.HtmlLink)
		return nil
	},
}

var gmailCmd = &cobra.Command{
	Use:   "gmail",
	Short: "Gmail operations",
}

var gmailListCmd = &cobra.Command{
	Use:   "list",
	Short: "List recent emails",
	RunE: func(cmd *cobra.Command, args []string) error {
		maxResults, _ := cmd.Flags().GetInt64("max")
		query, _ := cmd.Flags().GetString("query")

		svc, err := google.NewGmailService()
		if err != nil {
			return fmt.Errorf("failed to create gmail service: %w", err)
		}

		messages, err := svc.ListMessages(query, maxResults)
		if err != nil {
			return fmt.Errorf("failed to list messages: %w", err)
		}

		if len(messages) == 0 {
			fmt.Println("No messages found.")
			return nil
		}

		fmt.Printf("Recent messages:\n")
		for _, msg := range messages {
			fmt.Printf("  - [%s] %s: %s\n", msg.Date, msg.From, msg.Subject)
		}

		return nil
	},
}

var driveCmd = &cobra.Command{
	Use:   "drive",
	Short: "Google Drive operations",
}

var driveListCmd = &cobra.Command{
	Use:   "list",
	Short: "List files in Google Drive",
	RunE: func(cmd *cobra.Command, args []string) error {
		maxResults, _ := cmd.Flags().GetInt64("max")

		svc, err := google.NewDriveService()
		if err != nil {
			return fmt.Errorf("failed to create drive service: %w", err)
		}

		files, err := svc.ListFiles(maxResults)
		if err != nil {
			return fmt.Errorf("failed to list files: %w", err)
		}

		if len(files) == 0 {
			fmt.Println("No files found.")
			return nil
		}

		fmt.Printf("Files:\n")
		for _, file := range files {
			fmt.Printf("  - %s (%s)\n", file.Name, file.MimeType)
		}

		return nil
	},
}

func init() {
	// Calendar commands
	calendarListCmd.Flags().Int64P("max", "m", 10, "Maximum number of events to list")
	calendarCreateCmd.Flags().StringP("summary", "s", "", "Event summary (required)")
	calendarCreateCmd.Flags().String("start", "", "Start time (RFC3339 format, required)")
	calendarCreateCmd.Flags().String("end", "", "End time (RFC3339 format, required)")
	calendarCreateCmd.Flags().StringP("description", "d", "", "Event description")
	calendarCreateCmd.MarkFlagRequired("summary")
	calendarCreateCmd.MarkFlagRequired("start")
	calendarCreateCmd.MarkFlagRequired("end")

	calendarCmd.AddCommand(calendarListCmd)
	calendarCmd.AddCommand(calendarCreateCmd)

	// Gmail commands
	gmailListCmd.Flags().Int64P("max", "m", 10, "Maximum number of messages to list")
	gmailListCmd.Flags().StringP("query", "q", "", "Search query")

	gmailCmd.AddCommand(gmailListCmd)

	// Drive commands
	driveListCmd.Flags().Int64P("max", "m", 10, "Maximum number of files to list")

	driveCmd.AddCommand(driveListCmd)

	// Add to google command
	googleCmd.AddCommand(calendarCmd)
	googleCmd.AddCommand(gmailCmd)
	googleCmd.AddCommand(driveCmd)
}
