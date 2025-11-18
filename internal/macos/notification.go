package macos

import (
	"fmt"
	"os/exec"
	"strings"
)

// NotificationPriority represents the priority level of a notification
type NotificationPriority string

const (
	PriorityLow      NotificationPriority = "low"
	PriorityNormal   NotificationPriority = "normal"
	PriorityHigh     NotificationPriority = "high"
	PriorityCritical NotificationPriority = "critical"
)

// NotificationSound represents available system sounds
type NotificationSound string

const (
	SoundDefault NotificationSound = "default"
	SoundBasso   NotificationSound = "Basso"
	SoundBlow    NotificationSound = "Blow"
	SoundBottle  NotificationSound = "Bottle"
	SoundFrog    NotificationSound = "Frog"
	SoundFunk    NotificationSound = "Funk"
	SoundGlass   NotificationSound = "Glass"
	SoundHero    NotificationSound = "Hero"
	SoundMorse   NotificationSound = "Morse"
	SoundPing    NotificationSound = "Ping"
	SoundPop     NotificationSound = "Pop"
	SoundPurr    NotificationSound = "Purr"
	SoundSosumi  NotificationSound = "Sosumi"
	SoundSubmarine NotificationSound = "Submarine"
	SoundTink    NotificationSound = "Tink"
)

// Notification represents a macOS notification
type Notification struct {
	Title    string
	Subtitle string
	Message  string
	Sound    NotificationSound
	Priority NotificationPriority
}

// Send sends a notification using osascript (AppleScript)
func (n *Notification) Send() error {
	script := n.buildAppleScript()

	cmd := exec.Command("osascript", "-e", script)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to send notification: %w", err)
	}

	return nil
}

// buildAppleScript builds the AppleScript for the notification
func (n *Notification) buildAppleScript() string {
	var parts []string

	parts = append(parts, fmt.Sprintf(`display notification "%s"`, escapeString(n.Message)))

	if n.Title != "" {
		parts = append(parts, fmt.Sprintf(`with title "%s"`, escapeString(n.Title)))
	}

	if n.Subtitle != "" {
		parts = append(parts, fmt.Sprintf(`subtitle "%s"`, escapeString(n.Subtitle)))
	}

	if n.Sound != "" && n.Sound != SoundDefault {
		parts = append(parts, fmt.Sprintf(`sound name "%s"`, string(n.Sound)))
	}

	return strings.Join(parts, " ")
}

// escapeString escapes special characters for AppleScript
func escapeString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return s
}

// SendSimple sends a simple notification with just title and message
func SendSimple(title, message string) error {
	n := &Notification{
		Title:   title,
		Message: message,
	}
	return n.Send()
}

// SendWithSound sends a notification with a custom sound
func SendWithSound(title, message string, sound NotificationSound) error {
	n := &Notification{
		Title:   title,
		Message: message,
		Sound:   sound,
	}
	return n.Send()
}

// SendDailyBriefing sends a notification for daily briefing completion
func SendDailyBriefing(eventCount, emailCount int) error {
	n := &Notification{
		Title:    "GoMac Daily Briefing",
		Subtitle: "Your day at a glance",
		Message:  fmt.Sprintf("📅 %d events today • 📧 %d unread emails", eventCount, emailCount),
		Sound:    SoundPing,
	}
	return n.Send()
}

// SendTaskComplete sends a notification when a task completes
func SendTaskComplete(taskName string) error {
	n := &Notification{
		Title:   "GoMac",
		Message: fmt.Sprintf("✓ %s completed!", taskName),
		Sound:   SoundGlass,
	}
	return n.Send()
}

// SendError sends an error notification
func SendError(errorMsg string) error {
	n := &Notification{
		Title:   "GoMac Error",
		Message: errorMsg,
		Sound:   SoundBasso,
	}
	return n.Send()
}

// SendReminder sends a reminder notification
func SendReminder(title, message string) error {
	n := &Notification{
		Title:    "GoMac Reminder",
		Subtitle: title,
		Message:  message,
		Sound:    SoundTink,
	}
	return n.Send()
}
