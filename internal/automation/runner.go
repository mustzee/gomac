package automation

import (
	"fmt"
	"strings"
	"time"

	"github.com/mustzee/gomac/internal/ai"
	"github.com/mustzee/gomac/internal/google"
	"github.com/mustzee/gomac/internal/macos"
)

type Runner struct {
	aiProvider string
}

func NewRunner(aiProvider string) *Runner {
	return &Runner{
		aiProvider: aiProvider,
	}
}

// DailyBriefing generates a comprehensive daily briefing
func (r *Runner) DailyBriefing() (string, error) {
	var briefing strings.Builder
	var eventCount, emailCount int

	briefing.WriteString(fmt.Sprintf("Daily Briefing for %s\n", time.Now().Format("Monday, January 2, 2006")))
	briefing.WriteString("=" + strings.Repeat("=", 50) + "\n\n")

	// Get calendar events
	calSvc, err := google.NewCalendarService()
	if err != nil {
		briefing.WriteString(fmt.Sprintf("⚠ Could not load calendar: %v\n\n", err))
	} else {
		events, err := calSvc.ListUpcomingEvents(10)
		if err != nil {
			briefing.WriteString(fmt.Sprintf("⚠ Could not fetch events: %v\n\n", err))
		} else {
			eventCount = len(events)
			briefing.WriteString("📅 Today's Schedule:\n")
			if len(events) == 0 {
				briefing.WriteString("  No events scheduled\n")
			} else {
				for _, event := range events {
					briefing.WriteString(fmt.Sprintf("  • %s - %s\n", event.Start, event.Summary))
				}
			}
			briefing.WriteString("\n")

			// AI analysis of calendar
			aiClient, err := ai.NewClient(r.aiProvider)
			if err == nil {
				eventsStr := r.formatEventsForAI(events)
				analysis, err := aiClient.AnalyzeCalendar(eventsStr)
				if err == nil {
					briefing.WriteString("🤖 AI Schedule Analysis:\n")
					briefing.WriteString(analysis)
					briefing.WriteString("\n\n")
				}
			}
		}
	}

	// Get recent emails
	gmailSvc, err := google.NewGmailService()
	if err != nil {
		briefing.WriteString(fmt.Sprintf("⚠ Could not load Gmail: %v\n\n", err))
	} else {
		messages, err := gmailSvc.GetUnreadMessages(5)
		if err != nil {
			briefing.WriteString(fmt.Sprintf("⚠ Could not fetch emails: %v\n\n", err))
		} else {
			emailCount = len(messages)
			briefing.WriteString("📧 Unread Emails:\n")
			if len(messages) == 0 {
				briefing.WriteString("  No unread messages\n")
			} else {
				for _, msg := range messages {
					briefing.WriteString(fmt.Sprintf("  • From: %s - %s\n", msg.From, msg.Subject))
				}
			}
			briefing.WriteString("\n")
		}
	}

	// Send macOS notification
	macos.SendDailyBriefing(eventCount, emailCount)

	return briefing.String(), nil
}

// SmartSchedule finds optimal time slots for a task
func (r *Runner) SmartSchedule(task string, durationMinutes int) (string, error) {
	calSvc, err := google.NewCalendarService()
	if err != nil {
		return "", fmt.Errorf("failed to create calendar service: %w", err)
	}

	// Get free/busy for next 7 days
	now := time.Now()
	weekLater := now.AddDate(0, 0, 7)

	busyTimes, err := calSvc.GetFreeBusy(now, weekLater)
	if err != nil {
		return "", fmt.Errorf("failed to get free/busy: %w", err)
	}

	// Use AI to suggest best time
	aiClient, err := ai.NewClient(r.aiProvider)
	if err != nil {
		return "", fmt.Errorf("failed to create AI client: %w", err)
	}

	busyStr := r.formatBusyTimesForAI(busyTimes)
	prompt := fmt.Sprintf(`Given the following busy times in the next 7 days, suggest the 3 best time slots for a %d-minute task: "%s"

Busy times:
%s

Consider:
- Working hours (9 AM - 6 PM)
- Avoiding late afternoons when energy is low
- Leaving buffer time between meetings

Provide specific date/time suggestions.`, durationMinutes, task, busyStr)

	return aiClient.Generate(prompt)
}

// EmailDigest creates a summarized digest of recent emails
func (r *Runner) EmailDigest(hours int) (string, error) {
	gmailSvc, err := google.NewGmailService()
	if err != nil {
		return "", fmt.Errorf("failed to create Gmail service: %w", err)
	}

	query := fmt.Sprintf("newer_than:%dh", hours)
	messages, err := gmailSvc.ListMessages(query, 20)
	if err != nil {
		return "", fmt.Errorf("failed to fetch messages: %w", err)
	}

	if len(messages) == 0 {
		return "No emails in the specified time period.", nil
	}

	// Use AI to create digest
	aiClient, err := ai.NewClient(r.aiProvider)
	if err != nil {
		return "", fmt.Errorf("failed to create AI client: %w", err)
	}

	emailsStr := r.formatEmailsForAI(messages)
	prompt := fmt.Sprintf(`Please create a concise digest of the following emails, grouping by topic and highlighting:
1. Urgent items requiring action
2. Important information
3. FYI/Low priority

Emails:
%s`, emailsStr)

	return aiClient.Generate(prompt)
}

// ProcessDocuments processes and summarizes documents from Google Drive
func (r *Runner) ProcessDocuments(query string) (string, error) {
	driveSvc, err := google.NewDriveService()
	if err != nil {
		return "", fmt.Errorf("failed to create Drive service: %w", err)
	}

	var files []google.File
	if query != "" {
		files, err = driveSvc.SearchFiles(query, 10)
	} else {
		files, err = driveSvc.ListRecentDocuments(10)
	}

	if err != nil {
		return "", fmt.Errorf("failed to fetch files: %w", err)
	}

	if len(files) == 0 {
		return "No documents found.", nil
	}

	var result strings.Builder
	result.WriteString("Document Processing Results\n")
	result.WriteString(strings.Repeat("=", 50) + "\n\n")

	aiClient, err := ai.NewClient(r.aiProvider)
	if err != nil {
		return "", fmt.Errorf("failed to create AI client: %w", err)
	}

	for i, file := range files {
		result.WriteString(fmt.Sprintf("%d. %s\n", i+1, file.Name))
		result.WriteString(fmt.Sprintf("   Type: %s\n", file.MimeType))

		// Try to get content and summarize
		content, err := driveSvc.GetFileContent(file.ID)
		if err == nil && content != "" {
			summary, err := aiClient.ProcessDocument(content[:min(len(content), 5000)])
			if err == nil {
				result.WriteString(fmt.Sprintf("   Summary: %s\n", summary))
			}
		}

		result.WriteString("\n")
	}

	return result.String(), nil
}

// Helper functions
func (r *Runner) formatEventsForAI(events []google.Event) string {
	var sb strings.Builder
	for _, event := range events {
		sb.WriteString(fmt.Sprintf("- %s to %s: %s\n", event.Start, event.End, event.Summary))
	}
	return sb.String()
}

func (r *Runner) formatBusyTimesForAI(busyTimes []*google.TimePeriod) string {
	var sb strings.Builder
	for _, period := range busyTimes {
		sb.WriteString(fmt.Sprintf("- %s to %s\n", period.Start, period.End))
	}
	return sb.String()
}

func (r *Runner) formatEmailsForAI(messages []google.Message) string {
	var sb strings.Builder
	for _, msg := range messages {
		sb.WriteString(fmt.Sprintf("\nFrom: %s\nSubject: %s\nDate: %s\nSnippet: %s\n---\n",
			msg.From, msg.Subject, msg.Date, msg.Snippet))
	}
	return sb.String()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
