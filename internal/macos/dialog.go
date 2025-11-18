package macos

import (
	"fmt"
	"os/exec"
	"strings"
)

// DialogButton represents dialog button options
type DialogButton string

const (
	ButtonOK     DialogButton = "OK"
	ButtonCancel DialogButton = "Cancel"
	ButtonYes    DialogButton = "Yes"
	ButtonNo     DialogButton = "No"
)

// ShowDialog displays a native macOS dialog
func ShowDialog(title, message string, buttons ...DialogButton) (string, error) {
	if len(buttons) == 0 {
		buttons = []DialogButton{ButtonOK}
	}

	buttonList := make([]string, len(buttons))
	for i, btn := range buttons {
		buttonList[i] = fmt.Sprintf(`"%s"`, string(btn))
	}

	script := fmt.Sprintf(`display dialog "%s" with title "%s" buttons {%s} default button 1`,
		escapeString(message),
		escapeString(title),
		strings.Join(buttonList, ", "))

	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("dialog error: %w", err)
	}

	return strings.TrimSpace(string(output)), nil
}

// ShowAlert displays an alert dialog
func ShowAlert(title, message string) error {
	script := fmt.Sprintf(`display alert "%s" message "%s"`,
		escapeString(title),
		escapeString(message))

	cmd := exec.Command("osascript", "-e", script)
	return cmd.Run()
}

// ShowConfirm shows a confirmation dialog and returns true if confirmed
func ShowConfirm(title, message string) (bool, error) {
	result, err := ShowDialog(title, message, ButtonYes, ButtonNo)
	if err != nil {
		return false, err
	}

	return strings.Contains(result, "Yes"), nil
}

// ShowInput displays an input dialog and returns the user's input
func ShowInput(title, message, defaultValue string) (string, error) {
	script := fmt.Sprintf(`display dialog "%s" with title "%s" default answer "%s"`,
		escapeString(message),
		escapeString(title),
		escapeString(defaultValue))

	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("input dialog error: %w", err)
	}

	// Parse output to extract the text input
	result := string(output)
	if strings.Contains(result, "text returned:") {
		parts := strings.Split(result, "text returned:")
		if len(parts) > 1 {
			return strings.TrimSpace(parts[1]), nil
		}
	}

	return "", nil
}

// ShowList displays a list selection dialog
func ShowList(title, message string, items []string) (string, error) {
	itemList := make([]string, len(items))
	for i, item := range items {
		itemList[i] = fmt.Sprintf(`"%s"`, escapeString(item))
	}

	script := fmt.Sprintf(`choose from list {%s} with title "%s" with prompt "%s"`,
		strings.Join(itemList, ", "),
		escapeString(title),
		escapeString(message))

	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("list dialog error: %w", err)
	}

	result := strings.TrimSpace(string(output))
	if result == "false" {
		return "", fmt.Errorf("user cancelled")
	}

	return result, nil
}

// ShowProgressDialog displays a progress indicator
func ShowProgressDialog(title, message string) error {
	// This creates a simple progress indicator that stays on screen
	// Note: For true progress bars, you'd need a separate GUI application
	script := fmt.Sprintf(`display notification "%s" with title "%s"`,
		escapeString(message),
		escapeString(title))

	cmd := exec.Command("osascript", "-e", script)
	return cmd.Run()
}
