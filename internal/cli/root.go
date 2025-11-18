package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	version = "1.0.0"
	cfgFile string
)

var rootCmd = &cobra.Command{
	Use:   "gomac",
	Short: "GoMac - Mac M2 Silicon optimized productivity automation tool",
	Long: `GoMac is a powerful productivity automation tool designed specifically for Mac M2 Silicon.
It integrates with Google services (Calendar, Gmail, Drive) and AI APIs (Claude, OpenAI)
to automate your daily workflows and boost productivity.

Features:
  - Google Calendar automation
  - Email management with AI assistance
  - Document processing and summarization
  - Smart task scheduling
  - AI-powered content generation`,
	Version: version,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.gomac.yaml)")

	// Add subcommands
	rootCmd.AddCommand(googleCmd)
	rootCmd.AddCommand(aiCmd)
	rootCmd.AddCommand(autoCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(macosCmd)
}
