package macos

import (
	"fmt"
	"os/exec"
)

// MenuBarIcon represents a menu bar status item
type MenuBarIcon struct {
	Title string
	Icon  string
}

// ShowBanner displays a banner notification (appears near the notch area)
func ShowBanner(title, message, subtitle string) error {
	// Use terminal-notifier if available for richer notifications
	// Falls back to osascript

	// Check if terminal-notifier is installed
	if isTerminalNotifierInstalled() {
		return showBannerWithTerminalNotifier(title, message, subtitle)
	}

	// Fallback to osascript
	return showBannerWithAppleScript(title, message, subtitle)
}

// isTerminalNotifierInstalled checks if terminal-notifier is available
func isTerminalNotifierInstalled() bool {
	cmd := exec.Command("which", "terminal-notifier")
	err := cmd.Run()
	return err == nil
}

// showBannerWithTerminalNotifier uses terminal-notifier for rich notifications
func showBannerWithTerminalNotifier(title, message, subtitle string) error {
	args := []string{
		"-title", title,
		"-message", message,
		"-sound", "default",
		"-group", "com.mustzee.gomac",
	}

	if subtitle != "" {
		args = append(args, "-subtitle", subtitle)
	}

	cmd := exec.Command("terminal-notifier", args...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to send banner notification: %w", err)
	}

	return nil
}

// showBannerWithAppleScript uses AppleScript as fallback
func showBannerWithAppleScript(title, message, subtitle string) error {
	n := &Notification{
		Title:    title,
		Subtitle: subtitle,
		Message:  message,
		Sound:    SoundDefault,
	}
	return n.Send()
}

// ShowProgress displays a progress notification
func ShowProgress(title string, current, total int) error {
	percentage := int(float64(current) / float64(total) * 100)
	message := fmt.Sprintf("Progress: %d%% (%d/%d)", percentage, current, total)

	return SendSimple(title, message)
}

// CreateMenuBarHelper creates a helper script for menu bar integration
// This creates a simple script that can be run to show GoMac in the menu bar
func CreateMenuBarHelper() string {
	return `#!/bin/bash
# GoMac Menu Bar Helper
# This script displays GoMac info in the menu bar using BitBar/SwiftBar

echo "🚀 GoMac"
echo "---"
echo "Daily Briefing | bash='gomac auto daily-briefing' terminal=false"
echo "Email Digest | bash='gomac auto email-digest --hours 24' terminal=false"
echo "---"
echo "Calendar | bash='gomac google calendar list' terminal=true"
echo "Gmail | bash='gomac google gmail list' terminal=true"
echo "Drive | bash='gomac google drive list' terminal=true"
echo "---"
echo "Refresh | refresh=true"
`
}
