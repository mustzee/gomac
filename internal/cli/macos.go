package cli

import (
	"fmt"

	"github.com/mustzee/gomac/internal/macos"
	"github.com/spf13/cobra"
)

var macosCmd = &cobra.Command{
	Use:   "macos",
	Short: "macOS integration features",
	Long:  "macOS-specific features like notifications, dialogs, and menu bar",
}

var notifyCmd = &cobra.Command{
	Use:   "notify",
	Short: "Send a macOS notification",
	RunE: func(cmd *cobra.Command, args []string) error {
		title, _ := cmd.Flags().GetString("title")
		message, _ := cmd.Flags().GetString("message")
		subtitle, _ := cmd.Flags().GetString("subtitle")
		sound, _ := cmd.Flags().GetString("sound")

		n := &macos.Notification{
			Title:    title,
			Subtitle: subtitle,
			Message:  message,
			Sound:    macos.NotificationSound(sound),
		}

		if err := n.Send(); err != nil {
			return fmt.Errorf("failed to send notification: %w", err)
		}

		fmt.Println("✓ Notification sent!")
		return nil
	},
}

var bannerCmd = &cobra.Command{
	Use:   "banner",
	Short: "Show a banner notification (near menu bar)",
	RunE: func(cmd *cobra.Command, args []string) error {
		title, _ := cmd.Flags().GetString("title")
		message, _ := cmd.Flags().GetString("message")
		subtitle, _ := cmd.Flags().GetString("subtitle")

		if err := macos.ShowBanner(title, message, subtitle); err != nil {
			return fmt.Errorf("failed to show banner: %w", err)
		}

		fmt.Println("✓ Banner displayed!")
		return nil
	},
}

var dialogCmd = &cobra.Command{
	Use:   "dialog",
	Short: "Show a macOS dialog",
	RunE: func(cmd *cobra.Command, args []string) error {
		title, _ := cmd.Flags().GetString("title")
		message, _ := cmd.Flags().GetString("message")
		dialogType, _ := cmd.Flags().GetString("type")

		switch dialogType {
		case "alert":
			if err := macos.ShowAlert(title, message); err != nil {
				return fmt.Errorf("failed to show alert: %w", err)
			}

		case "confirm":
			confirmed, err := macos.ShowConfirm(title, message)
			if err != nil {
				return fmt.Errorf("failed to show confirmation: %w", err)
			}
			if confirmed {
				fmt.Println("User confirmed: Yes")
			} else {
				fmt.Println("User confirmed: No")
			}

		case "input":
			defaultValue, _ := cmd.Flags().GetString("default")
			result, err := macos.ShowInput(title, message, defaultValue)
			if err != nil {
				return fmt.Errorf("failed to show input dialog: %w", err)
			}
			fmt.Printf("User input: %s\n", result)

		default:
			result, err := macos.ShowDialog(title, message)
			if err != nil {
				return fmt.Errorf("failed to show dialog: %w", err)
			}
			fmt.Printf("Dialog result: %s\n", result)
		}

		return nil
	},
}

var menubarCmd = &cobra.Command{
	Use:   "menubar-plugin",
	Short: "Generate menu bar plugin script",
	RunE: func(cmd *cobra.Command, args []string) error {
		script := macos.CreateMenuBarHelper()
		fmt.Println("Menu Bar Plugin Script:")
		fmt.Println("=====================")
		fmt.Println(script)
		fmt.Println("")
		fmt.Println("To install, run: ./scripts/install-menubar.sh")
		return nil
	},
}

func init() {
	// Notify command flags
	notifyCmd.Flags().StringP("title", "t", "GoMac", "Notification title")
	notifyCmd.Flags().StringP("message", "m", "", "Notification message (required)")
	notifyCmd.Flags().StringP("subtitle", "s", "", "Notification subtitle")
	notifyCmd.Flags().String("sound", "default", "Sound name (ping, glass, hero, etc.)")
	notifyCmd.MarkFlagRequired("message")

	// Banner command flags
	bannerCmd.Flags().StringP("title", "t", "GoMac", "Banner title")
	bannerCmd.Flags().StringP("message", "m", "", "Banner message (required)")
	bannerCmd.Flags().StringP("subtitle", "s", "", "Banner subtitle")
	bannerCmd.MarkFlagRequired("message")

	// Dialog command flags
	dialogCmd.Flags().StringP("title", "t", "GoMac", "Dialog title")
	dialogCmd.Flags().StringP("message", "m", "", "Dialog message (required)")
	dialogCmd.Flags().String("type", "dialog", "Dialog type: dialog, alert, confirm, input")
	dialogCmd.Flags().String("default", "", "Default value for input dialog")
	dialogCmd.MarkFlagRequired("message")

	macosCmd.AddCommand(notifyCmd)
	macosCmd.AddCommand(bannerCmd)
	macosCmd.AddCommand(dialogCmd)
	macosCmd.AddCommand(menubarCmd)
}
